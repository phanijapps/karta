// Package tools is the tools shard: the built-in tools, skills and MCP
// tools composed into one provider and published on the "tools" slot.
//
// It is the first real shard and the proof the plate works: it imports
// zbot/zh and itself, nothing else. A consumer (the engine, later)
// obtains the tools through the slot without importing this package.
//
// The Piece's lifecycle is the plate's (zh/compose). On composes the
// sub-providers that are configured and publishes the result; undo
// withdraws the binding. Nothing here owns an OS resource — the MCP
// executor (mcp/) owns child processes and its own undo closes them.
package tools

import (
	"context"

	"zbot/zh/compose"
	"zbot/zh/domain"

	"zbot/shard/tools/core"
)

// SlotName is the slot the shard publishes its composed provider on.
const SlotName = "tools"

// Slot is the typed socket a consumer declares in Needs.
type Slot = compose.Slot[domain.Provider]

// Piece is the tools shard on the plate.
type Piece struct {
	// Slot publishes the composed provider on activation.
	Slot *Slot
	// SubProviders are composed, in order, after the builtins. Nil entries
	// are skipped; a sub-provider that is not configured contributes
	// nothing (the shard still activates — see the spec). The MCP piece
	// hands its *mcp.Executor here through Out once connected; the
	// executor implements domain.Provider (Tools()).
	SubProviders []domain.Provider
}

// Name identifies the piece on the plate.
func (p *Piece) Name() string { return SlotName }

// Needs is empty: the builtins are a root provider. (The MCP sub-provider
// needs a registry, but that is ITS need, satisfied by the root before it
// constructs the executor — see mcp/.)
func (p *Piece) Needs() []compose.Binding { return nil }

// On composes the builtins with the configured sub-providers and
// publishes the provider on the slot.
func (p *Piece) On(ctx context.Context, view compose.View, scope *compose.Scope) (func(), error) {
	if p.Slot == nil {
		return nil, errNoSlot
	}
	providers := []domain.Provider{core.BuiltinProvider{}}
	for _, sp := range p.SubProviders {
		if sp != nil {
			providers = append(providers, sp)
		}
	}
	var provider domain.Provider = core.BuiltinProvider{}
	if len(providers) > 1 {
		provider = domain.Multi(providers...)
	}
	if _, err := p.Slot.Provide(scope, provider); err != nil {
		return nil, err
	}
	return nil, nil // the binding is a scope effect; undo withdraws it
}
