package main

// mount.go is the mount list: the daemon's one front door. Every capability
// that is a compose piece is mounted here, and nowhere else. A piece not in
// this list does not exist (constitution: one front door; a piece that wires
// itself into five places can never be removed).
//
// Adoption is incremental by design. Registry, memory and engine are mounted here; the
// hand-written wiring in main.go for everything else is strangled one piece
// at a time as each gets its jacket under internal/pieces. See
// openspec/changes/add-composition-runtime.

import (
	"context"
	"fmt"
	"log"

	"zbot/backend/alaya"
	"zbot/backend/internal/compose"
	"zbot/backend/internal/config"
	"zbot/backend/internal/domain"
	einoengine "zbot/backend/internal/engine/eino"
	"zbot/backend/internal/eventbus"
	"zbot/backend/internal/intent"
	"zbot/backend/internal/mcpclient"
	"zbot/backend/internal/pieces/embeddingpiece"
	"zbot/backend/internal/pieces/enginepiece"
	"zbot/backend/internal/pieces/intentpiece"
	"zbot/backend/internal/pieces/mcpbridgepiece"
	"zbot/backend/internal/pieces/memorypiece"
	"zbot/backend/internal/pieces/recoverypiece"
	"zbot/backend/internal/pieces/registrypiece"
	"zbot/backend/internal/registry"
	"zbot/backend/internal/synthesis"
)

// memoryRequest is what mountAll needs to open memory: everything the
// composition root resolved (directory, recall settings, bus) without the
// piece knowing how.
type memoryRequest struct {
	Dir     string
	Options alaya.Options
	Recall  domain.RecallSettings
}

// mounts is what the daemon runs. The plate outlives every request; it is
// shut down once, at process exit, by Shutdown.
type mounts struct {
	plate    *compose.Plate
	registry *compose.Slot[*registry.Registry]
	memory   *compose.Slot[*alaya.System]
	engine   *compose.Slot[*einoengine.Adapter]
}

// mountAll builds the plate, declares every slot, and mounts the pieces
// whose dependencies exist at composition time. It returns once they are
// live, so a broken config tree fails startup here rather than later.
//
// Memory is mounted separately by mountMemory because it needs the
// eventbus, which the composition root creates after the store — the
// mount list records the order; main.go follows the dependency order.
func mountAll(ctx context.Context, dirs registry.Dirs, logger *log.Logger) (*mounts, error) {
	p := compose.New()
	m := &mounts{plate: p}
	m.registry = compose.NewSlot[*registry.Registry](p, "registry")
	m.memory = compose.NewSlot[*alaya.System](p, "memory")
	m.engine = compose.NewSlot[*einoengine.Adapter](p, "engine")

	ps := p.Mount(&registrypiece.Registry{
		Dirs: dirs,
		Slot: m.registry,
		Log:  func(err error) { logger.Printf("zbotd: registry: %v", err) },
	})
	switch err := ps.Wait(ctx); {
	case err == nil:
		return m, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	default:
		return nil, fmt.Errorf("mount registry: %w", err)
	}
}

// mountMemory mounts the memory piece once its dependency (the bus) is
// available, and waits for the database to be open.
func (m *mounts) mountMemory(ctx context.Context, mem *memoryRequest) error {
	mp := m.plate.Mount(&memorypiece.Memory{Dir: mem.Dir, Options: mem.Options, Recall: mem.Recall, Slot: m.memory})
	switch err := mp.Wait(ctx); {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	default:
		return fmt.Errorf("mount memory: %w", err)
	}
}

// registry returns the live config registry through its slot — the only
// way the rest of the daemon is allowed to reach it.
func (m *mounts) getRegistry() *registry.Registry {
	reg, _, ok := m.registry.Get()
	if !ok {
		// mountAll returned successfully, so this is unreachable unless the
		// piece was unmounted out from under us; fail loudly, not silently.
		panic("mounts: registry slot is unbound")
	}
	return reg
}

// memory returns the live memory system through its slot, or nil when the
// daemon runs without memory.
func (m *mounts) getMemory() *alaya.System {
	sys, _, _ := m.memory.Get()
	return sys
}

