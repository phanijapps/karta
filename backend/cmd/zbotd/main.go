// Command zbotd is the local-first Karta daemon: it resolves the control
// plane, strictly loads config.yaml, and serves the contract surface on
// the configured loopback address. Wiring only — behavior lives in
// internal/*.
package main

import (
	"path/filepath"
	"strings"

	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"zbot/backend/alaya"
	"zbot/backend/distiller"
	"zbot/backend/internal/domain"

	einoengine "zbot/backend/internal/engine/eino"

	"zbot/backend/internal/chat"
	"zbot/backend/internal/compaction"
	"zbot/backend/internal/config"
	"zbot/backend/internal/eventbus"
	"zbot/backend/internal/hooks"
	"zbot/backend/internal/mcpclient"
	"zbot/backend/internal/providers"
	"zbot/backend/internal/registry"
	"zbot/backend/internal/scheduler"
	"zbot/backend/internal/server"
	"zbot/backend/internal/skillhub"
	zbotstore "zbot/backend/internal/store"
	"zbot/backend/internal/wards"

	"zbot/backend/internal/intent"
	"zbot/backend/internal/resourceindex"
	"zbot/backend/internal/sysprompt"
	"zbot/backend/internal/tools"
)

// version is stamped via -ldflags "-X main.version=..." in releases.
var version = "dev"

func main() {
	homeFlag := flag.String("home", "", "z-Bot home root (default ~/.zbot; ZBOT_HOME also honored)")
	seedFlag := flag.String("seed-memory", "", "write a fixture seed (JSON: sessions with observations, entities, relationships) through the real distillation path into a FRESH home's alaya and exit — conformance fixtures only")
	setupFlag := flag.Bool("setup", false, "run the one-time setup (the embedding runtime and model under the home) and exit — the daemon itself never downloads")
	flag.Parse()

	// The one context root (go-rules 2.2: Background only in main). It
	// is created before any wiring so bootstrap-era work is cancellable.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *setupFlag { // the one-time setup, then exit — never the daemon
		if err := runSetup(ctx, os.Stdout, flag.CommandLine); err != nil {
			fmt.Fprintln(os.Stderr, "zbotd --setup:", err)
			os.Exit(1)
		}
		return
	}

	if err := run(ctx, *homeFlag, *seedFlag); err != nil {
		log.Fatalf("zbotd: %v", err)
	}
}

