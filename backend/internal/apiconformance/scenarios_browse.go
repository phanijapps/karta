package apiconformance

// The memory browse scenarios (memory-browse): the agent's reads over the
// fixture's seeded memory, asserted through the generated client only.
import (
	"context"
	"fmt"

	c "zbot/backend/internal/apiclient"
)

// memory.search (memory-browse): the agent's hybrid recall over the
// fixture's seeded memory — ranked hits with lanes and distiller
// provenance, filters, the typed 400 on a bad kind and a malformed limit,
// the 404 of an unknown history anchor. Generated client only.
func scenarioMemorySearch(ctx context.Context, d *Driver) error {
	kinds := "fact,preference"
	limit := 5
	r, err := d.Client.SearchMemoryRecordsWithResponse(ctx, &c.SearchMemoryRecordsParams{Q: "package manager", Kinds: &kinds, Limit: &limit})
	if err != nil || r.JSON200 == nil {
		return fmt.Errorf("search: %+v (%w)", r, err)
	}
	if len(r.JSON200.Items) == 0 || len(r.JSON200.Items) > 5 {
		return fmt.Errorf("hits = %d", len(r.JSON200.Items))
	}
	top := r.JSON200.Items[0]
	if top.Record.Kind != c.Fact || top.Record.Provenance.Source != c.MemoryProvenanceSourceDistiller || top.Record.Provenance.SessionId == nil || *top.Record.Provenance.SessionId != "seed-session-1" || len(top.Lanes) == 0 {
		return fmt.Errorf("the seeded fact ranks first with lanes and distiller provenance: %+v", top)
	}
	// a bad kind and a malformed limit are typed 400s; an unknown anchor is 404
	if r, err := d.Client.SearchMemoryRecordsWithResponse(ctx, &c.SearchMemoryRecordsParams{Q: "x", Kinds: ptr("nope")}); err != nil || r.JSON400 == nil || r.JSON400.Code != "invalid_input" {
		return fmt.Errorf("bad kind: %+v (%w)", r.JSON400, err)
	}
	bad := 0
	if r, err := d.Client.SearchMemoryRecordsWithResponse(ctx, &c.SearchMemoryRecordsParams{Q: "x", Limit: &bad}); err != nil || r.JSON400 == nil {
		return fmt.Errorf("limit 0: %+v (%w)", r, err)
	}
	if h, err := d.Client.GetMemoryRecordHistoryWithResponse(ctx, "mem_nope"); err != nil || h.JSON404 == nil {
		return fmt.Errorf("unknown anchor: %+v (%w)", h, err)
	}
	// the revision chain of a seeded record: itself, oldest first, not truncated
	if h, err := d.Client.GetMemoryRecordHistoryWithResponse(ctx, top.Record.Id); err != nil || h.JSON200 == nil || len(h.JSON200.Items) != 1 || h.JSON200.Truncated {
		return fmt.Errorf("history: %+v (%w)", h, err)
	}
	return nil
}

// knowledge.entities (memory-browse): prefix search with the coarse root
// and the precise type, the dossier with its records, and the 404 of an
// unknown entity. Generated client only.
func scenarioKnowledgeEntities(ctx context.Context, d *Driver) error {
	kind := "tool"
	r, err := d.Client.SearchKnowledgeEntitiesWithResponse(ctx, &c.SearchKnowledgeEntitiesParams{Q: ptr("pn"), Type: &kind})
	if err != nil || r.JSON200 == nil || len(r.JSON200.Items) != 1 {
		return fmt.Errorf("prefix + root: %+v (%w)", r, err)
	}
	e := r.JSON200.Items[0]
	if e.Name != "pnpm" || e.Type != "tool" || e.OntologyType == nil || *e.OntologyType != "tool" {
		return fmt.Errorf("the seeded entity: %+v", e)
	}
	if r, err := d.Client.SearchKnowledgeEntitiesWithResponse(ctx, &c.SearchKnowledgeEntitiesParams{Type: ptr("other")}); err != nil || r.JSON200 == nil || len(r.JSON200.Items) != 0 {
		return fmt.Errorf("root other has none in the fixture: %+v (%w)", r, err)
	}
	depth, lim := 1, 10
	g, err := d.Client.GetKnowledgeEntityWithResponse(ctx, e.Id, &c.GetKnowledgeEntityParams{Depth: &depth, Limit: &lim})
	if err != nil || g.JSON200 == nil || g.JSON200.Entity == nil || g.JSON200.Entity.Id != e.Id || len(g.JSON200.Records.Items) != 1 || len(g.JSON200.Neighborhood.Relationships) != 1 {
		return fmt.Errorf("dossier: %+v (%w)", g, err)
	}
	if rel := g.JSON200.Neighborhood.Relationships[0]; rel.Type != "uses" || rel.To != e.Id {
		return fmt.Errorf("the seeded relationship points at the entity: %+v", rel)
	}
	if g, err := d.Client.GetKnowledgeEntityWithResponse(ctx, "ent_nope", &c.GetKnowledgeEntityParams{}); err != nil || g.JSON404 == nil {
		return fmt.Errorf("unknown entity: %+v (%w)", g, err)
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
