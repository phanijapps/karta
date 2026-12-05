// The ontology vocabulary the distillation seam names: types, proposals,
// status. Copied by reference from the donor's domain/ontology.go — the
// closure of what distillation.go references, nothing ahead of it.

package domain

import (
	"time"
)

type OntologyType struct {
	ID         string         `json:"id"` // "kind:key" — the storage identity and the route id
	Kind       OntologyKind   `json:"kind"`
	Key        string         `json:"key"`        // immutable snake_case
	Name       string         `json:"name"`       // canonical, editable (rename keeps the key)
	Definition string         `json:"definition"` // one sentence; empty for legacy entries
	Aliases    []string       `json:"aliases,omitempty"`
	ParentKey  string         `json:"parent_key,omitempty"` // "" for a root
	Status     OntologyStatus `json:"status"`
	Origin     OntologyOrigin `json:"origin"`
	Support    int            `json:"support"` // distinct sessions proposing it (derived)
	Usage      int            `json:"usage"`   // entities or relationships typed with it (derived)
	DecidedBy  string         `json:"decided_by,omitempty"`
	DecidedAt  *time.Time     `json:"decided_at,omitempty"`
	Revision   int64          `json:"revision"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// TypeProposal is one session's vote: the evidence behind a type.

type OntologyOrigin string

// The four origins.

type OntologyStatus string

// The three statuses.

type TypeProposal struct {
	TypeID     string           `json:"type_id"` // the type's kind-qualified id ("entity:editor")
	SessionID  string           `json:"session_id"`
	Definition string           `json:"definition"`
	ParentKey  string           `json:"parent_key,omitempty"`
	Valid      bool             `json:"valid"`            // passed validation when recorded
	Reason     string           `json:"reason,omitempty"` // why it was refused
	Provenance MemoryProvenance `json:"provenance"`
	CreatedAt  time.Time        `json:"created_at"`
}

// OntologyDecision is an operator's action on a type.

type OntologyDecision string

// The three decisions (rename is slice 3's to expose).

// OntologyListRequest is the knowledge_schema tool's input.

const (
	DecisionAccept OntologyDecision = "accept"
	DecisionRetire OntologyDecision = "retire"
	DecisionRename OntologyDecision = "rename"
)

// Valid reports a known decision.

type OntologyListRequest struct {
	Kind   OntologyKind   `json:"kind,omitempty"`
	Status OntologyStatus `json:"status,omitempty"`
	Limit  int            `json:"limit,omitempty"`
	Cursor string         `json:"cursor,omitempty"`
}

// OntologyTypePage is a listing page.

type OntologyKind string

// The two kinds.

type OntologyTypePage struct {
	Items      []OntologyType `json:"items"`
	NextCursor string         `json:"next_cursor"`
}
