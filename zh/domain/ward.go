// The ward seam: what the ENGINE calls on a ward host, and nothing more.
//
// Wards are a product concern — the vault, its layout, its linter, its
// UI belong to the product (agent-jk). But the engine RUNS wards: it
// holds a sticky host per session, builds the ward tool plane from it,
// and reads local-only / orchestrator-model policy off the vault. This
// interface is exactly that surface — named by the engine's calls, so
// a product without wards leaves the slot unbound and the engine's ward
// tool plane simply never mounts (the "any combination" guarantee).
//
// The implementation lives with the tool code (shards/tools), over a
// vault the product supplies. The engine never names the vault's type.

package domain

import (
	"context"
)

type WardView struct {
	Name           string
	CanonicalTitle string
	Archetype      string
	Digest         string
}

type WardTransition struct {
	Ward      string
	Previous  string
	Created   bool
	Archetype string
	Digest    string
}

type WardHost interface {
	// Active returns the current ward view, or nil when none is hosted.
	Active() *WardView
	// Reenter makes name the active ward (entering or switching).
	Reenter(ctx context.Context, name string) (*WardView, error)
	// Leave drops the active ward, if any.
	Leave()
	// RefreshDigest re-reads the active ward's digest; true when it changed.
	RefreshDigest() bool
	// SetOnTransition installs the hook the engine uses to emit the
	// ward_entered / ward_created timeline events.
	SetOnTransition(fn func(WardTransition))
	// Tools is the ward tool plane for this host: read, write, shell,
	// use, create, list — whatever the product's ward model offers.
	Tools() []Tool
	// Root is the vault root, for policy paths.
	Root() string
}

type WardVault interface {
	// Root is the vault root directory.
	Root() string
	// LocalOnly reports whether a ward directory is local-only.
	LocalOnly(dir string) (bool, error)
	// OrchestratorModel returns the ward's pinned orchestrator model
	// ("" when the ward names none).
	OrchestratorModel(dir string) string
}
