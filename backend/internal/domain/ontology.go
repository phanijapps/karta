package domain

import (
	"time"
)

// The ontology registry (knowledge-ontology D-O1): types are DATA in the
// alaya database — an entity's or a relationship's type is the key of an
// accepted OntologyType; a TypeProposal is one session's vote for a type
// that does not exist yet. Nothing here knows storage.

// OntologyKind separates the two vocabularies.
type OntologyKind string

// The two kinds.
const (
	KindEntity   OntologyKind = "entity"
	KindRelation OntologyKind = "relation"
)

// Valid reports a known kind.
func (k OntologyKind) Valid() bool { return k == KindEntity || k == KindRelation }

// OntologyStatus is a type's lifecycle: proposed (votes only), accepted
// (usable), retired (no new assignments; historical reads keep it).
type OntologyStatus string

// The three statuses.
const (
	TypeProposed OntologyStatus = "proposed"
	TypeAccepted OntologyStatus = "accepted"
	TypeRetired  OntologyStatus = "retired"
)

// Valid reports a known status.
func (s OntologyStatus) Valid() bool {
	return s == TypeProposed || s == TypeAccepted || s == TypeRetired
}

// OntologyOrigin says where a type came from.
type OntologyOrigin string

// The four origins.
const (
	OriginSeed     OntologyOrigin = "seed"     // the seven + ten roots
	OriginLegacy   OntologyOrigin = "legacy"   // a name stored before the registry existed
	OriginProposal OntologyOrigin = "proposal" // grown by distillation, promoted by votes
	OriginUser     OntologyOrigin = "user"     // accepted by the operator before promotion
)

// The caps and thresholds — hypotheses in one place (design "Open
// Questions"); revisit once the registry has grown.
const (
	MaxProposalsPerSession = 3   // proposed_types per extraction
	MaxAcceptedTypes       = 128 // across both kinds
	MaxPendingTypes        = 64  // proposals awaiting promotion, across both kinds
	MaxTypeDepth           = 3   // edges below a root
	PromotionVotes         = 3   // distinct sessions before auto-acceptance
	TypeNameMax            = 48
	TypeDefinitionMax      = 240
)

// OntologyType is one registry entry.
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
type TypeProposal struct {
	TypeKey    string           `json:"type_key"` // the type's kind-qualified id ("entity:editor")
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
const (
	DecisionAccept OntologyDecision = "accept"
	DecisionRetire OntologyDecision = "retire"
	DecisionRename OntologyDecision = "rename"
)

// Valid reports a known decision.
func (d OntologyDecision) Valid() bool {
	return d == DecisionAccept || d == DecisionRetire || d == DecisionRename
}

// OntologyListRequest is the knowledge_schema tool's input.
type OntologyListRequest struct {
	Kind   OntologyKind   `json:"kind,omitempty"`
	Status OntologyStatus `json:"status,omitempty"`
	Limit  int            `json:"limit,omitempty"`
	Cursor string         `json:"cursor,omitempty"`
}

// OntologyTypePage is a listing page.
type OntologyTypePage struct {
	Items      []OntologyType `json:"items"`
	NextCursor string         `json:"next_cursor"`
}
