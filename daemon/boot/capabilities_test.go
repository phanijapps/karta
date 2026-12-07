package boot

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"zbot/daemon/chat"
	"zbot/shard/engine/config"
	einoengine "zbot/shard/engine/eino"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
	"zbot/shard/engine/wardtest"
	"zbot/shard/memory/alaya"
	"zbot/shard/tools/core"
	"zbot/zh/domain"
	"zbot/zh/eventbus"
)

// The capabilities the pieces publish (15): the tools shard its builtins
// and its live MCP roster at its mount, the memory piece its memory and
// knowledge tools at its. The product's ward capability arrives through the
// relay the root does for a WardProvider that is a CapabilityPublisher —
// exercised here with a fake publisher, since the daemon may not import
// the product (rule 6.4).
func TestMountPublishesEveryCapability(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	mcps := filepath.Join(home, "config", "mcps")
	if err := mkdirAll(mcps); err != nil {
		t.Fatal(err)
	}
	mounted, sys := mountForTest(t, ctx, home, mcps)
	defer mounted.Shutdown(ctx)

	have := map[string]domain.Capability{}
	for _, c := range mounted.caps.For(domain.PlaneResearch) {
		have[c.Name] = c
	}
	for _, name := range []string{"builtin", "mcp", "memory", "knowledge"} {
		c, ok := have[name]
		if !ok {
			t.Fatalf("the registry holds no %q capability (has %v)", name, keysOf(have))
		}
		if c.Title == "" || c.Provider == nil {
			t.Errorf("%s: title %q, provider %v — a capability names what it offers", name, c.Title, c.Provider)
		}
		// The MCP roster is live: with no servers configured it holds nothing
		// — which is the honest answer, not a missing capability.
		if name != "mcp" && len(c.Provider.Tools()) == 0 {
			t.Errorf("%s: no tools", name)
		}
	}
	mem := have["memory"]
	if mem.Descriptions["memory_remember"] == "" || mem.Prompt == "" {
		t.Errorf("memory carries no model-facing text: %+v", mem)
	}
	if !have["memory"].ForPlane(domain.PlaneChat) {
		t.Error("memory is not offered on the chat plane — 14's gap")
	}

	// The product's ward capability, relayed as the root relays it.
	fakeWard := fakeWardPublisher{tools: []string{"ward_index", "ward_use"}}
	for _, c := range fakeWard.Capabilities() {
		mounted.caps.Publish(c)
	}
	// The registry's chat plane: memory and knowledge yes, the builtins
	// no (the lean surface offers no clock/echo — operator direction,
	// now the capability's own declaration), and never the ward
	// declaration's tools (PlaneOwned: a plane binds those to its host).
	roster := toolNamesOf(mounted.caps.ProviderFor(domain.PlaneChat).Tools())
	for _, want := range []string{"memory_remember", "knowledge_about"} {
		if !contains(roster, want) {
			t.Errorf("the chat roster lacks %s: %v", want, roster)
		}
	}
	for _, not := range []string{"clock.now", "echo", "ward_use"} {
		if contains(roster, not) {
			t.Errorf("the registry's chat plane hands out %s: %v", not, roster)
		}
	}
	if !contains(toolNamesOf(mounted.caps.ProviderFor(domain.PlaneResearch).Tools()), "clock.now") {
		t.Error("the research plane lacks the builtins")
	}
	_ = sys
}

// A plane-owned capability reaches a plane only through the instance the
// plane owns: the chat plane binds the ward tools to its sticky host — the
// declaration's throwaway tools never execute (15's review: the research
// inventory used to take them ahead of the guarded plane).
func TestChatBindsTheWardCapabilityToItsStickyHost(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	root := t.TempDir()
	wp, err := wardtest.New(root)
	if err != nil {
		t.Fatal(err)
	}
	publishing := publishingWard{Provider: wp}
	svc, fc, _ := chatForTest(t, ctx, home, filepath.Join(home, "config", "mcps"), publishing)
	fc.responses = []providers.ChatResponse{{Message: providers.ChatMessage{Role: "assistant", Content: "done"}}}
	if out := svc.SendIn(ctx, chat.DefaultSessionID, "hello", "fake", "model"); out.Err != nil {
		t.Fatalf("send: %v", out.Err)
	}
	var offered []string
	for _, d := range fc.defs() {
		offered = append(offered, d.Function.Name)
	}
	for _, n := range []string{"ward_use", "ward_create", "ward_list"} {
		if count(offered, n) != 1 {
			t.Errorf("%s offered %d times: %v", n, count(offered, n), offered)
		}
	}
	if count(offered, "wards") > 0 {
		t.Errorf("the index tool offered on the chat plane: %v", offered)
	}
}

