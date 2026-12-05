// Package mcp is the MCP sub-provider of the tools shard: configured
// stdio MCP servers kept connected so their tools run live.
//
// It owns real OS resources. Each managed server is a child process the
// MCP SDK spawned; the executor's Close terminates every session — and
// with it every child — and is the undo the piece returns. Until this
// was a piece, those processes lived until the daemon exited.
//
// The executor's BaseCtx is the piece's own lifetime context, which the
// plate cancels at unload, replacing the daemon's WithoutCancel.
//
// It Needs a "registry" slot for the manifests. With no registry
// mounted the piece never activates — the tools shard's composed
// provider simply omits MCP (the shard's spec: an unconfigured
// sub-provider contributes nothing). A registry piece arrives with the
// harness (a later proposal); until then this piece is dormant by
// design, and the tests mount a stub registry slot to prove the path.
package mcp

import (
	"context"

	"zbot/zh/compose"
	"zbot/zh/domain"
)

// SlotName is the slot a registry piece publishes its manifests on.
const RegistrySlotName = "registry"

// RegistrySlot carries the live manifests the executor reads.
type RegistrySlot = compose.Slot[map[string]domain.MCPSpec]

// Piece is the MCP sub-provider on the plate.
type Piece struct {
	// Registry is the slot holding the live manifests (the registry piece
	// publishes it; read through the committed view at activation).
	Registry *RegistrySlot
	// Out receives the executor once connected, so the tools shard can
	// compose it. Called exactly once per activation, before publish.
	Out func(*Executor)
	// Log receives the executor's log lines.
	Log func(format string, args ...any)
}

// Name identifies the piece on the plate.
func (p *Piece) Name() string { return "mcp" }

// Needs lists the registry slot. A piece mounted without one is a
// misconfiguration, reported by On — never a piece that activates
// against nothing.
func (p *Piece) Needs() []compose.Binding {
	if p.Registry == nil {
		return nil
	}
	return []compose.Binding{p.Registry}
}

// On builds and refreshes the executor against the live manifests and
// hands it to Out. The piece's lifetime context backs the executor's
// reconciliation; Close is the undo.
func (p *Piece) On(ctx context.Context, view compose.View, scope *compose.Scope) (func(), error) {
	if p.Out == nil || p.Log == nil || p.Registry == nil {
		return nil, errNotConfigured
	}
	specs, _, _ := compose.Value(view, p.Registry)
	exec := &Executor{
		Specs: func() []ServerSpec {
			var out []ServerSpec
			for name, spec := range specs {
				if spec.Disabled || spec.Command == "" {
					continue // http transports + disabled servers stay off v1
				}
				out = append(out, ServerSpec{Name: name, Spec: spec})
			}
			return out
		},
		Log: p.Log,
	}
	exec.BaseCtx = ctx
	exec.Refresh(ctx)
	p.Out(exec)
	return exec.Close, nil
}
