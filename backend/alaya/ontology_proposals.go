package alaya

import (
	"context"
	"fmt"
	"strings"

	"zbot/backend/internal/domain"
)

// The proposal rules (knowledge-ontology D-O5–D-O7, D-O12): validate,
// vote, promote — deterministically, with READS ONLY. The service
// accumulates the writes into the batch (votes, new pending rows,
// promotions) and the driver commits them inside the distiller's
// transaction. Nothing here talks to a model; the model's output is an
// input.

// proposedType is one entry of the extraction's proposed_types array.
type proposedType struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Definition string `json:"definition"`
	Parent     string `json:"parent"`
}

// proposalOutcome is what became of one proposal for this batch.
type proposalOutcome struct {
	Refusal string              // "" when the proposal is a valid vote
	Notes   []string            // quota notes (accepted_limit / pending_limit)
	Usable  domain.OntologyType // what the dependents carry: the type when accepted, else its accepted parent
}

// proposalReport is the batch's account of its proposals, by
// "name|kind" — for the outcome and the dead-letter error.
type proposalReport map[string]proposalOutcome

// registryOverlay is what this batch would add to the registry, so a
// later proposal in the same batch sees an earlier one (a brand-new type
// has support 1 — this session's vote — and a promotion decided here is
// usable at once).
type registryOverlay struct {
	created  map[string]domain.OntologyType // id → the pending row this batch creates
	accepted map[string]bool                // id → promoted by this batch
	votes    map[string]int                 // id → valid votes this batch adds
}

// applyProposalsLocked validates every proposal and accumulates the
// batch's registry writes; the caller holds s.mu. No write happens here.
func (s *System) applyProposalsLocked(ctx context.Context, drv driver, session string, host domain.AlayaHostContext, proposals []proposedType, report proposalReport) (domain.DistillationBatch, registryOverlay, error) {
	batch := domain.DistillationBatch{}
	ov := registryOverlay{created: map[string]domain.OntologyType{}, accepted: map[string]bool{}, votes: map[string]int{}}
	seen := map[string]bool{}
	for _, p := range proposals {
		key := normalizeTypeName(p.Name) + "|" + strings.ToLower(strings.TrimSpace(p.Kind))
		if seen[key] {
			continue // the same proposal twice in one extraction is one vote
		}
		seen[key] = true
		out, vote, newType, promote := s.evaluateProposal(ctx, drv, session, host, p, &ov)
		report[key] = out
		batch.Votes = append(batch.Votes, vote)
		if newType != nil {
			batch.NewTypes = append(batch.NewTypes, *newType)
			ov.created[newType.ID] = *newType
		}
		if promote {
			batch.Accepts = append(batch.Accepts, vote.TypeKey)
			ov.accepted[vote.TypeKey] = true
		}
		if out.Refusal == "" {
			ov.votes[vote.TypeKey]++
		}
	}
	return batch, ov, nil
}