// publishingWard is a product's ward provider that publishes its capability
// (domain.CapabilityPublisher) — the declaration's tools come from a
// throwaway host, exactly as the product's does.
type publishingWard struct{ *wardtest.Provider }

func (p publishingWard) Capabilities() []domain.Capability {
	throwaway := p.Provider.NewHost()
	return []domain.Capability{{
		Name: "ward", Title: "ward", PlaneOwned: true, Planes: []string{domain.PlaneResearch, domain.PlaneChat},
		Provider: throwaway.Tools().Provider(),
	}}
}

func count(xs []string, x string) int {
	n := 0
	for _, v := range xs {
		if v == x {
			n++
		}
	}
	return n
}

type fakeWardPublisher struct{ tools []string }

func (f fakeWardPublisher) Capabilities() []domain.Capability {
	var ts []domain.Tool
	for _, n := range f.tools {
		ts = append(ts, defOnlyTool{name: n})
	}
	return []domain.Capability{{Name: "ward", Title: "ward", Planes: []string{domain.PlaneResearch, domain.PlaneChat}, PlaneOwned: true, Prompt: "the ward's files", Provider: listProv{ts}}}
}

// Advertised equals offered, on the chat plane, end to end: the lean
// exchange's prompt roster section names exactly the tools its request
// offers — the invariant 14's "unknown tool memory_remember" violated when
// the prompt was a seed file and the roster was hand-wired.
func TestAdvertisedEqualsOffered(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	svc, fc, _ := chatForTest(t, ctx, home, filepath.Join(home, "config", "mcps"))
	fc.responses = []providers.ChatResponse{{Message: providers.ChatMessage{Role: "assistant", Content: "done"}}}
	if out := svc.SendIn(ctx, chat.DefaultSessionID, "hello", "fake", "model"); out.Err != nil {
		t.Fatalf("send: %v", out.Err)
	}
	msgs, defs := fc.last(), fc.defs()
	system := ""
	for _, m := range msgs {
		if m.Role == "system" && strings.Contains(m.Content, "## Tools offered in this exchange") {
			system = m.Content
		}
	}
	if system == "" {
		t.Fatal("no roster section in the system message")
	}
	if strings.Contains(system, domain.ToolRosterMarker) {
		t.Fatal("the marker reached the model")
	}
	offered := make([]string, 0, len(defs))
	for _, d := range defs {
		offered = append(offered, d.Function.Name)
	}
	sort.Strings(offered)
	advertised := domain.RosterNames(system)
	if strings.Join(advertised, ",") != strings.Join(offered, ",") {
		t.Fatalf("advertised %v\n   offered %v", advertised, offered)
	}
	if !contains(offered, "memory_remember") {
		t.Fatalf("the chat exchange does not offer memory_remember: %v", offered)
	}
	if !strings.Contains(system, "store a durable fact") {
		t.Errorf("the memory capability's own text is not in the roster:\n%s", system)
	}
}

// 14's floor: a memory_remember through the chat plane stores a record that
// a later recall finds.
func TestChatRememberStoresARecord(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	svc, fc, sys := chatForTest(t, ctx, home, filepath.Join(home, "config", "mcps"))
	args, _ := json.Marshal(map[string]any{"observations": []map[string]string{{"kind": "fact", "content": "The operator keeps notes in Karta (15 test).", "subject": "user"}}})
	quoted, _ := json.Marshal(string(args)) // the arguments field is a JSON string
	var call providers.ChatToolCall
	if err := json.Unmarshal([]byte(`{"id":"c1","type":"function","function":{"name":"memory_remember","arguments":`+string(quoted)+`}}`), &call); err != nil {
		t.Fatal(err)
	}
	fc.responses = []providers.ChatResponse{
		{FinishReason: "tool_calls", Message: providers.ChatMessage{Role: "assistant", ToolCalls: []providers.ChatToolCall{call}}},
		{Message: providers.ChatMessage{Role: "assistant", Content: "remembered"}},
	}
	out := svc.SendIn(ctx, chat.DefaultSessionID, "Remember that I keep notes in Karta", "fake", "model")
	if out.Err != nil {
		t.Fatalf("send: %v", out.Err)
	}
	for _, row := range out.Rows {
		if row.Role == "tool" && strings.Contains(row.Content, "error") {
			t.Fatalf("the tool round errored: %s", row.Content)
		}
	}
	page, err := sys.Recall(ctx, domain.RecallRequest{Query: "notes in Karta", Limit: 5}, domain.AlayaHostContext{Source: domain.SourceAgent, AgentID: "root"})
	if err != nil {
		t.Fatalf("recall: %v", err)
	}
	found := false
	for _, h := range page.Items {
		if strings.Contains(h.Record.Content, "notes in Karta") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the record the chat stored is not recalled: %+v", page.Items)
	}
}

