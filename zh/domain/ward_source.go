package domain

import (
	"regexp"
)

// Copied by reference from the donor's domain/ward_source.go — the memory
// contract: what shards/memory and zh/eventbus name, and what those names
// reference. Nothing here is copied ahead of a caller.

type WardSourceIdentity struct {
	Ward, Token, Policy string
	Epoch               uint64
}

// WardRecommendation is the ward part of the contract. The name must
// be a reusable domain category (never task-specific), and
// use_existing must name a ward from the vault index EXACTLY.
type WardRecommendation struct {
	Action    WardAction `json:"action"`
	WardName  string     `json:"ward_name"`
	Archetype string     `json:"archetype,omitempty"`
	Reason    string     `json:"reason"`
}

const (
	// WardUseExisting enters a ward from the vault index by its exact name.
	WardUseExisting WardAction = "use_existing"
	// WardCreateNew instantiates a ward from an archetype.
	WardCreateNew WardAction = "create_new"
)

// ValidWardName reports whether a ward name has the reusable-domain
// shape.
func ValidWardName(name string) bool { return wardNamePattern.MatchString(name) }

// wardNamePattern enforces the reusable-domain shape (the semantic
// rule — never a task/ticker name — rides in the prompt; the pattern
// enforces the syntax).
var wardNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}$`)
