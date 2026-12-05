// Package enginepiece is the agent engine (the Eino adapter) as a compose
// piece — the third brick on the plate, and the first one that is a hub
// rather than a leaf.
//
// The engine is configured through ~13 ordered setters, several of which
// depend on values derived mid-sequence (the model catalog, the input
// budget). That procedure is WIRING, and wiring belongs to the composition
// root — so this piece does not re-enact it. It takes a Configure callback
// and owns what the plate is actually for: the engine's LIFECYCLE. On runs
// Configure exactly once, before publication; Off withdraws the slot after
// every consumer has drained.
//
// On  = einoengine.New(deps) → Configure(eng) → publish *Adapter on the slot.
// Off = the scope withdraws the binding; consumers drain first. The adapter
//
//	holds no OS resource to release: its goroutines end with run
//	cancellation, which daemon shutdown already drives through the
//	context. So the piece has no own-undo — and says so rather than
//	inventing a close it does not need.
//
// Imports compose + engine/eino (+ the four types New takes) only. Never
// other pieces, never cmd/zbotd. The engine package is untouched.
package enginepiece

import (
	"context"
	"fmt"

	"zbot/backend/internal/compose"
	einoengine "zbot/backend/internal/engine/eino"
	"zbot/backend/internal/eventbus"
	"zbot/backend/internal/registry"
	"zbot/backend/internal/store"
	"zbot/backend/internal/tools"
)

// Engine is the piece.
type Engine struct {
	// Deps are the adapter's constructor dependencies, resolved by the
	// composition root.
	Deps Deps
	// Configure applies the ordered, FALLIBLE prefix of the engine's
	// configuration (the steps that validate, like SetLoop, and the ones
	// that derive values the root needs back — the catalog, the budget).
	// It runs inside On, after construction and before publication. The
	// root applies the remaining non-fallible setters (MCP plane, ward
	// binder, history admission, evidence review, admission policies)
	// AFTER publication, before the listener starts — so today the only
	// slot reader, the root itself, never sees a half-configured engine.
	// Configure is for setters and object construction ONLY: anything
	// reversible must register on the root, not here.
	//
	// Forward condition: the first piece that declares Needs("engine")
	// would mount against whatever state the engine has at that moment.
	// Before that lands, move those seven setters into this recipe.
	Configure func(eng *einoengine.Adapter) error
	// Slot publishes the live adapter on activation. Create it with
	// compose.NewSlot[*einoengine.Adapter](plate, "engine").
	Slot *compose.Slot[*einoengine.Adapter]
}

// Deps mirrors einoengine.New's parameters exactly.
type Deps struct {
	ProviderStore einoengine.ProviderStore
	Store         *store.Store
	Bus           *eventbus.Bus
	Tools         tools.Provider
	Snapshot      func() registry.Snapshot
}

// Name identifies the piece on the plate.
func (p *Engine) Name() string { return "engine" }

// Needs is empty: the dependencies arrive as values in Deps rather than
// through slots, because the root resolves them in a fixed order and the
// engine must be fully built before anything may read it.
func (p *Engine) Needs() []compose.Binding { return nil }

// On constructs, configures and publishes the engine.
func (p *Engine) On(ctx context.Context, _ compose.View, s *compose.Scope) (func(), error) {
	if p.Slot == nil {
		return nil, fmt.Errorf("enginepiece: no slot configured")
	}
	if !s.Alive() {
		return nil, compose.ErrScopeClosed
	}

	eng := einoengine.New(p.Deps.ProviderStore, p.Deps.Store, p.Deps.Bus, p.Deps.Tools, p.Deps.Snapshot)
	if p.Configure != nil {
		if err := p.Configure(eng); err != nil {
			return nil, fmt.Errorf("enginepiece: configure: %w", err)
		}
	}
	if _, err := p.Slot.Provide(s, eng); err != nil {
		return nil, fmt.Errorf("enginepiece: publish: %w", err)
	}
	return nil, nil
}