// mountForTest mounts the pieces the capability tests need: the registry,
// the MCP specs, the tools piece (with the live executor and its capability
// publishes) and the memory piece — tools before memory here, the reverse
// of the product's order; the registry is order-independent by design.
func mountForTest(t *testing.T, ctx context.Context, home, mcps string) (*mounts, *alaya.System) {
	t.Helper()
	mounted, err := mountAll(ctx, registry.Dirs{MCPs: mcps}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("mountAll: %v", err)
	}
	eng := einoengine.New(nil, nil, nil, core.BuiltinProvider{}, nil)
	mounted.mountTools(ctx, eng, func(string, ...any) {})
	bus := eventbus.New()
	memReq, _, err := resolveMemoryRequest(config.Config{}, filepath.Join(home, "data"), bus, false)
	if err != nil {
		t.Fatalf("memory request: %v", err)
	}
	mounted.memoryOpen = func(string, alaya.Options) (*alaya.System, error) { return alaya.OpenInMemory(bus) } // the wiring is the subject, not the real LadybugDB
	if err := mounted.mountMemory(ctx, memReq); err != nil {
		t.Fatalf("mount memory: %v", err)
	}
	sys := mounted.getMemory()
	t.Cleanup(func() { _ = mounted.Shutdown(ctx) })
	return mounted, sys
}

// chatForTest wires the lean exchange the way the product does (boot.go):
// a store, a provider store, a fake completer, the persona with the roster
// marker, the registry, and the chat plane's tools from it.
func chatForTest(t *testing.T, ctx context.Context, home, mcps string, wards ...domain.WardProvider) (*chat.Service, *capturingCompleter, *alaya.System) {
	t.Helper()
	mounted, sys := mountForTest(t, ctx, home, mcps)
	var wardProvider domain.WardProvider
	if len(wards) > 0 {
		wardProvider = wards[0]
		// The root's relay (boot.go): the product's account into the registry.
		if cp, ok := wardProvider.(domain.CapabilityPublisher); ok {
			for _, c := range cp.Capabilities() {
				mounted.caps.Publish(c)
			}
		}
	}
	db, err := store.Open(filepath.Join(home, "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	model := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(model.Close)
	paths := config.NewPaths(home)
	if err := mkdirAll(paths.ProvidersDir); err != nil {
		t.Fatal(err)
	}
	ps, err := providers.NewStore(paths, config.Config{Providers: []config.ProviderConfig{{Name: "fake", Type: "openai-compatible", BaseURL: model.URL + "/v1"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ps.Close)
	bus := eventbus.New()
	fc := &capturingCompleter{}
	svc := chat.NewStoreBacked(db, ps, fc, listProv{}, bus, nil) // an empty base provider, as the product's emptyProvider{}
	svc.SetPersona(func() (string, error) {
		return "## Role\n\nYou are Karta.\n\n" + domain.ToolRosterMarker + "\n\n## Custom\n\nx", nil
	})
	svc.SetCapabilities(mounted.caps)
	wireChatToolPlane(svc, wardProvider, mounted.caps, db, bus, providers.NewCatalog())
	return svc, fc, sys
}

// capturingCompleter records what the exchange asked and answers from a
// script of raw JSON responses.
type capturingCompleter struct {
	mu           sync.Mutex
	responses    []providers.ChatResponse
	calls        int
	lastMessages []providers.ChatMessage
	lastDefs     []providers.ChatToolDef
}

func (f *capturingCompleter) last() []providers.ChatMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastMessages
}
func (f *capturingCompleter) defs() []providers.ChatToolDef {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastDefs
}

func (f *capturingCompleter) ChatCompletion(_ context.Context, _ providers.Provider, _, _ string, messages []providers.ChatMessage, defs []providers.ChatToolDef) (providers.ChatResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastMessages, f.lastDefs = messages, defs
	i := f.calls
	f.calls++
	if i >= len(f.responses) {
		return providers.ChatResponse{Message: providers.ChatMessage{Role: "assistant", Content: "done"}}, nil
	}
	return f.responses[i], nil
}

type defOnlyTool struct{ name string }

func (d defOnlyTool) Def() domain.Def {
	return domain.Def{Name: d.name, Description: "the " + d.name + " tool"}
}
func (d defOnlyTool) Exec(context.Context, string) domain.Result {
	return domain.Result{}
}

type listProv struct{ tools []domain.Tool }

func (l listProv) Tools() []domain.Tool { return l.tools }

func toolNamesOf(tools []domain.Tool) []string {
	out := make([]string, 0, len(tools))
	for _, t := range tools {
		out = append(out, t.Def().Name)
	}
	return out
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func keysOf(m map[string]domain.Capability) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func mkdirAll(p string) error { return os.MkdirAll(p, 0o755) }