// mountEngine mounts the engine piece once its dependencies exist, running
// the root's Configure recipe inside On, and waits for it to be live.
func (m *mounts) mountEngine(ctx context.Context, deps enginepiece.Deps, configure func(*einoengine.Adapter) error) error {
	ps := m.plate.Mount(&enginepiece.Engine{Deps: deps, Configure: configure, Slot: m.engine})
	switch err := ps.Wait(ctx); {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	default:
		return fmt.Errorf("mount engine: %w", err)
	}
}

// engine returns the live engine through its slot.
func (m *mounts) getEngine() *einoengine.Adapter {
	eng, _, ok := m.engine.Get()
	if !ok {
		panic("mounts: engine slot is unbound")
	}
	return eng
}

// Shutdown unmounts every piece in reverse mount order and waits for each
// to finish unloading. Pieces that registered teardown through the plate
// need nothing else; a piece with an external process closes it in its undo.
func (m *mounts) Shutdown(ctx context.Context) error {
	// Reverse mount order: consumers of a slot unmount before its provider
	// (the plate would drain them anyway; the order keeps it visible).
	for _, name := range []string{"recovery", "intent", "embeddings", "mcp", "engine", "memory", "registry"} {
		if err := m.plate.Unmount(ctx, name); err != nil {
			return fmt.Errorf("unmount %s: %w", name, err)
		}
	}
	return nil
}

// resolveMemoryRequest turns the alaya config section into what the memory
// piece needs. It also performs the three process-level facts that belong
// to the composition root rather than to a piece, because none of them can
// be undone by an Off:
//
//   - alaya.SetExtensionDir: a package global selecting the vendored
//     LadybugDB extension files (a configured directory wins over the
//     exe-dir and working-directory walks; daemon-parity-2 D-N2).
//   - alaya.DataDir: the one-time rename of the pre-rename directory —
//     the ONLY sanctioned resolver. A legacy directory left beside it is
//     reported, never touched.
//   - the --seed-memory fresh-home check (G2 P1-4): the fixture seed must
//     refuse an existing database BEFORE anything opens it.
//
// dataDir is the home's data directory; seedFresh is true when the seed
// flag is set. The returned request carries the bus and the recall
// settings resolved from cfg, so the piece's On is the one place memory
// becomes fully configured.
func resolveMemoryRequest(cfg config.Config, dataDir string, bus *eventbus.Bus, seedFresh bool) (*memoryRequest, string, error) {
	alaya.SetExtensionDir(cfg.Alaya.ExtensionDir) // "" keeps the walks
	if seedFresh {
		if err := seedTargetFresh(dataDir); err != nil {
			return nil, "", err
		}
	}
	alayaDir, err := alaya.DataDir(dataDir)
	if err != nil {
		return nil, "", err
	}
	for _, left := range alaya.LegacyDirs(dataDir) {
		log.Printf("zbotd: alaya/ is in use; a legacy directory sits next to it under %s, left untouched — %s — check which of the two holds your data before removing either", dataDir, left)
	}

	rerank := true
	if cfg.Alaya.Recall.Rerank != nil {
		rerank = *cfg.Alaya.Recall.Rerank
	}
	return &memoryRequest{
		Dir:     alayaDir,
		Options: alaya.Options{Bus: bus, EmbeddingDim: cfg.Alaya.Embedding.Dim},
		Recall: domain.RecallSettings{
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
		},
	}, alayaDir, nil
}

// mountIntent mounts the intent middleware — the first consumer: it Needs
// the registry, memory and engine slots — runs the root's recipe, and waits
// for the wrapper goal runs use. The out slot is created here: the plate is
// the front door, so the invocation lives here, not in main.go.
func (m *mounts) mountIntent(ctx context.Context, deps intentDeps, recipe func(intentpiece.Live, intentDeps) (*intent.Wrapper, func(), error)) (*compose.Slot[*intent.Wrapper], error) {
	out := compose.NewSlot[*intent.Wrapper](m.plate, "goal_engine")
	ps := m.plate.Mount(&intentpiece.Piece[intentDeps]{
		Slots: intentpiece.Slots{Registry: m.registry, Memory: m.memory, Engine: m.engine},
		Deps:  intentpiece.Deps[intentDeps]{Raw: deps},
		Slot:  out,
		Configure: func(live intentpiece.Live, d intentpiece.Deps[intentDeps]) (*intent.Wrapper, func(), error) {
			return recipe(live, d.Raw)
		},
	})
	if err := m.wait(ctx, "intent", ps); err != nil {
		return nil, err
	}
	return out, nil
}

