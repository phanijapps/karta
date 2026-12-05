// Package mcpbridgepiece is the MCP retrieval plane as a compose piece:
// the configured stdio MCP servers kept connected so their tools run LIVE.
//
// This piece owns real OS resources. Each managed server is a child
// process the MCP SDK spawned; until this piece existed they lived until
// the daemon exited, because the plane was wired with a daemon-lifetime
// context and had no Off. The piece's undo is Executor.Close — terminate
// every session, and with it every child process — so an unmounted tool
// plane leaves no servers running. (Executor.Close was added for this;
// the executor already tracked every session and just never closed them
// together.)
//
// On  = build the executor over the registry's MCP manifests, refresh it
//
//	(connect + list tools), and publish it on the "mcp" slot. The root
//	binds it to the engine (SetMCPTools / SetMCPAdmission) and the
//	chat plane AFTER mount — consumers, not lifecycle.
//
// Off = Executor.Close. Idempotent.
//
// Needs the registry slot: the manifests are its truth. The piece has no
// Configure seam; the executor's construction is small and is the recipe.
//
// Imports compose + mcpclient + registry. Never another piece,
// never the composition root.
package mcpbridgepiece

import (
	"context"
	"fmt"

	"zbot/backend/shards/mcp-bridge/mcpclient"
	"zbot/backend/zh/compose"
	"zbot/backend/zh/registry"
)

// Slots is the typed socket this piece consumes.
type Slots struct {
	Registry *compose.Slot[*registry.Registry]
}

// Piece is the MCP retrieval plane on the plate.
type Piece struct {
	Slots Slots
	// Slot publishes the live executor on activation.
	Slot *compose.Slot[*mcpclient.Executor]
	// Log receives the executor's log lines.
	Log func(format string, args ...any)
}

// Name identifies the piece on the plate.
func (p *Piece) Name() string { return "mcp" }

// Needs lists the registry slot.
func (p *Piece) Needs() []compose.Binding { return []compose.Binding{p.Slots.Registry} }

// On builds and refreshes the executor against the live registry and
// publishes it.
func (p *Piece) On(ctx context.Context, view compose.View, s *compose.Scope) (func(), error) {
	if p.Slot == nil || p.Log == nil {
		return nil, fmt.Errorf("mcpbridgepiece: slot and log are required")
	}
	if !s.Alive() {
		return nil, compose.ErrScopeClosed
	}
	reg := read(view, p.Slots.Registry)
	if reg == nil {
		return nil, fmt.Errorf("mcpbridgepiece: registry is not in the committed view")
	}

	mcpExec := &mcpclient.Executor{
		Specs: func() []mcpclient.ServerSpec {
			var out []mcpclient.ServerSpec
			for name, spec := range reg.Snapshot().MCPs {
				if spec.Disabled || spec.Command == "" {
					continue // http transports + disabled servers stay off v1
				}
				out = append(out, mcpclient.ServerSpec{Name: name, Spec: spec})
			}
			return out
		},
		Log: p.Log,
	}
	// The executor reconciles its tool plane from Tools() with no caller
	// ctx; it needs a context that outlives any request — the piece's own
	// lifetime ctx, which ends at Off. (This is what replaced the daemon's
	// context.WithoutCancel: the plane now has a real lifetime.)
	mcpExec.BaseCtx = ctx
	mcpExec.Refresh(ctx)

	if _, err := p.Slot.Provide(s, mcpExec); err != nil {
		mcpExec.Close()
		return nil, fmt.Errorf("mcpbridgepiece: publish: %w", err)
	}
	// Off: terminate every server session and its child process.
	return mcpExec.Close, nil
}

// read returns the value a slot bound at this activation, or its zero.
func read[T any](view compose.View, s *compose.Slot[T]) T {
	v, _, ok := compose.Value(view, s)
	if !ok {
		var zero T
		return zero
	}
	return v
}
