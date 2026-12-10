package boot

import (
	"context"

	"zbot/shard/engine/config"
	"zbot/shard/engine/modelrouting"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
	toolspiece "zbot/shard/tools"
	"zbot/shard/tools/mcp"
	"zbot/zh/domain"
	"zbot/zh/eventbus"
)

// ONE ENGINE (30): einohand is the engine, mounted on the seam —
// `domain.AgentEngine` on the plate's engine slot — by engine_einohand.go.
// The shared recipe knows only the seam and the kit below.

// engineMountInputs is what the recipe hands the engine's wiring.
type engineMountInputs struct {
	cfg          config.Config
	reg          *registry.Registry
	provStore    *providers.Store
	db           *store.Store
	bus          *eventbus.Bus
	caps         *domain.CapabilityRegistry
	wardProvider domain.WardProvider // nil: no wards in this daemon
	paths        config.Paths
}

// engineKit is what the engine's wiring hands back: the engine (already
// published on the slot) and what the shared recipe needs from it.
type engineKit struct {
	// catalog and budget: the model facts every consumer needs (chat, the
	// intent wrapper, the resource index).
	catalog *providers.Catalog
	budget  func(provider, model string) (int, error)

	// Session hosts (20): bindWards persists a session's ward binding when
	// the engine enters a ward (the hosts bind on every enter, so the
	// shared binder adds nothing); ensureWard re-enters it before a run;
	// activeWardName names a session's hosted ward.
	bindWards      func(db *store.Store)
	ensureWard     func(ctx context.Context, sessionID, ward string) error
	activeWardName func(sessionID string) string

	// chatTools (24): the chat exchange's tools — the engine's one command
	// tool over the guarded set the chat plane computes.
	chatTools func(typed []domain.Tool, sessionID string) []domain.Tool

	// defaultSteps is the step budget a run gets (28): the engine's
	// default, told to the model.
	defaultSteps int

	// runDir is the run-directory policy per session (20): the chat plane's
	// sticky host gets it so a chat's shell works without a ward.
	runDir func(sessionID string) string
}

// restoreCatalog builds the model catalog from the store and the provider
// snapshot — the engine-free half of routing.
func restoreCatalog(db *store.Store, provStore *providers.Store) *providers.Catalog {
	catalog := modelrouting.RestoreCatalog(db)
	wireCatalogFacts(catalog, provStore)
	return catalog
}

// mountTools mounts the tool plane (builtins + the live MCP executor): the
// capability plane reads it per run.
func (m *mounts) mountTools(ctx context.Context, logf func(string, ...any)) *mcp.Executor {
	reg, _, _ := m.registry.Get() // live: mounted and waited in mountAll
	ps := m.plate.Mount(&toolspiece.Piece{
		Slot: m.tools, Registry: m.mcpSpecs, ExecutorSlot: m.mcp, Log: logf, Capabilities: m.caps,
		Specs: func() map[string]domain.MCPSpec { return reg.Snapshot().MCPs },
	})
	if err := m.wait(ctx, toolspiece.SlotName, ps); err != nil {
		panic(err) // mountAll-style: the daemon cannot serve a tool plane it could not evaluate
	}
	x, _, _ := m.mcp.Get()
	return x
}
