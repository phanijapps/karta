// The ward seam: what the ENGINE calls on wards, and nothing more.
//
// Wards are a product concern — the vault, its layout, its linter, its
// UI belong to the product (agent-jk). But the engine RUNS wards: it
// holds a sticky host per session, builds the ward tool plane from it,
// and reads local-only / orchestrator-model policy off the vault. This
// file is exactly that surface — every name here is one the engine
// calls — so a product without wards leaves the slot unbound and the
// engine's ward tool plane never mounts. That is the "any combination"
// guarantee made concrete.
//
// The implementation lives with the tool code (shards/tools), over a
// vault the product supplies. The engine never names the vault's type.

package domain

import "context"

// WardView is the engine's read of the active ward.
type WardView struct {
	Name           string
	Dir            string // the ward's directory under the vault
	CanonicalTitle string
	Archetype      string
	Digest         string
	Constitution   string // AGENTS.md text; the host renders it into the prompt
	// OrchestratorModel is the ward's "provider/model" override (the
	// ward's own model runs hosted orchestration); "" = inherit.
	OrchestratorModel string
}

// WardTransition is one ward enter/switch/create, for the timeline.
type WardTransition struct {
	Ward      string
	Previous  string
	Created   bool
	Archetype string
	Digest    string
}

// WardPacket is what a ward tool hands the model about a ward it just
// entered or created: the summary the prompt shows.
type WardPacket struct {
	Ward      string
	Title     string
	Archetype string
	Digest    string
	Created   bool
}

// WardHost is the engine's per-session handle on wards: sticky, the
// active ward surviving across runs until Leave.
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
	// Tools is the ward tool plane for this host, by kind. The engine
	// assembles exactly the set a run is allowed.
	Tools() WardTools
	// Root is the vault root, for policy paths.
	Root() string
	// ActiveSection renders the "## Active Ward" prompt section for the
	// hosted ward — the product's presentation of its own layout — or ""
	// when unhosted. The engine places it; the product writes it.
	ActiveSection() string
	// Exists reports whether a ward-relative path exists — the handoff
	// check that a declared deliverable is a real file.
	Exists(rel string) (bool, error)
	// LocalOnly reports whether a ward directory under the vault is
	// local-only — the policy read the engine's local-only rule needs,
	// reachable from the host so the engine never holds the vault.
	LocalOnly(dir string) (bool, error)
	// SourceIdentity captures the hosted ward's identity before a read is
	// dispatched, so the result can be re-authorized against the ward it
	// came from. Unhosted = the unhosted identity.
	SourceIdentity() (WardSourceIdentity, error)
	// WithSourceIdentity binds a read under an expected identity: it
	// holds the identity stable until bind returns (sameEpoch: the ward
	// must not have been re-entered in a new epoch).
	WithSourceIdentity(expected WardSourceIdentity, sameEpoch bool, bind func() error) error
	// WithWardIdentity binds under an expected identity without the
	// same-epoch requirement — the review path's guard.
	WithWardIdentity(expected WardSourceIdentity, bind func() error) error
	// WithSourceCommitSameEpoch is the commit form under the same-epoch
	// requirement.
	WithSourceCommitSameEpoch(expected WardSourceIdentity, prepare, commit func() error) error
	// WithSourceCommit is the atomic-result form: prepare runs under the
	// held identity, commit persists, both under the same guard.
	WithSourceCommit(expected WardSourceIdentity, prepare, commit func() error) error
}

// WardTools is the ward tool plane, by kind — each a Tool the model
// may be offered, built over the host. Constructors return nil when
// the product's ward model does not offer that kind.
type WardTools struct {
	Use    Tool
	Create Tool
	List   Tool
	Read   []Tool
	Write  Tool
	Shell  Tool
}

// WardVault is the product's read-only policy surface over its vault:
// what the engine's local-only and orchestrator-model rules need.
type WardVault interface {
	// Root is the vault root directory.
	Root() string
	// LocalOnly reports whether a ward directory is local-only.
	LocalOnly(dir string) (bool, error)
	// OrchestratorModel returns the ward's pinned orchestrator model
	// ("" when the ward names none).
	OrchestratorModel(dir string) string
}

// WardProvider is what the engine Needs on the "wards" slot: a factory
// for per-session hosts over the product's vault. Unbound = no wards.
type WardProvider interface {
	// Vault is the product's policy surface.
	Vault() WardVault
	// NewHost opens a per-session sticky host.
	NewHost() WardHost
}
