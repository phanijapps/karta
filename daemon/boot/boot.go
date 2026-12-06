// Command zbotd is the local-first Karta daemon: it resolves the control
// plane, strictly loads config.yaml, and serves the contract surface on
// the configured loopback address. Wiring only — behavior lives in
// internal/*.
package boot

import (
	"github.com/google/uuid"
	"io/fs"
	"path/filepath"
	"zbot/daemon/warddelete"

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
	"zbot/shard/memory/distiller"
	"zbot/zh/domain"

	einoengine "zbot/shard/engine/eino"

	"zbot/daemon/chat"
	"zbot/daemon/mcpprobe"
	"zbot/daemon/scheduler"
	"zbot/daemon/server"
	"zbot/daemon/skillhub"
	"zbot/shard/engine/config"
	"zbot/shard/engine/enginepiece"
	"zbot/shard/engine/hooks"
	"zbot/shard/engine/modelrouting"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	zbotstore "zbot/shard/engine/store"
	"zbot/zh/eventbus"

	"zbot/shard/engine/intent"
	"zbot/shard/engine/resourceindex"
	"zbot/shard/engine/sysprompt"
	tools "zbot/shard/tools/core"
)

// version is stamped via -ldflags "-X main.version=..." in releases.
var version = "dev"

// Config is what a product gives the recipe: where its home is, whether
// it has wards (nil provider = the ward seams stay unbound — 07's
// daemon), an optional embedded UI, and the binary's name for logs.
type Config struct {
	Name  string
	Home  string
	Wards domain.WardProvider
	UI    fs.FS
}

// Main is the binary entry both products share: flags, the one context
// root, the one-time setup, then Run. A product's main is one line:
// boot.Main(boot.Config{Name: "zbotd"}) — or with a vault and a UI.
func Main(cfg Config) {
	homeFlag := flag.String("home", cfg.Home, "z-Bot home root (default ~/.zbot; ZBOT_HOME also honored)")
	seedFlag := flag.String("seed-memory", "", "write a fixture seed (JSON: sessions with observations, entities, relationships) through the real distillation path into a FRESH home's alaya and exit — conformance fixtures only")
	setupFlag := flag.Bool("setup", false, "run the one-time setup (the embedding runtime and model under the home) and exit — the daemon itself never downloads")
	flag.Parse()

	// The one context root (go-rules 2.2: Background only in main). It
	// is created before any wiring so bootstrap-era work is cancellable.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *setupFlag { // the one-time setup, then exit — never the daemon
		if err := runSetup(ctx, os.Stdout, flag.CommandLine); err != nil {
			fmt.Fprintln(os.Stderr, cfg.Name+" --setup:", err)
			os.Exit(1)
		}
		return
	}

	if err := Run(ctx, cfg, *homeFlag, *seedFlag); err != nil {
		log.Fatalf("%s: %v", cfg.Name, err)
	}
}