// mountRecovery mounts research-run recovery — a consumer with a real Off
// (the synthesis service's Shutdown) — and waits for the service.
func (m *mounts) mountRecovery(ctx context.Context, deps recoveryDeps, recipe func(recoverypiece.Live, recoveryDeps) (*synthesis.Service, error), log func(error)) (*compose.Slot[*synthesis.Service], error) {
	out := compose.NewSlot[*synthesis.Service](m.plate, "recovery")
	ps := m.plate.Mount(&recoverypiece.Piece[recoveryDeps]{
		Slots: recoverypiece.Slots{Engine: m.engine, Memory: m.memory, Registry: m.registry},
		Deps:  recoverypiece.Deps[recoveryDeps]{Raw: deps},
		Slot:  out,
		Log:   log,
		Configure: func(live recoverypiece.Live, d recoverypiece.Deps[recoveryDeps]) (*synthesis.Service, error) {
			return recipe(live, d.Raw)
		},
	})
	if err := m.wait(ctx, "recovery", ps); err != nil {
		return nil, err
	}
	return out, nil
}

// wait blocks until a mounted piece is live, wrapping its recipe's error.
func (m *mounts) wait(ctx context.Context, name string, ps *compose.PieceState) error {
	switch err := ps.Wait(ctx); {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	default:
		return fmt.Errorf("mount %s: %w", name, err)
	}
}

// getRecovery returns the live synthesis service through its slot.
func (m *mounts) getRecovery(out *compose.Slot[*synthesis.Service]) *synthesis.Service {
	svc, _, ok := out.Get()
	if !ok {
		panic("mounts: recovery slot is unbound")
	}
	return svc
}

// getIntent returns the live goal engine through its slot.
func (m *mounts) getIntent(out *compose.Slot[*intent.Wrapper]) *intent.Wrapper {
	w, _, ok := out.Get()
	if !ok {
		panic("mounts: goal_engine slot is unbound")
	}
	return w
}

// mountEmbeddings mounts the embeddings producer (Needs memory) and waits
// for it to evaluate the machine. "Live" means the status is published —
// on OR off with a reason; an unprovisioned machine is not a failure.
func (m *mounts) mountEmbeddings(ctx context.Context, model, home string, logf func(string, ...any)) (*compose.Slot[alaya.EmbeddingStatus], error) {
	out := compose.NewSlot[alaya.EmbeddingStatus](m.plate, "embeddings")
	ps := m.plate.Mount(&embeddingpiece.Piece{Slots: embeddingpiece.Slots{Memory: m.memory}, Slot: out, Home: home, Model: model, Log: logf})
	if err := m.wait(ctx, "embeddings", ps); err != nil {
		return nil, err
	}
	return out, nil
}

// getEmbeddings returns the published producer status.
func (m *mounts) getEmbeddings(out *compose.Slot[alaya.EmbeddingStatus]) alaya.EmbeddingStatus {
	st, _, ok := out.Get()
	if !ok {
		panic("mounts: embeddings slot is unbound")
	}
	return st
}

// mountMCP mounts the MCP retrieval plane (Needs registry), waits for its
// servers to be connected, and binds the live executor to the engine's tool
// plane. The plane's Off terminates its child processes. Returns the
// executor for the chat plane, the other consumer.
func (m *mounts) mountMCP(ctx context.Context, eng *einoengine.Adapter, logf func(string, ...any)) *mcpclient.Executor {
	out := compose.NewSlot[*mcpclient.Executor](m.plate, "mcp")
	ps := m.plate.Mount(&mcpbridgepiece.Piece{Slots: mcpbridgepiece.Slots{Registry: m.registry}, Slot: out, Log: logf})
	// Refresh is best-effort per server (an unreachable server is logged,
	// not fatal), so the piece is live once it has evaluated the manifests.
	if err := m.wait(ctx, "mcp", ps); err != nil {
		panic(err) // mountAll-style: the daemon cannot serve a tool plane it could not evaluate
	}
	x, _, _ := out.Get()
	eng.SetMCPTools(x.Tools)
	eng.SetMCPAdmission(x.WithCapabilities)
	return x
}
