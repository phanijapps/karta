package domain

// The distiller's single transaction (knowledge-ontology D-O9): one
// DistillationBatch carries everything a session's extraction becomes,
// and the driver commits it whole or not at all. The service layer
// (alaya) prepares it — validating types against the registry, resolving
// entities, preparing observations, resolving endpoints — using reads;
// the driver only writes, in this order.

// DistillationBatch is one session's writes.
type DistillationBatch struct {
	Session string // the session id (the marker's key)
	// Votes is the proposal evidence of this session (valid or refused).
	Votes []TypeProposal
	// NewTypes are the pending registry rows a first valid vote creates.
	NewTypes []OntologyType
	// Accepts are the type ids this batch promotes (the crossing batch).
	Accepts []string
	// Entities are the upserts: Type = the root, OntologyType = the
	// precise accepted type ("" = the root).
	Entities []EntityUpsert
	// Observations are the prepared record writes (the Remember path's ops).
	Observations []ObservationOp
	// Relationships have resolved entity ids and accepted (or
	// parent-recorded) types.
	Relationships []Relationship
	// Contributions is one contribution per relationship, same index (the
	// edge's corroboration unit — distill-relations D-R5).
	Contributions []RelationshipContribution
}

// DistillationOutcome is what the commit produced.
type DistillationOutcome struct {
	Entities      []Entity
	Results       []RememberResult
	Relationships []Relationship
	Votes         int
	Accepted      []string // the type ids promoted by this batch
	// Proposals is the batch's account of its proposals and skipped items,
	// "name: refusal or note" (empty when all were valid votes and nothing
	// was skipped) — for logs, tests and the distiller's report.
	Proposals []string
	// Affected is the event payload: the committed ids.
	Affected []string
}

// UndeclaredTypes is the typed refusal before any write: the type names
// the extraction used that are neither accepted nor proposed in it.
type UndeclaredTypes struct {
	Names    []string `json:"names"` // entity type labels to correct
	Accepted []string `json:"accepted"`
	// Relations are the verb labels to correct (undeclared); Retired the
	// retired ones (the correction says the user can accept them again);
	// AcceptedRelations the accepted relation keys (distill-relations D-R2a).
	Relations         []string `json:"relations,omitempty"`
	Retired           []string `json:"retired,omitempty"`
	AcceptedRelations []string `json:"accepted_relations,omitempty"`
}

func (u *UndeclaredTypes) Error() string {
	msg := "undeclared types: " + joinNames(u.Names)
	if len(u.Relations) > 0 || len(u.Retired) > 0 {
		msg += " (relations: " + joinNames(u.Relations) + "; retired: " + joinNames(u.Retired) + ")"
	}
	return msg
}

func joinNames(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += ", "
		}
		out += x
	}
	return out
}
