package eino

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cloudwego/eino/schema"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/eventbus"
	"zbot/backend/internal/progress"
	"zbot/backend/internal/providers"
	"zbot/backend/internal/registry"
	"zbot/backend/internal/store"
	"zbot/backend/internal/tools"
	"zbot/backend/internal/wards"
)

func TestBoundedDelegationSurvivesRestart(t *testing.T) {
	t.Parallel()
	const sid = "bounded-restart"
	const execution = "exec-root-" + sid
	body := `{"answer":"` + strings.Repeat("€", 141165) + `","tail":"not inline"}`
	vault := newWardVault(t)
	if err := os.WriteFile(filepath.Join(vault.Root(), "stock-analysis", "found.md"), []byte("yes"), 0o600); err != nil {
		t.Fatal(err)
	}
	gen := &scriptedGen{routingGenerator: routingGenerator{scripts: map[string][]fakeGenStep{
		sid: {
			{toolCall: "ward_use", args: `{"name":"stock-analysis"}`},
			{toolCall: dispatchDelegateTool, args: `{"agent":"researcher","task":"child-task write found.md and missing.md"}`},
			{content: "root answer"},
		},
		"child-task": {{content: body}},
	}}}
	a := hookedAdapter(t, gen, agentSnap, map[string]registry.HookSpec{
		"stop": {Event: domain.HookSubagentStop, Command: "echo 'check the figures' >&2; exit 3"},
	})
	if err := a.SetLoop(LoopADK); err != nil {
		t.Fatal(err)
	}
	a.SetWardVault(func() *wards.Vault { return vault })
	// A valid large ordinary cap and wide model would both allow the raw
	// result. Only the dedicated delegation maximum can keep it out.
	a.SetRunOptions(RunOptions{ToolResultCap: 512 * 1024, InputBudget: fixedBudget(func(_, _ string) int { return 200000 })})
	drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: sid, Goal: sid, Model: "prov/m1"}))
	if gen.callCount() != 4 {
		t.Fatalf("expected three parent calls and one child call, got %d", gen.callCount())
	}
	live := lastToolResult(gen.calls[3])
	if live == nil || len(live.Content) > a.delegationCap()+1024 || strings.Contains(live.Content, "not inline") {
		t.Fatal("parent did not get a bounded result")
	}
	var h domain.DelegationHandoff
	if err := json.Unmarshal([]byte(live.Content), &h); err != nil || h.Status != "COMPLETED" || h.Model == nil || *h.Model != "prov/m-research" || !strings.Contains(h.Advisory, "check the figures") || len(h.Artifacts) != 2 || h.Artifacts[0].Path != "found.md" || h.Artifacts[0].State != "PRESENT" || h.Artifacts[1].Path != "missing.md" || h.Artifacts[1].State == "PRESENT" {
		t.Fatalf("incorrect bounded handoff: %+v (%v)", h, err)
	}
	rows, err := a.st.RootWindow(sid, execution, 20)
	if err != nil {
		t.Fatal(err)
	}
	var original store.Message
	for _, row := range rows {
		if row.ToolName == dispatchDelegateTool {
			original = row
		}
	}
	if !strings.HasPrefix(original.Content, body) || !strings.Contains(live.Content, original.ID) {
		t.Fatal("raw body or stable identity missing")
	}
	for _, fixture := range []store.Message{
		{ID: "legacy-intent", Role: "assistant", ToolCalls: `[{"id":"legacy-call","type":"function","function":{"name":"delegate_agent","arguments":"{}"}}]`},
		{ID: "legacy-result", Role: "tool", ToolCallID: "legacy-call", ToolName: dispatchDelegateTool, Content: body},
		{ID: "crashed-intent", Role: "assistant", ToolCalls: `[{"id":"crash-1","type":"function","function":{"name":"delegate_agent","arguments":"{}"}},{"id":"crash-2","type":"function","function":{"name":"delegate_agent","arguments":"{}"}}]`},
		{ID: "crashed-result", Role: "tool", ToolCallID: "crash-1", ToolName: dispatchDelegateTool, Content: body},
	} {
		fixture.SessionID, fixture.ExecutionID = sid, execution
		if _, err := a.st.Append(fixture); err != nil {
			t.Fatal(err)
		}
	}

	db, err := store.Open(a.st.Path())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	replay := &scriptedGen{routingGenerator: routingGenerator{scripts: map[string][]fakeGenStep{"*": {
		{toolCall: readDelegationName, args: fmt.Sprintf(`{"id":%q,"limit":32}`, original.ID)},
		{content: "resumed"},
	}}}}
	fresh := New(fakeProviderStore{}, db, eventbus.New(), tools.BuiltinProvider{}, agentSnap)
	fresh.newModel = func(context.Context, providers.Provider, string, string) (chatGenerator, error) { return replay, nil }
	fresh.SetRunOptions(a.opts)
	drainEvents(t, mustRun(t, fresh, domain.GoalRequest{SessionID: sid, Goal: "continue", Model: "prov/m1"}))
	if replay.callCount() != 2 {
		t.Fatalf("resume made %d calls, want only parent + range-read result", replay.callCount())
	}
	read := lastToolResult(replay.calls[1])
	if read == nil || read.ToolName != readDelegationName || !strings.Contains(read.Content, `"next_offset":`) || strings.Contains(read.Content, "not inline") {
		t.Fatal("reader was not executable or did not return a bounded chunk")
	}
	var match, old bool
	for i, m := range replay.calls[0] {
		for _, call := range m.ToolCalls {
			if strings.HasPrefix(call.ID, "crash-") {
				t.Fatal("resume reinserted an interrupted multi-tool intent")
			}
		}
		if strings.HasPrefix(m.ToolCallID, "crash-") {
			t.Fatal("resume reinserted a partial tool result")
		}
		if m.Role != schema.Tool || m.ToolName != dispatchDelegateTool {
			continue
		}
		if i == 0 || len(replay.calls[0][i-1].ToolCalls) != 1 || replay.calls[0][i-1].ToolCalls[0].ID != m.ToolCallID {
			t.Fatal("replay broke tool pairing")
		}
		match = match || m.Content == live.Content
		old = old || m.ToolCallID == "legacy-call" && strings.Contains(m.Content, "Historical delegation result omitted")
		if strings.Contains(m.Content, "not inline") {
			t.Fatal("resume reinserted the raw result")
		}
	}
	if !match || !old {
		t.Fatalf("expected same projected result and legacy omission: %t %t", match, old)
	}
	if found := findToolRow(t, fresh, sid, "crash-1"); found.ID != "crashed-result" || found.Content != body {
		t.Fatal("omitting the interrupted exchange modified the audit record")
	}
	reader := delegationReader{st: db, in: runInput{sessionID: sid, execID: execution}}
	if got := assembleDelegation(t, reader, original.ID); got != original.Content {
		t.Fatalf("resumed range reads differ from durable content: %d vs %d bytes", len(got), len(original.Content))
	}
	if got := readDelegateRange(t, reader, "legacy-result", 0, 16); got.Err == nil {
		t.Fatal("legacy row without authorization was readable")
	}
	reader.in.sessionID = "wrong-session"
	if got := readDelegateRange(t, reader, original.ID, 0, 16); got.Err == nil {
		t.Fatal("wrong session had access")
	}
	reader.in.sessionID, reader.in.execID = sid, "wrong-execution"
	if got := readDelegateRange(t, reader, original.ID, 0, 16); got.Err == nil {
		t.Fatal("wrong execution had access")
	}
}

