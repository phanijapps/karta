package alaya

// The relationship gate, the declaration resolver and the evidence
// mapping of the distillation batch (distill-relations D-R2a, D-R3,
// D-R4). Pure preparation: reads only, no write.

import (
	"context"
	"fmt"
	"sort"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/textutil"
)

// relVerdict is the gate's answer for a verb: the accepted relation type
// the edge is written under, and the pending relation type it asked for.
type relVerdict struct {
	effective domain.OntologyType
	requested string
}

// relationVerdictLocked is the gate's verdict for a verb (D-R2a): an
// accepted relation type; a PENDING one usable only with its matching
// proposal in this extraction (written under its accepted parent, the
// requested key recorded); a RETIRED key or an undeclared one is not ok
// (the correction's list) — a retired key never falls back.
func (s *System) relationVerdictLocked(ctx context.Context, drv driver, verb string, report proposalReport) (relVerdict, bool, error) {
	var out relVerdict
	if !validRelType(verb) {
		return out, false, nil
	}
	if t, found, err := drv.ResolveOntologyType(ctx, domain.KindRelation, verb); err != nil {
		return out, false, err
	} else if found {
		out.effective = t
		return out, true, nil
	}
	if t, _, found, err := drv.GetOntologyType(ctx, string(domain.KindRelation)+":"+normalizeTypeName(verb)); err != nil {
		return out, false, err
	} else if found && t.Status == domain.TypeRetired {
		return out, false, nil // retired: the correction says the user can accept it again
	}
	if r, ok := report[normalizeTypeName(verb)+"|"+string(domain.KindRelation)]; ok && r.Usable.ID != "" && r.Usable.Kind == domain.KindRelation {
		if r.Usable.Status == domain.TypeAccepted { // the crossing batch: usable is the type it promotes
			out.effective = r.Usable
			if r.Usable.Key != normalizeTypeName(verb) { // written under the accepted parent of a pending type
				out.effective, out.requested = r.Usable, normalizeTypeName(verb)
			}
			return out, true, nil
		}
		// a pending type this batch did NOT promote: usable is its accepted
		// parent (the proposal outcome's parent) — the extraction's own
		// matching proposal is what makes it usable
		if r.Refusal == "" { // a valid vote on a pending type: usable is its accepted parent
			parent, ok := s.fallbackForLocked(ctx, drv, domain.KindRelation, normalizeTypeName(verb))
			if ok && parent.Status == domain.TypeAccepted && parent.Key != normalizeTypeName(verb) {
				out.effective, out.requested = parent, normalizeTypeName(verb)
				return out, true, nil
			}
		}
	}
	return out, false, nil
}

// declarationIndex is the two-pass declaration resolver (D-R3): pass 1
// resolves every declared, non-omitted entity — existing by name, alias
// or id (every DISTINCT stored claimant of the spelling, so an ambiguity
// among stored rows refuses the batch even when one claimant is declared),
// new ones through the batch's own upserts — into spelling → id; pass 2
// is the lookup the relationship loop does against this index only.
func (s *System) declarationIndex(ctx context.Context, drv driver, declared []DistillationEntity, omitted map[string]bool, upserts []domain.EntityUpsert, pending map[string]string) (map[string]string, error) {
	index := map[string]string{} // spelling → the declared entity's id
	// the batch's own upserts: the id each declared name resolves to (a new
	// entity's future id, or an existing row's id) is the declaration's own
	for _, u := range upserts {
		if id, ok := pending[textutil.NormalizeText(u.Name)]; ok {
			index[u.Name] = id
		}
	}
	// pass 1 — per DECLARATION: every spelling (the name and each alias) must
	// claim only the declaration's own stored row, by canonical name or by
	// alias; a spelling that is another row's name or alias, or that two rows
	// claim, is an ambiguity of the extraction — the batch is refused (G1b #3)
	var probes []string
	probeOf := map[string]string{} // spelling → the declaring entity's name
	for _, e := range declared {
		if omitted[e.Name] {
			continue
		}
		for _, sp := range append([]string{e.Name}, e.Aliases...) {
			if textutil.NormalizeText(sp) == "" {
				continue
			}
			if _, done := probeOf[sp]; !done {
				probeOf[sp] = e.Name
				probes = append(probes, sp)
			}
		}
	}
	claimants, err := drv.EntityClaimants(ctx, probes)
	if err != nil {
		return nil, err
	}
	for sp, owner := range probeOf {
		own, ok := index[owner]
		if !ok {
			continue // the declaration's own id is unknown (it was skipped upstream)
		}
		c := claimants[sp]
		owners := append(append([]string(nil), c.Canonical...), c.Aliases...)
		for _, id := range owners {
			if id != own {
				return nil, domain.NewAlayaError(domain.ErrInvalidInput, "relationship endpoint %q is ambiguous: it names a stored entity other than the declared %q", sp, owner)
			}
		}
		if len(c.Canonical) > 1 {
			return nil, domain.NewAlayaError(domain.ErrInvalidInput, "relationship endpoint %q is ambiguous: %d stored entities claim it", sp, len(c.Canonical))
		}
		index[sp] = own
	}
	return index, nil
}