// evaluateProposal is one proposal's verdict and its writes.
func (s *System) evaluateProposal(ctx context.Context, drv driver, session string, host domain.AlayaHostContext, p proposedType, ov *registryOverlay) (out proposalOutcome, vote domain.TypeProposal, newType *domain.OntologyType, promote bool) {
	kind := domain.OntologyKind(strings.ToLower(strings.TrimSpace(p.Kind)))
	name := normalizeTypeName(p.Name)
	def := normalizeDefinition(p.Definition)
	vote = domain.TypeProposal{TypeKey: string(kind) + ":" + name, SessionID: session, Definition: def,
		ParentKey: normalizeTypeName(p.Parent), Provenance: host.Provenance()}
	refuse := func(reason string) proposalOutcome {
		vote.Valid, vote.Reason = false, reason
		return proposalOutcome{Refusal: reason, Usable: s.fallbackForLocked(ctx, drv, kind, p.Parent)}
	}
	if !kind.Valid() {
		return refuse("kind must be entity or relation"), vote, nil, false
	}
	if !domain.EntityType(name).Valid() {
		return refuse(fmt.Sprintf("name %q must be lowercase snake_case (a-z, 0-9, _), at most %d characters", p.Name, domain.TypeNameMax)), vote, nil, false
	}
	if def == "" || len(def) > domain.TypeDefinitionMax {
		return refuse(fmt.Sprintf("definition must be 1–%d characters", domain.TypeDefinitionMax)), vote, nil, false
	}
	parent, found, err := drv.ResolveOntologyType(ctx, kind, p.Parent)
	if err != nil {
		return refuse("parent lookup failed: " + err.Error()), vote, nil, false
	}
	if !found {
		return refuse(fmt.Sprintf("parent %q is not an accepted %s type", p.Parent, kind)), vote, nil, false
	}
	vote.ParentKey = parent.Key
	chain, err := drv.OntologyAncestors(ctx, parent.ID)
	if err != nil {
		return refuse("parent hierarchy is inconsistent: " + err.Error()), vote, nil, false
	}
	if len(chain) > domain.MaxTypeDepth {
		return refuse(fmt.Sprintf("the hierarchy is at most %d edges below a root; %q would be deeper", domain.MaxTypeDepth, name)), vote, nil, false
	}
	if existing, found, err := drv.ResolveOntologyType(ctx, kind, name); err != nil {
		return refuse("lookup failed: " + err.Error()), vote, nil, false
	} else if found {
		// not a proposal: the type exists and is accepted — the dependents use it
		vote.Valid, vote.Reason = false, "already accepted"
		return proposalOutcome{Refusal: "already accepted", Usable: existing}, vote, nil, false
	}
	id := string(kind) + ":" + name
	existing, props, exists, err := drv.GetOntologyType(ctx, id)
	if err != nil {
		return refuse("lookup failed: " + err.Error()), vote, nil, false
	}
	if !exists {
		if t, ok := ov.created[id]; ok { // proposed earlier in this same batch
			existing, exists = t, true
			props = nil
		}
	}
	if exists && existing.Status == domain.TypeRetired {
		return refuse(fmt.Sprintf("%q is retired — the user can accept it again", name)), vote, nil, false
	}
	if !exists {
		if n, err := drv.CountOntologyTypes(ctx, domain.TypeProposed); err != nil {
			return refuse("pending count failed: " + err.Error()), vote, nil, false
		} else if n+len(ov.created) >= domain.MaxPendingTypes {
			vote.Valid, vote.Reason = false, ReasonPendingLimit
			return proposalOutcome{Refusal: ReasonPendingLimit, Notes: []string{ReasonPendingLimit}, Usable: parent}, vote, nil, false
		}
		t := domain.OntologyType{ID: id, Kind: kind, Key: name, Definition: def, ParentKey: parent.Key, Status: domain.TypeProposed}
		existing, newType = t, &t
	}
	// A matching vote: same parent and definition as the pending type.
	if existing.ParentKey != parent.Key || normalizeDefinition(existing.Definition) != def {
		vote.Valid, vote.Reason = false, fmt.Sprintf("conflicts with pending %s (parent %q, a different definition)", id, existing.ParentKey)
		return proposalOutcome{Refusal: vote.Reason, Usable: parent}, vote, nil, false
	}
	vote.Valid = true
	if ov.accepted[id] {
		return proposalOutcome{Usable: existing}, vote, nil, false
	}
	// support after this vote: the store's distinct valid sessions (minus
	// this session's own earlier valid vote, if any) plus this one
	support := existing.Support
	for _, p := range props {
		if p.SessionID == session && p.Valid {
			support--
		}
	}
	support += 1 + ov.votes[id]
	if existing.Status == domain.TypeProposed && support >= domain.PromotionVotes {
		if n, err := drv.CountOntologyTypes(ctx, domain.TypeAccepted); err == nil && n+len(ov.accepted) >= domain.MaxAcceptedTypes {
			return proposalOutcome{Notes: []string{ReasonAcceptedLimit}, Usable: parent}, vote, nil, false
		}
		existing.Status = domain.TypeAccepted
		return proposalOutcome{Usable: existing}, vote, newType, true
	}
	return proposalOutcome{Usable: parent}, vote, newType, false
}

// fallbackForLocked is what a refused proposal's dependents carry: the
// named parent when accepted, else its nearest accepted ancestor, else
// the kind's `other` root (entities) — recorded, never silent.
func (s *System) fallbackForLocked(ctx context.Context, drv driver, kind domain.OntologyKind, namedParent string) domain.OntologyType {
	if t, found, err := drv.ResolveOntologyType(ctx, kind, namedParent); err == nil && found {
		return t
	}
	if t, _, found, err := drv.GetOntologyType(ctx, string(kind)+":"+normalizeTypeName(namedParent)); err == nil && found {
		if chain, err := drv.OntologyAncestors(ctx, t.ID); err == nil {
			for _, anc := range chain {
				if a, _, ok, err := drv.GetOntologyType(ctx, anc); err == nil && ok && a.Status == domain.TypeAccepted {
					return a
				}
			}
		}
	}
	if kind == domain.KindEntity {
		if t, found, err := drv.ResolveOntologyType(ctx, kind, "other"); err == nil && found {
			return t
		}
	}
	return domain.OntologyType{}
}

func normalizeTypeName(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func normalizeDefinition(s string) string { return strings.Join(strings.Fields(s), " ") }