func TestDelegationAuthorizationIsPerOccurrence(t *testing.T) {
	t.Parallel()
	const sid = "bounded-occurrence"
	a := hookedAdapter(t, &routingGenerator{}, agentSnap, map[string]registry.HookSpec{
		"hide": {Event: domain.HookPostToolUse, Command: `if grep -q "private-result"; then exit 2; fi`},
	})
	a.SetRunOptions(RunOptions{ToolResultCap: 16})
	execID, err := a.st.EnsureSession(sid, "research")
	if err != nil {
		t.Fatal(err)
	}
	in := runInput{sessionID: sid, execID: execID}
	reader := delegationReader{st: a.st, in: in}
	track := progress.New()
	events := make(chan domain.TimelineEvent, 20)
	var raw []string
	var views []string
	for _, prefix := range []string{"first", "private-result", "second"} {
		body := strings.Repeat(prefix+"€", 24)
		raw = append(raw, body)
		views = append(views, a.executeTool(t.Context(), events, in, track, "delegate_researcher", "{}", "same-call", func() tools.Result {
			return tools.Result{Output: body, Delegation: &tools.DelegationResult{BodyBytes: len(body), Status: "completed"}}
		}))
	}
	rows := toolRows(t, a, sid)
	if len(rows) != 3 || rows[0].ToolCallID != rows[2].ToolCallID || rows[1].Content != raw[1] {
		t.Fatal("fixture must contain three independent occurrences including the raw blocked result")
	}
	for _, i := range []int{0, 2} {
		if !strings.Contains(views[i], rows[i].ID) || !utf8.ValidString(views[i]) || assembleDelegation(t, reader, rows[i].ID) != raw[i] {
			t.Fatalf("read did not use durable occurrence %d", i)
		}
	}
	if res := readDelegateRange(t, reader, rows[1].ID, 0, 3); res.Err == nil {
		t.Fatal("blocked result was readable")
	}
	if res := readDelegateRange(t, reader, "no-such-row", 0, 3); res.Err == nil {
		t.Fatal("missing row was readable")
	}
	if err := a.replayDelegations(rows); err != nil || !strings.Contains(rows[1].Content, "blocked by hook") || strings.Contains(rows[1].Content, "private-result") {
		t.Fatalf("replay must show the block, never the raw result: %v", err)
	}
	in.toolAllow = []string{}
	if a.needsDelegationReader(in, []*schema.Message{{Role: schema.Tool, ToolName: "delegate_researcher"}}) {
		t.Fatal("reader was offered on the no-tools plane")
	}
}