func run(ctx context.Context, homeFlag, seedPath string) error {
	// A cancellable child: SIGTERM cancels the parent, the admin shutdown
	// cancels this one — the scheduler, the distiller and the watcher see
	// the same cancellation either way.
	ctx, runCancel := context.WithCancel(ctx)
	defer runCancel()
	home, err := config.ResolveHome(homeFlag)
	if err != nil {
		return fmt.Errorf("resolve home: %w", err)
	}
	paths := config.NewPaths(home)
	if err := config.Bootstrap(ctx, paths); err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	cfg, err := config.Load(paths)
	if err != nil {
		return err // Load errors already name config.yaml and the detail.
	}

	// The provider store merges config.yaml entries with the managed
	// config/providers/ directory and watches it for external changes.
	// Close is deferred IMMEDIATELY: every later early-return (vault
	// bootstrap, engine wiring, listen) must still stop the watcher.
	provStore, err := providers.NewStore(paths, cfg, providers.NewKeyringStore(home))
	if err != nil {
		return fmt.Errorf("providers: %w", err)
	}
	defer provStore.Close() // stops the providers watcher on any exit path

	// Skill marketplace plane: pinned skills.sh index, GitHub fetcher,
	// staged-import capabilities (startup reclaims orphaned stages).
	skillStore, err := skillhub.NewStore(paths.DataDir + "/../tmp/skill-import")
	if err != nil {
		return fmt.Errorf("skill staging: %w", err)
	}

	// Control-plane registry: load prompts/agents/skills/hooks/mcps once,
	// then hot-reload on every change under the config tree. MCP and
	// skill management (Settings) mutate through the registry's write
	// paths; the watcher coexists with them by design.
	reg := registry.New()
	if _, errs := reg.LoadAll(registry.Dirs{
		Prompts:    paths.ConfigDir("prompts"),
		Agents:     paths.AgentsDir,
		Skills:     paths.SkillsDir,
		Hooks:      paths.HooksDir,
		MCPs:       paths.ConfigDir("mcps"),
		Schedules:  paths.ConfigDir("schedules"),
		ConfigFile: paths.ConfigFile,
	}); len(errs) > 0 {
		for _, e := range errs {
			log.Printf("zbotd: registry: %v", e)
		}
	}

	db, err := zbotstore.Open(paths.DataDir + "/zbot.db")
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer func() { _ = db.Close() }()

	bus := eventbus.New()

	// Alaya (memory + knowledge core): opened per the `alaya:` config
	// section — the composition root wiring (review round 1). Consumers
	// (distillation, briefing middleware) attach in later changes.
	// The vendored LadybugDB extensions: a configured directory wins over
	// the exe-dir and working-directory walks (daemon-parity-2 D-N2).
	alaya.SetExtensionDir(cfg.Alaya.ExtensionDir) // "" keeps the walks
	alayaDir, err := alaya.DataDir(paths.DataDir) // the one-time rename of the pre-rename directory; the ONLY sanctioned resolver
	if err != nil {
		return err
	}
	for _, left := range alaya.LegacyDirs(paths.DataDir) {
		log.Printf("zbotd: alaya/ is in use; a legacy directory sits next to it under %s, left untouched — %s — check which of the two holds your data before removing either", paths.DataDir, left)
	}
	alayaSys, err := alaya.Open(alayaDir, alaya.Options{
		Bus:          bus,
		EmbeddingDim: cfg.Alaya.Embedding.Dim,
	})
	if err != nil {
		return fmt.Errorf("alaya: %w", err)
	}
	defer func() { _ = alayaSys.Close() }()
	if seedPath != "" { // the conformance fixture's memory seed, then exit (memory-browse)
		if err := seedMemory(ctx, alayaSys, alayaDir, seedPath); err != nil {
			return err
		}
		log.Printf("zbotd: --seed-memory: seeded %s from %s", alayaDir, seedPath)
		return nil
	}
	// Agent tool plane: builtin tools + the seven alaya tools
	// (memory/knowledge), merged — the add-chitta-engine-tools change (archived; the capability is Alaya).
	alayaTools := alayaSys.ToolProvider(domain.AlayaHostContext{Source: domain.SourceAgent, AgentID: "root"})
	allTools := tools.Multi(tools.BuiltinProvider{}, alayaTools)

	rerank := true
	if cfg.Alaya.Recall.Rerank != nil {
		rerank = *cfg.Alaya.Recall.Rerank
	}
	alayaSys.ConfigureRecall(domain.RecallSettings{
		WeightKeyword:       cfg.Alaya.Recall.Weights.Keyword,
		WeightVector:        cfg.Alaya.Recall.Weights.Vector,
		WeightGraph:         cfg.Alaya.Recall.Weights.Graph,
		BlendRecency:        cfg.Alaya.Recall.BlendRecency,
		BlendConfidence:     cfg.Alaya.Recall.BlendConfidence,
		BlendMentions:       cfg.Alaya.Recall.BlendMentions,
		RecencyHalfLifeDays: cfg.Alaya.Recall.HalflifeDays,
		MMRLambda:           cfg.Alaya.Recall.MMRLambda,
		Rerank:              rerank,
		RerankTop:           cfg.Alaya.Recall.RerankTop,
	})
	// Embedding producer: attach ONLY when the setup-warmed model cache
	// is present — a cold cache would download at runtime (local-first
	// violation); keyword+graph recall covers the gap.
	// The embedding model cache lives under the home (daemon-parity-2
	// D-N4). The tokenizer library's cache dir is created at ITS package
	// init from GO_TOKENIZER — a launcher's job (`zbot daemon start` sets
	// it; a directly launched zbotd creates an empty ~/.cache/tokenizer).
	// The embedding producer (memory-recall-embeddings): the gate, the
	// drain and the state live in embedding.go.
	embedStatus := wireEmbeddingProducer(ctx, cfg, home, alayaSys, log.Printf)

	// Quick chat's BASE plane is EMPTY (operator direction: no clock,
	// no echo, no alaya tools on the lean surface) — the ward + MCP
	// planes mount per exchange in wireChatToolPlane below. Memory
	// rides the ## Context section, not tools.
	chatSvc := chat.NewStoreBacked(db, provStore, providers.NewChatClient(), emptyProvider{}, bus, nil)

	// Ward vault: user data OUTSIDE ~/.zbot (default ~/Documents/wards,
	// config wards.vault_root override). Bootstrap creates it and seeds
	// the archetype templates write-once; the daemon then only reads it.
	vaultRoot, err := wards.ResolveVaultRoot(cfg.Wards.VaultRoot, home)
	if err != nil {
		return err // names config.yaml: wards.vault_root and the reason
	}
	if err := wards.Bootstrap(ctx, vaultRoot); err != nil {
		return fmt.Errorf("ward vault bootstrap: %w", err)
	}
	wardVault, err := wards.Open(ctx, vaultRoot)
	if err != nil {
		return fmt.Errorf("ward vault open: %w", err)
	}
	// Ward v2: existing wards gain the new homes additively
	// (wiki/reports/apps + .zbot/config.yaml; nothing moves).
	if err := wards.MigrateV2(ctx, vaultRoot); err != nil {
		return fmt.Errorf("ward vault v2 migration: %w", err)
	}

	// Composed system prompt: static sections for BOTH surfaces (chat
	// is static-only; goal runs add dynamic sections in the wrapper).
	composePersona := func() (string, error) {
		return sysprompt.Compose(cfg.SystemPrompt, reg.Snapshot())
	}
	// The lean persona + memory recall (the session model: quick chat is
	// persona + Context and nothing more; the research discipline joins
	// via the wrapper's composed prompt).
	wireLeanChat(chatSvc, cfg, reg, alayaSys)

	// Engine: eino adapter over the provider plane + store + builtins;
	// the registry snapshot supplies agent definitions (delegation).
	eng := einoengine.New(provStore, db, bus, allTools, reg.Snapshot)
	// Ward hosting (slice 3): root goal runs gain the ward tool plane
	// (ward_use/ward_create + ward-scoped file tools) with a sticky
	// per-session active ward.
	eng.SetWardVault(func() *wards.Vault { return wardVault })
	// The operator's hold on nesting (delegation.max_depth; default 1:
	// the root delegates, children never — regardless of agent grants).
	eng.SetDepthCap(cfg.Delegation.MaxDepth)
	// The run path (engine_loop: legacy during the transition, adk after
	// the delegation slice). Unknown values never reach here: Load is strict.
	if err := eng.SetLoop(cfg.EngineLoop); err != nil {
		return fmt.Errorf("engine loop: %w", err)
	}
	// The context budget (engine-adk-spine slice 1): tool results capped
	// by bytes (head + ranged re-read), in-run summarization for roots and
	// children at the compaction threshold, the optional cheap summarizer
	// (D4), skills on demand (D3). The reasoning effort (D5) is per agent.
	eng.SetRunOptions(einoengine.RunOptions{
		ToolResultCap:     cfg.Compaction.ToolResultCap,
		SummarizeAt:       cfg.Compaction.MaxContextTokens - cfg.Compaction.ReserveOutputTokens,
		ProgressiveSkills: cfg.Skills.Injection == config.SkillsProgressive,
	})
	// In-run compaction: the kernel policy (internal/compaction behind
	// domain.Compactor — the Compaction Rule) bound per run to the run's
	// model for the summary; `compaction.summarizer` overrides it with a
	// cheap model (decision D4). The adapter only bridges it.
	hookRunner := &hooks.Runner{Snapshot: reg.Snapshot}
	eng.SetHookRunner(hookRunner)
	// The policy's own Hooks stays nil: the engine's compaction bridge raises
	// PreCompact through runHook so the decision is emitted with attribution.
	compactor := &compaction.Service{Summarizer: compaction.LLMSummarizer{Completer: llmCaller{provStore, providers.NewChatClient()}}}
	if cfg.Compaction.Summarizer != "" {
		p, m, _ := strings.Cut(cfg.Compaction.Summarizer, "/") // syntax validated at load
		compactor.DefaultModel = &compaction.ModelRef{Provider: p, Model: m}
	}
	eng.SetCompactorFactory(func(providerName, modelID string) domain.Compactor {
		return compactor.For(compaction.ModelRef{Provider: providerName, Model: modelID})
	})

	// Resource index: registry snapshot + probed MCP tools → alaya
	// reserved kinds; reconciled on boot (the coalescing worker's
	// initial signal) and on every registry change.
	resIndex := &resourceindex.Indexer{
		Sys:  alayaSys,
		Host: domain.AlayaHostContext{Source: domain.SourceDistiller, AgentID: "resource-index"},
	}

	// Model catalog: warm from the store, persist every refresh — before
	// the intent middleware, whose limits seam reads it.
	catalog := restoreCatalog(db)
	runEngine := wireIntentMiddleware(intentDeps{
		cfg: cfg, reg: reg, db: db, bus: bus, eng: eng, provStore: provStore, catalog: catalog,
		wardVault: wardVault, alaya: alayaSys, resIndex: resIndex, composePersona: composePersona,
		configDir: paths.ConfigDir(""), ctx: ctx,
	})

	// The retrieval plane (ward-v2): configured stdio MCP servers stay
	// connected; root engine runs mount their tools live (search!).
	mcpExec := wireRetrievalPlane(ctx, eng, reg.Snapshot)

	// Quick chat's tool plane (operator direction): ward read/write/
	// shell + the live MCP tools — no clock/echo/alaya tools.
	wireChatToolPlane(chatSvc, wardVault, mcpExec, db, bus)

	// The session model (add-chat-modes): research sessions run the
	// engine pipeline in their own transcript, and ward enters update
	// the session-row binding.
	wireSessionModel(chatSvc, eng, runEngine, db)

	// An operator-selected non-loopback bind adapts the request guard
	// (Host enforcement is a loopback-posture defense; see guard.go).
	if bindHost, _, err := net.SplitHostPort(cfg.Server.Address); err == nil {
		server.SetExposedBind(exposedBindFor(bindHost))
	}

	// Scheduler: cron-fired goal runs over the registry + engine —
	// the WRAPPED engine, so scheduled root goals get the middleware
	// like every other goal run.
	sched := scheduler.New(reg, runEngine, bus, func() string { return fmt.Sprintf("evt-sched-%d", time.Now().UnixNano()) }, nil, filepath.Join(paths.DataDir, "scheduler-state.json"))
	daemonSrv := server.New(provStore, providers.NewClient(), catalog, chatSvc, runEngine, bus, db, reg, mcpclient.GoSDKProber{}, sched, wardVault, version)
	// health's memory.embeddings (memory-recall-embeddings D-E1).
	daemonSrv.SetMemoryStatus(memoryStatusProvider(alayaSys, embedStatus))
	daemonSrv.SetOntologyService(alayaSys)          // the knowledge types surface (knowledge-ontology D-O10)
	daemonSrv.SetAlayaReader(alayaReader{alayaSys}) // the memory browse surface (memory-browse)
	// The OpenAI-compatible channel's optional bearer guard
	// (server.api_token; empty = loopback posture).
	daemonSrv.SetHome(home) // --home reaches every file the server writes (daemon-parity-2 D-N1)
	// POST /api/admin/shutdown IS the SIGTERM path: it cancels the run
	// context (the child of main's signal context), exactly as a signal does.
	daemonSrv.SetShutdown(runCancel)
	daemonSrv.SetV1Token(cfg.Server.ApiToken)
	daemonSrv.SetWardDropper(eng.DropWard)
	daemonSrv.SetSkillHub(skillhub.NewHTTPIndexClient(), skillhub.NewGitHubRepoFetcher(), skillStore)
	// The Intent Analysis card: the wrapped engine is the probe, the
	// config dir locates the settings file, config.yaml's kill-switch
	// shows in the derivation.
	if wrapper, ok := runEngine.(*intent.Wrapper); ok {
		daemonSrv.SetIntentTester(wrapper)
	}
	daemonSrv.SetIntentEnabled(cfg.Intent.On())
	daemonSrv.SetIntentConfigDir(paths.ConfigDir(""))
	// Probed MCP tools flow into the resource index (bounded context:
	// indexing is best-effort, never blocks the probe response).
	daemonSrv.SetMCPToolIndexer(func(server string, tools []mcpclient.Tool) {
		infos := make([]resourceindex.ToolInfo, len(tools))
		for i, t := range tools {
			infos[i] = resourceindex.ToolInfo{Name: t.Name, Description: t.Description}
		}
		indexCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := resIndex.IndexTools(indexCtx, server, infos); err != nil {
			log.Printf("zbotd: mcp tool index failed for %s: %v", server, err)
		}
	})

	srv := &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           daemonSrv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Graceful shutdown on SIGINT/SIGTERM: in-flight requests drain,
	// then the daemon exits. Provider config changes apply on restart.
	go sched.Run(ctx)

	// Distiller: sessions → alaya (trusted seam, source: distiller).
	// Settings re-read each pass from the daemon-managed
	// distillation.json (Settings → Advanced); ticker-only in v1.
	go distiller.New(alayaSys, storeSource{db}, llmCaller{provStore, providers.NewChatClient()},
		&distiller.FileSettings{Dir: paths.ConfigDir("")},
		func(format string, args ...any) { log.Printf("zbotd: "+format, args...) }).
		Run(ctx)

	// Registry hot-reload: external config edits land without a restart.
	watcher, err := reg.Watch(ctx, registry.Dirs{
		Prompts:    paths.ConfigDir("prompts"),
		Agents:     paths.AgentsDir,
		Skills:     paths.SkillsDir,
		Hooks:      paths.HooksDir,
		MCPs:       paths.ConfigDir("mcps"),
		Schedules:  paths.ConfigDir("schedules"),
		ConfigFile: paths.ConfigFile,
	})
	if err != nil {
		return fmt.Errorf("registry watch: %w", err)
	}
	// Resource index follows the registry: every change SIGNALS a
	// coalescing worker (the watcher callback must not block — sync
	// does alaya I/O; the worker takes the latest snapshot).
	indexDirty := make(chan struct{}, 1)
	indexDirty <- struct{}{} // register before startup sync: no gap at the seam
	go func() {
		for range indexDirty {
			if err := resIndex.Sync(ctx, reg.Snapshot()); err != nil {
				log.Printf("zbotd: resource index sync failed: %v", err)
			}
		}
	}()
	watcher.OnChange(func(registry.Change) {
		mcpExec.Refresh(context.WithoutCancel(ctx)) // live tools follow the registry
		select {                                    // coalesce: one pending signal is enough
		case indexDirty <- struct{}{}:
		default:
		}
	})

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Printf("zbotd %s listening on %s (home %s, %d provider(s))", version, cfg.Server.Address, home, len(cfg.Providers))

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
	case <-ctx.Done():
		return gracefulStop(srv, ctx)
	}
	return nil
}