// Run is the recipe: bootstrap the home, compose every shard and the
// daemon over the plate, serve until the context ends. cfg.Wards decides
// whether the ward seams are bound (08): nil = exactly 07's daemon.
func Run(ctx context.Context, prod Config, homeFlag, seedPath string) error {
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

	// Control-plane registry, mounted as a compose piece (the mount list is
	// the one front door — see mount.go). Load errors are logged by the
	// piece; the registry isolates bad files and loads what it can.
	dirs := registry.Dirs{
		Prompts:    paths.ConfigDir("prompts"),
		Agents:     paths.AgentsDir,
		Skills:     paths.SkillsDir,
		Hooks:      paths.HooksDir,
		MCPs:       paths.ConfigDir("mcps"),
		Schedules:  paths.ConfigDir("schedules"),
		ConfigFile: paths.ConfigFile,
	}
	mounted, err := mountAll(ctx, dirs, log.Default())
	if err != nil {
		return err
	}
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := mounted.Shutdown(shutCtx); err != nil {
			log.Printf("zbotd: shutdown: %v", err)
		}
	}()
	reg := mounted.getRegistry()

	db, err := zbotstore.Open(paths.DataDir + "/zbot.db")
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer func() { _ = db.Close() }()
	// Stamp this daemon lifetime, then close any run still marked running
	// from a PREVIOUS lifetime: its process is gone and will never write a
	// terminal status (a restart mid-call orphans it). Own-lifetime runs
	// are untouched — the stamp is what tells them apart.
	zbotstore.SetDaemonID(zbotstore.DaemonID(uuid.NewString()))
	if _, err := db.SweepOrphans("interrupted: the daemon restarted while this run was in flight"); err != nil {
		return fmt.Errorf("store: %w", err)
	}

	bus := eventbus.New()

	// Memory is a compose piece; the process-level facts it needs (the
	// LadybugDB extension directory, the one-time data-directory rename,
	// the fresh-home check for --seed-memory) are resolved in mount.go
	// next to the piece, because a piece must not mutate state it cannot undo.
	memReq, alayaDir, err := resolveMemoryRequest(cfg, paths.DataDir, bus, seedPath != "")
	if err != nil {
		return err
	}
	if err := mounted.mountMemory(ctx, memReq); err != nil {
		return err
	}
	alayaSys := mounted.getMemory()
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
	allTools := domain.Multi(tools.BuiltinProvider{}, alayaTools)

	// Recall settings are applied inside the memory piece's On, atomically
	// with the open: nothing downstream can observe a half-configured system.

	// The embeddings producer is a compose piece (Needs memory): a chain of
	// preconditions — warm model cache, provisioned ONNX runtime, embedder
	// init, a smoke embedding — that never downloads. An unprovisioned
	// machine yields an ACTIVE piece publishing "off" with a reason code;
	// the health surface reports it (memoryStatusProvider, a server adapter
	// that stays here like alayaReader). Off drains the worker.
	embedOut, err := mounted.mountEmbeddings(ctx, cfg.Alaya.Embedding.Model, home, log.Printf)
	if err != nil {
		return err
	}
	embedStatus := mounted.getEmbeddings(embedOut)

	// Quick chat's BASE plane is EMPTY (operator direction: no clock,
	// no echo, no alaya tools on the lean surface) — the ward + MCP
	// planes mount per exchange in wireChatToolPlane below. Memory
	// rides the ## Context section, not tools.
	chatSvc := chat.NewStoreBacked(db, provStore, providers.NewChatClient(), emptyProvider{}, bus, nil)

	// Wards are a PRODUCT concern (06, Decision 3): the vault lives in
	// agent-jk, which calls this recipe with a provider. A nil provider
	// (zbotd) leaves every ward seam unbound — the routes are not mounted
	// (404), the restart recovery is skipped, nothing else changes.
	var wardProvider domain.WardProvider
	var wardVault domain.WardVault
	if prod.Wards != nil {
		wardProvider = prod.Wards
		wardVault = prod.Wards.Vault()
		if wardVault != nil {
			// Resume a ward deletion a previous daemon staged before a crash
			// (the one vault write the constitution gives the daemon).
			if err := (warddelete.Coordinator{Store: db, Root: wardVault.Root()}).Recover(ctx); err != nil {
				return fmt.Errorf("ward deletion recovery: %w", err)
			}
		}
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

	// Engine: a compose piece (the mount list is the one front door). The
	// recipe below — the ordered setters, the catalog and budget derived
	// mid-way — is WIRING and stays here, in the composition root; the
	// piece owns the engine's lifecycle. catalog and budget come back out
	// of the recipe for the consumers further down.
	var catalog *providers.Catalog
	var budget func(provider, model string) (int, error)
	if err := mounted.mountEngine(ctx, enginepiece.Deps{
		ProviderStore: provStore, Store: db, Bus: bus, Tools: allTools, Snapshot: reg.Snapshot,
	}, func(eng *einoengine.Adapter) error {
		// Ward hosting: bound only when a product gave the recipe a ward
		// provider (08); with none, the engine's "wards" slot stays
		// unbound and its ward tool plane never mounts (05).
		if wardProvider != nil {
			eng.SetWardProvider(wardProvider)
		}
		eng.SetDepthCap(cfg.Delegation.MaxDepth) // operator's hold on nesting; default 1: root delegates, children never
		eng.SetParallelLimit(cfg.Delegation.MaxParallelChildren)
		// The run path (engine_loop: legacy during the transition, adk after
		// the delegation slice). Unknown values never reach here: Load is strict.
		if err := eng.SetLoop(cfg.EngineLoop); err != nil {
			return fmt.Errorf("engine loop: %w", err)
		}
		// Exact-evidence policy: retain the approved tool result in the model
		// request, then use the context guard rather than silently offloading it.
		// Compaction and skill provisioning stay behind their existing seams.
		catalog = restoreCatalogAndRouting(db, eng, provStore)
		budget = modelrouting.ModelInputBudget(provStore, catalog)
		eng.SetRunOptions(einoengine.RunOptions{
			InputBudget:   budget,
			ToolResultCap: 0, // exact-evidence policy: legacy cap remains readable
			// No SummarizeAt from config: the reclaim target is derived from the
			// resolved budget (70% of it) so one number drives compaction and the
			// send guard alike.
			ProgressiveSkills: cfg.Skills.Injection == config.SkillsProgressive,
		})
		// In-run compaction: the kernel policy (internal/compaction behind
		// domain.Compactor — the Compaction Rule) bound per run to the run's
		// model for the summary; `compaction.summarizer` overrides it with a
		// cheap model (decision D4). The adapter only bridges it.
		eng.SetHookRunner(&hooks.Runner{Snapshot: reg.Snapshot})
		// The policy's own Hooks stays nil: the engine's compaction bridge raises
		// PreCompact through runHook so the decision is emitted with attribution.
		configureCompactors(eng, provStore, budget, paths, cfg.Compaction.Summarizer)
		wireSessionState(eng, db)
		return nil
	}); err != nil {
		return err
	}
	eng := mounted.getEngine()

	// Resource index: registry snapshot + probed MCP tools → alaya
	// reserved kinds; reconciled on boot (the coalescing worker's
	// initial signal) and on every registry change.
	resIndex := &resourceindex.Indexer{
		Sys:  alayaSys,
		Host: domain.AlayaHostContext{Source: domain.SourceDistiller, AgentID: "resource-index"},
	}

	// The intent middleware is a compose piece — the plate's first consumer
	// (Needs registry, memory, engine; re-forms if any is replaced). The
	// recipe is wiring and stays here; intentpiece owns the lifecycle.
	intentOut, err := mounted.mountIntent(ctx, intentDeps{
		cfg: cfg, db: db, bus: bus, provStore: provStore, catalog: catalog,
		wardVault: wardVault, resIndex: resIndex, composePersona: composePersona,
		configDir: paths.ConfigDir(""), ctx: ctx,
	}, intentRecipe)
	if err != nil {
		return err
	}
	runEngine := domain.AgentEngine(mounted.getIntent(intentOut))
	// The MCP retrieval plane is a compose piece; Off kills its server processes.
	mcpExec := mounted.mountTools(ctx, eng, log.Printf)

	// Quick chat's tool plane (operator direction): ward read/write/
	// shell + the live MCP tools — no clock/echo/alaya tools.
	wireChatToolPlane(chatSvc, wardProvider, mcpExec, db, bus, catalog)

	// The session model (add-chat-modes): research sessions run the
	// engine pipeline in their own transcript, and ward enters update
	// the session-row binding.
	wireSessionModel(chatSvc, eng, runEngine, db, wardVault != nil)

	// An operator-selected non-loopback bind adapts the request guard
	// (Host enforcement is a loopback-posture defense; see guard.go).
	if bindHost, _, err := net.SplitHostPort(cfg.Server.Address); err == nil {
		server.SetExposedBind(exposedBindFor(bindHost))
	}

	// Scheduler: cron-fired goal runs over the registry + engine —
	// the WRAPPED engine, so scheduled root goals get the middleware
	// like every other goal run.
	sched := scheduler.New(reg, runEngine, bus, func() string { return fmt.Sprintf("evt-sched-%d", time.Now().UnixNano()) }, nil, filepath.Join(paths.DataDir, "scheduler-state.json"))
	sched.SetRunAdmission(chatSvc.TrySessionLease)
	daemonSrv := server.New(provStore, providers.NewClient(), catalog, chatSvc, runEngine, bus, db, reg, mcpprobe.GoSDKProber{}, sched, wardVault, version)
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
	// Research-run recovery is a compose piece (a consumer with a real
	// Off: the synthesis service's Shutdown drains its workers). The recipe
	// applies the engine's recovery-facing setters and builds the service;
	// the server is wired to it here, after mount.
	recoveryOut, err := mounted.mountRecovery(ctx, recoveryDeps{
		db: db, providerStore: provStore, catalog: catalog, vault: wardVault, bus: bus,
		budget: budget, slowObservationMS: cfg.Execution.SlowObservationMS,
	}, recoveryRecipe, func(err error) { log.Printf("zbotd: %v", err) })
	if err != nil {
		return err
	}
	recovery := mounted.getRecovery(recoveryOut)
	daemonSrv.SetWardDropper(eng.DropWard)
	daemonSrv.SetSourceIndexDropper(eng.DropSourceIndex)
	daemonSrv.SetSynthesisService(recovery)
	daemonSrv.SetWardEvictor(eng.EvictWard)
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
	daemonSrv.SetMCPToolIndexer(func(server string, tools []mcpprobe.Tool) {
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
	go distiller.New(alayaSys, storeSource{db: db, localPolicy: modelrouting.WardLocalOnly(wardVault, db, eng.ActiveWardName)}, llmCaller{provStore, providers.NewChatClient()},
		&distiller.FileSettings{Dir: paths.ConfigDir("")},
		func(format string, args ...any) { log.Printf("zbotd: "+format, args...) }).
		Run(ctx)

	// Registry hot-reload is live from mount (the piece owns the watcher).
	// Everything that must follow config edits subscribes through reg;
	// the piece's Off stops the watcher at shutdown.
	//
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
	reg.Subscribe(func(registry.Change) {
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

// exposedBindFor reports whether a bind host puts the daemon beyond the
// loopback — and FAILS CLOSED: a wildcard ("0.0.0.0", "::"), the empty
// host of ":port" (every interface), any non-loopback IP, and anything the
// daemon cannot prove is loopback (a hostname, a scoped IPv6 address) read
// as exposed (memory-browse G1b, G2 P1-1).
func exposedBindFor(host string) bool {
	if host == "localhost" {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}
