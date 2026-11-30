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
	if r, ok := report[normalizeTypeName(verb)+"|"+string(domain.KindRelation)]; ok && r.Usable.ID != "" && r.Usable.Kind == domain.KindRelation && r.Usable.Status == domain.TypeAccepted {
		out.effective, out.requested = r.Usable, normalizeTypeName(verb)
		return out, true, nil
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
	index := map[string]string{}   // spelling → id
	declSpell := map[string]bool{} // the batch's own spellings (normalized)
	var spellings []string         // the declared spellings to probe in the store
	for _, e := range declared {
		if omitted[e.Name] {
			continue
		}
		declSpell[textutil.NormalizeText(e.Name)] = true
		spellings = append(spellings, e.Name)
		for _, a := range e.Aliases {
			if textutil.NormalizeText(a) != "" {
				declSpell[textutil.NormalizeText(a)] = true
				spellings = append(spellings, a)
			}
		}
	}
	// the batch's own upserts: the id each declared name resolves to (a new
	// entity's future id, or an existing row's id) is authoritative for
	// its own name
	for _, u := range upserts {
		norm := textutil.NormalizeText(u.Name)
		if id, ok := pending[norm]; ok {
			index[u.Name] = id
		}
	}
	claimants, err := drv.EntityClaimants(ctx, spellings)
	if err != nil {
		return nil, err
	}
	for spelling, ids := range claimants {
		if len(ids) == 0 {
			continue
		}
		norm := textutil.NormalizeText(spelling)
		if id, ok := index[spelling]; ok && len(ids) == 1 && ids[0] == id {
			continue // the declaration's own stored row (an existing declared entity)
		}
		if len(ids) > 1 {
			return nil, domain.NewAlayaError(domain.ErrInvalidInput, "relationship endpoint %q is ambiguous: %d stored entities claim it", spelling, len(ids))
		}
		if !declSpell[norm] {
			continue // not declared by this batch: never an endpoint
		}
		index[spelling] = ids[0]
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