// gracefulStop drains in-flight requests within the grace (an open event
// stream can hold the process to it — the pre-existing SIGTERM behavior).
func gracefulStop(srv *http.Server, ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// llmCaller adapts the provider plane to the distiller's LLMCaller.
type llmCaller struct {
	store  *providers.Store
	client *providers.ChatClient
}

func (l llmCaller) Complete(ctx context.Context, provider, model, system, user string) (string, error) {
	return l.CompleteWith(ctx, provider, model, system, user, nil)
}

// CompleteWith carries extra request-body parameters (the intent
// analyzer's provider knobs, e.g. z.ai reasoning_effort=low).
func (l llmCaller) CompleteWith(ctx context.Context, provider, model, system, user string, extra map[string]any) (string, error) {
	s, _, err := l.CompleteUsage(ctx, provider, model, system, user, extra)
	return s, err
}

// CompleteUsage is the analyzer's accounting seam: the completion plus
// its REQUEST usage. A provider's 4xx rejection of the body is typed
// (intent.ErrRequestRejected) so the analyzer can retry once without
// max_tokens.
func (l llmCaller) CompleteUsage(ctx context.Context, provider, model, system, user string, extra map[string]any) (string, intent.Usage, error) {
	p, token, err := l.store.ResolvedLookup(ctx, provider)
	if err != nil {
		return "", intent.Usage{}, fmt.Errorf("resolve provider %s: %w", provider, err)
	}
	messages := []providers.ChatMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: user},
	}
	resp, err := l.client.ChatCompletionWithBody(ctx, p, model, token, messages, nil, extra)
	if err != nil {
		// Only a 400 (the body the provider refused) is the rejection the
		// analyzer retries without max_tokens; auth/rate-limit 4xx are
		// plain failures.
		var failure *providers.Failure
		if errors.As(err, &failure) && failure.Status == http.StatusBadRequest {
			return "", intent.Usage{}, fmt.Errorf("%w (%d): %w", intent.ErrRequestRejected, failure.Status, err)
		}
		return "", intent.Usage{}, err
	}
	return resp.Message.Content, intent.Usage{PromptTokens: resp.Usage.PromptTokens, CompletionTokens: resp.Usage.CompletionTokens}, nil
}