// evidenceRecords maps a relationship's ORIGINAL slots to the record ids
// this batch created, merged or matched as identical duplicates (D-R4);
// slots that are capped, invalid, omitted or superseded are not support.
// The second return explains the drop for the report.
func (s *System) evidenceRecords(slots []int, results []domain.RememberResult) ([]string, string) {
	var ids []string
	seen := map[string]bool{}
	dropped := 0
	for _, slot := range slots {
		if slot < 0 || slot >= len(results) {
			dropped++
			continue
		}
		res := results[slot]
		switch res.Disposition {
		case domain.DispositionCreated, domain.DispositionMerged: // merged covers the identical replay (a nil op, the record known)
			if res.Record != nil && !seen[res.Record.ID] {
				seen[res.Record.ID] = true
				ids = append(ids, res.Record.ID)
			}
		default:
			dropped++
		}
	}
	sort.Strings(ids)
	note := ""
	if dropped > 0 {
		note = fmt.Sprintf(" (%d cited observation(s) unusable)", dropped)
	}
	return ids, note
}

// refuseAliasedDeclarations refuses the batch when a declared NAME is only
// another stored entity's alias: it would silently resolve to that entity —
// an ambiguity of the extraction (D-R3, G1b #3).
func (s *System) refuseAliasedDeclarations(ctx context.Context, drv driver, declared []DistillationEntity, omitted map[string]bool) error {
	names := make([]string, 0, len(declared))
	for _, e := range declared {
		if !omitted[e.Name] {
			names = append(names, e.Name)
		}
	}
	claims, err := drv.EntityClaimants(ctx, names)
	if err != nil {
		return err
	}
	for _, name := range names {
		if c := claims[name]; len(c.Canonical) == 0 && len(c.Aliases) > 0 {
			return domain.NewAlayaError(domain.ErrInvalidInput, "entity %q is ambiguous: its name is another entity's alias", name)
		}
	}
	return nil
}

func dropOmittedMentions(op *domain.ObservationOp, omittedIDs map[string]bool) int {
	if len(omittedIDs) == 0 {
		return 0
	}
	n := 0
	keep := func(ids []string) []string {
		out := ids[:0:0]
		for _, id := range ids {
			if omittedIDs[id] {
				n++
				continue
			}
			out = append(out, id)
		}
		return out
	}
	if op.Create != nil {
		op.Create.Entities = keep(op.Create.Entities)
	}
	op.AddEntities = keep(op.AddEntities)
	return n
}

func (s *System) namesOmitted(ctx context.Context, drv driver, omittedIDs map[string]bool, spelling string) bool {
	if len(omittedIDs) == 0 {
		return false
	}
	e, found, err := drv.ResolveEntity(ctx, spelling)
	return err == nil && found && omittedIDs[e.ID]
}