func TestFailedDelegationPreservesAuditRendering(t *testing.T) {
	t.Parallel()
	const sid = "failed-foldback-audit"
	a := newADKDelegating(t, &routingGenerator{}, agentSnap)
	in := runInput{sessionID: sid, execID: seedReplaySession(t, a, sid)}
	const advisory = " (hook — inspect the failure)"
	const receipt = "\n\n- answer.md ✗ not on disk"
	view := a.executeTool(t.Context(), make(chan domain.TimelineEvent, 8), in, progress.New(), "delegate_researcher", "{}", "failed", func() tools.Result {
		return tools.Result{Err: fmt.Errorf("child failed"), Delegation: &tools.DelegationResult{
			BodyBytes: len("error: child failed"), Status: "failed", Advisory: advisory, Receipts: receipt,
		}}
	})
	if got := findToolRow(t, a, sid, "failed").Content; got != "error: child failed"+advisory+receipt {
		t.Fatalf("raw failed outcome changed: %q", got)
	}
	var h domain.DelegationHandoff
	if err := json.Unmarshal([]byte(view), &h); err != nil || h.Status != "FAILED" || !strings.Contains(h.Advisory, "inspect the failure") {
		t.Fatalf("model view did not preserve failure metadata: %q", view)
	}
}

func TestBlockedDelegationAndRangeStayBlockedOnReplay(t *testing.T) {
	t.Parallel()
	const sid = "blocked-replay"
	gen := &scriptedGen{routingGenerator: routingGenerator{scripts: map[string][]fakeGenStep{
		sid: {{toolCall: readDelegationName, args: `{"id":"allowed-row","limit":14000}`}, {content: "done"}},
	}}}
	a := hookedAdapter(t, gen, agentSnap, map[string]registry.HookSpec{
		"hide-range": {Event: domain.HookPostToolUse, Matcher: regexp.MustCompile("^" + readDelegationName + "$"), Command: "echo 'private range' >&2; exit 2"},
	})
	execID := seedReplaySession(t, a, sid)
	appendReplayExchange(t, a, sid, execID, "allowed", "delegate_removed", "allowed secret bytes")
	appendReplayExchange(t, a, sid, execID, "denied", "delegate_removed", "denied secret bytes")
	if err := a.st.SaveDelegationView("allowed-row", "preview only", true); err != nil {
		t.Fatal(err)
	}
	if err := a.st.SaveDelegationView("denied-row", "error: blocked by hook: private delegation", false); err != nil {
		t.Fatal(err)
	}
	drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: sid, Goal: sid, Model: "prov/m1"}))
	if gen.callCount() != 2 {
		t.Fatalf("fixture range did not reach live hook: %d calls", gen.callCount())
	}
	live := lastToolResult(gen.calls[1])
	if live == nil || live.ToolName != readDelegationName || !strings.Contains(live.Content, "blocked by hook") || strings.Contains(live.Content, "allowed secret bytes") {
		t.Fatal("blocked range was not replaced before the live model call")
	}
	raw := findToolRow(t, a, sid, live.ToolCallID)
	if !strings.Contains(raw.Content, "allowed secret bytes") {
		t.Fatal("expected the raw range in the durable audit record")
	}
	reader := delegationReader{st: a.st, in: runInput{sessionID: sid, execID: execID}}
	if readDelegateRange(t, reader, raw.ID, 0, 32).Err == nil {
		t.Fatal("the range result itself minted a raw-read reference")
	}

	for _, loop := range []string{LoopADK, LoopLegacy} {
		db, err := store.Open(a.st.Path())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		probe := &scriptedGen{routingGenerator: routingGenerator{}}
		fresh := New(fakeProviderStore{}, db, eventbus.New(), tools.BuiltinProvider{}, nil)
		fresh.newModel = func(context.Context, providers.Provider, string, string) (chatGenerator, error) { return probe, nil }
		if err := fresh.SetLoop(loop); err != nil {
			t.Fatal(err)
		}
		drainEvents(t, mustRun(t, fresh, domain.GoalRequest{SessionID: sid, Goal: "continue", Model: "prov/m1"}))
		if probe.callCount() != 1 {
			t.Fatalf("%s made %d provider calls, want one", loop, probe.callCount())
		}
		var foundRange, foundDenied bool
		for _, msg := range probe.calls[0] {
			foundRange = foundRange || msg.ToolCallID == live.ToolCallID && msg.Content == live.Content
			foundDenied = foundDenied || msg.ToolCallID == "denied" && strings.Contains(msg.Content, "private delegation")
			if strings.Contains(msg.Content, "secret bytes") {
				t.Fatalf("%s replay leaked a blocked output", loop)
			}
		}
		if !foundRange || !foundDenied {
			t.Fatalf("%s replay should retain both block projections", loop)
		}
	}
}