// analysisWindow is the wrapper's limits seam: the catalog's window for
// the model (Ollama-discovered or persisted), the limits table, then
// the fallback — the one resolution chain, with its source.
func analysisWindow(store *providers.Store, catalog *providers.Catalog) func(provider, model string) (int, domain.IntentWindowSource) {
	return func(provider, model string) (int, domain.IntentWindowSource) {
		window, source := providers.ResolveWindow(catalog.ModelOrID(provider, model), store.Limits())
		return window, domain.IntentWindowSource(source)
	}
}

// alayaReader adapts the system to the server's narrow AlayaReader: the
// browse reads (the agent's, minus the daemon-internal kinds).
type alayaReader struct{ sys *alaya.System }

func (a alayaReader) Recall(ctx context.Context, req domain.RecallRequest) (domain.Page[domain.RecallHit], error) {
	return a.sys.BrowseRecall(ctx, req)
}

func (a alayaReader) History(ctx context.Context, id string) ([]domain.MemoryRecord, bool, bool, error) {
	return a.sys.BrowseHistory(ctx, id)
}

func (a alayaReader) FindEntities(ctx context.Context, req domain.EntitySearchRequest) (domain.Page[domain.Entity], error) {
	return a.sys.FindEntities(ctx, req)
}

func (a alayaReader) About(ctx context.Context, req domain.ExploreRequest) (domain.Dossier, error) {
	return a.sys.BrowseAbout(ctx, req)
}

// exposedBindFor reports whether a bind host puts the daemon beyond the
// loopback: a wildcard ("0.0.0.0", "::") — INCLUDING the empty host of
// ":port", which listens on every interface — or any non-loopback IP
// (memory-browse G1b: the empty host was read as loopback).
func exposedBindFor(host string) bool {
	if host == "" || host == "0.0.0.0" || host == "::" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && !ip.IsLoopback()
}