func TestOlderDelegationFromRemovedAgentSurvivesGenericClear(t *testing.T) {
	t.Parallel()
	const sid = "clear-retired-delegate"
	gen := &scriptedGen{routingGenerator: routingGenerator{}}
	a := newADKDelegating(t, gen, nil) // removed delegate is not offered
	a.SetRunOptions(RunOptions{ToolResultCap: 4096, SummarizeAt: 200})
	execID := seedReplaySession(t, a, sid)
	appendReplayExchange(t, a, sid, execID, "retired", "delegate_retired", strings.Repeat("answer ", 600))
	const view = "preview; Child execution: completed\nHook — double-check\n- result.md ✗ not on disk"
	if err := a.st.SaveDelegationView("retired-row", view, true); err != nil {
		t.Fatal(err)
	}
	ordinary := strings.Repeat("ordinary payload ", 350)
	appendReplayExchange(t, a, sid, execID, "control", "clock.now", ordinary)
	appendReplayExchange(t, a, sid, execID, "last", "clock.now", "latest")
	drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: sid, Goal: "continue", Model: "prov/m1"}))
	if gen.callCount() != 1 {
		t.Fatalf("replay never reached provider: %d calls", gen.callCount())
	}
	var preserved, cleared bool
	for _, msg := range gen.calls[0] {
		preserved = preserved || msg.ToolCallID == "retired" && msg.Content == view
		cleared = cleared || msg.ToolCallID == "control" && msg.Content != ordinary
	}
	if !preserved || !cleared {
		t.Fatalf("expected old delegation retained and regular result cleared: %t / %t", preserved, cleared)
	}
}

func seedReplaySession(t *testing.T, a *Adapter, sid string) string {
	t.Helper()
	execID, err := a.st.EnsureSession(sid, "research")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.Append(store.Message{ID: sid + "-seed", SessionID: sid, ExecutionID: execID, Role: "user", Content: sid}); err != nil {
		t.Fatal(err)
	}
	return execID
}

func appendReplayExchange(t *testing.T, a *Adapter, sid, execID, id, name, result string) {
	t.Helper()
	for _, row := range []store.Message{
		{ID: id + "-intent", Role: "assistant", ToolCalls: fmt.Sprintf(`[{"id":%q,"type":"function","function":{"name":%q,"arguments":"{}"}}]`, id, name)},
		{ID: id + "-row", Role: "tool", ToolCallID: id, ToolName: name, Content: result},
	} {
		row.SessionID, row.ExecutionID = sid, execID
		if _, err := a.st.Append(row); err != nil {
			t.Fatal(err)
		}
	}
}

func findToolRow(t *testing.T, a *Adapter, sid, callID string) store.Message {
	t.Helper()
	for _, row := range toolRows(t, a, sid) {
		if row.ToolCallID == callID {
			return row
		}
	}
	t.Fatalf("no result for tool call %q", callID)
	return store.Message{}
}

func readDelegateRange(t *testing.T, reader delegationReader, id string, offset, limit int) tools.Result {
	t.Helper()
	return reader.Exec(t.Context(), fmt.Sprintf(`{"id":%q,"offset":%d,"limit":%d}`, id, offset, limit))
}

func assembleDelegation(t *testing.T, reader delegationReader, id string) string {
	t.Helper()
	var full bytes.Buffer
	for offset := 0; ; {
		res := readDelegateRange(t, reader, id, offset, 4096)
		if res.Err != nil {
			t.Fatal(res.Err)
		}
		var part struct {
			Text       string `json:"text"`
			Encoding   string `json:"encoding"`
			NextOffset int    `json:"next_offset"`
			EOF        bool   `json:"eof"`
		}
		if err := json.Unmarshal([]byte(res.Output), &part); err != nil {
			t.Fatal(err)
		}
		chunk := []byte(part.Text)
		if part.Encoding == "base64" {
			var err error
			chunk, err = base64.StdEncoding.DecodeString(part.Text)
			if err != nil {
				t.Fatal(err)
			}
		}
		if len(chunk) > 4096 || part.NextOffset != offset+len(chunk) || !part.EOF && part.NextOffset <= offset {
			t.Fatal("invalid range cursor")
		}
		full.Write(chunk)
		if part.EOF {
			return full.String()
		}
		offset = part.NextOffset
	}
}
