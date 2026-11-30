package alaya

// The relationship rules proven at the service and driver level
// (distill-relations D-R2–D-R6): the ledger's identity (a replay never
// inflates; same-batch citations fold), the write gate, Connect's one
// transaction, the declaration resolver's ambiguity refusal, and the
// retired verb's verdict. The fake driver in the budgeted suite; the
// transactional cases re-run on the real driver under ALAYA_DRIVER.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"zbot/backend/internal/domain"
)

func relBatch(from, to, typ, session string, basis string, recs ...string) domain.DistillationBatch {
	return domain.DistillationBatch{Session: session,
		Relationships: []domain.Relationship{{From: from, To: to, Type: typ, Confidence: domain.BasisConfidence(basis), Provenance: domain.ProvenanceFor(domain.SourceDistiller, session)}},
		Contributions: []domain.RelationshipContribution{{Provenance: domain.ProvenanceFor(domain.SourceDistiller, session), Basis: basis, RecordIDs: recs, AssertedFrom: from, AssertedTo: to}},
	}
}

// A batch applied twice at the DRIVER level (the marker reset to a failed
// attempt between — the only way data survives without its success
// marker): the edge keeps ONE unit and its confidence converged once.
func TestLedgerReplayNeverInflates(t *testing.T) {
	s := newTestSystem(t)
	ctx := context.Background()
	if _, err := s.ApplyDistillation(ctx, "seed", DistillationExtraction{Entities: []DistillationEntity{{Name: "Acme", Type: "organization"}, {Name: "pnpm", Type: "tool"}},
		Observations: []domain.Observation{{Kind: domain.MemoryKindFact, Content: "Acme uses pnpm", Entities: []string{"pnpm"}}}}, hostFor("seed")); err != nil {
		t.Fatal(err)
	}
	acme, _, _ := s.store.ResolveEntity(ctx, "acme")
	pnpm, _, _ := s.store.ResolveEntity(ctx, "pnpm")
	drv := s.storeSnapshot()
	b := relBatch(acme.ID, pnpm.ID, "uses", "sess-r", domain.BasisStated)
	if _, err := drv.ApplyDistillation(ctx, b); err != nil {
		t.Fatal(err)
	}
	edges, _ := s.GraphEdges(ctx, 10)
	if len(edges) != 1 {
		t.Fatalf("one edge: %+v", edges)
	}
	before := edges[0]
	if err := drv.MarkDistilled(ctx, "sess-r", 1, false); err != nil { // a failed-attempt marker: retryable
		t.Fatal(err)
	}
	if _, err := drv.ApplyDistillation(ctx, b); err != nil {
		t.Fatalf("the replay applies (the marker is retryable): %v", err)
	}
	edges, _ = s.GraphEdges(ctx, 10)
	units, _, _ := s.RelationshipContributions(ctx, edges[0].ID, 10)
	if len(edges) != 1 || len(units) != 1 || edges[0].Confidence != before.Confidence || edges[0].Support != 1 {
		t.Fatalf("the replay wrote nothing and converged nothing: edges %d units %d confidence %f (was %f) support %d", len(edges), len(units), edges[0].Confidence, before.Confidence, edges[0].Support)
	}
	// a DIFFERENT session with the same evidence is a second unit and converges once
	b2 := relBatch(acme.ID, pnpm.ID, "uses", "sess-r2", domain.BasisStated)
	if _, err := drv.ApplyDistillation(ctx, b2); err != nil {
		t.Fatal(err)
	}
	edges, _ = s.GraphEdges(ctx, 10)
	units, _, _ = s.RelationshipContributions(ctx, edges[0].ID, 10)
	if len(units) != 2 || edges[0].Support != 2 || edges[0].Confidence <= before.Confidence {
		t.Fatalf("a distinct session converges once: units %d support %d confidence %f (was %f)", len(units), edges[0].Support, edges[0].Confidence, before.Confidence)
	}
}

// One session asserting the same edge twice with different bases and
// records: ONE unit, the strongest basis, the union of the record ids.
func TestSameBatchCitationsFoldIntoOneUnit(t *testing.T) {
	s := newTestSystem(t)
	ctx := context.Background()
	x := DistillationExtraction{Entities: []DistillationEntity{{Name: "Acme", Type: "organization"}, {Name: "pnpm", Type: "tool"}},
		Observations: []domain.Observation{
			{Kind: domain.MemoryKindFact, Content: "Acme uses pnpm", Entities: []string{"pnpm"}},
			{Kind: domain.MemoryKindObservation, Content: "Acme's builds depend on pnpm", Entities: []string{"pnpm"}},
		},
		Relationships: []DistillationRelationship{
			{From: "Acme", To: "pnpm", Type: "uses", EvidenceSlots: []int{0}, Basis: domain.BasisStated},
			{From: "Acme", To: "pnpm", Type: "uses", EvidenceSlots: []int{1}, Basis: domain.BasisImplied},
		}}
	if _, err := s.ApplyDistillation(ctx, "sess-f", x, hostFor("sess-f")); err != nil {
		t.Fatal(err)
	}
	edges, _ := s.GraphEdges(ctx, 10)
	if len(edges) != 1 {
		t.Fatalf("one edge: %+v", edges)
	}
	units, _, _ := s.RelationshipContributions(ctx, edges[0].ID, 10)
	if len(units) != 1 || units[0].Basis != domain.BasisStated || len(units[0].RecordIDs) != 2 || edges[0].Basis[domain.BasisStated] != 1 {
		t.Fatalf("one unit, the strongest basis, both records: %+v / %+v", units, edges[0].Basis)
	}
}

// The write gate: an unaccepted verb is refused with the accepted list; an
// unresolved id is a dangling error (never a new entity named by an id); a
// later failure orphans the endpoint an earlier step created.
func TestConnectGate(t *testing.T) {
	s := newTestSystem(t)
	ctx := context.Background()
	_, err := s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "Acme", Type: "hangs_out_with"}, agentCtx("e1"))
	var ae *domain.AlayaError
	if !errors.As(err, &ae) || ae.Code != domain.ErrInvalidInput || !strings.Contains(err.Error(), "accepted: ") || !strings.Contains(err.Error(), "uses") {
		t.Fatalf("an unaccepted verb is refused with the accepted list: %v", err)
	}
	if _, found, _ := s.EntityByReference(ctx, "alice"); found {
		t.Fatal("a refusal creates no endpoint")
	}
	_, err = s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "ent_missing", Type: "uses"}, agentCtx("e1"))
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("a dangling id is an error: %v", err)
	}
	if _, found, _ := s.EntityByReference(ctx, "ent_missing"); found {
		t.Fatal("an id is never created as a name")
	}
	if _, found, _ := s.EntityByReference(ctx, "alice"); found {
		t.Fatal("the later failure orphans the endpoint the earlier step created (one transaction)")
	}
	// a name miss creates both endpoints (reported); a repeat within the execution is the same unit
	res, err := s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "Acme", Type: "works_on"}, agentCtx("e1"))
	if err != nil || len(res.CreatedEndpoints) != 2 || res.Confidence != domain.BasisConfidence(domain.BasisAgentAssertion) {
		t.Fatalf("a name miss creates, reported: %+v %v", res, err)
	}
	res2, err := s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "Acme", Type: "works_on"}, agentCtx("e1"))
	if err != nil || res2.ID != res.ID || res2.Confidence != res.Confidence || len(res2.CreatedEndpoints) != 0 {
		t.Fatalf("a repeat within one execution is the same unit: %+v %v", res2, err)
	}
	res3, err := s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "Acme", Type: "works_on"}, agentCtx("e2"))
	if err != nil || res3.Confidence <= res.Confidence {
		t.Fatalf("a later execution converges once: %+v %v", res3, err)
	}
	// the unit and the summary read back
	d, err := s.BrowseRelationship(ctx, res.ID, 20)
	if err != nil || len(d.Contributions) != 2 || d.Relationship.Basis[domain.BasisAgentAssertion] != 2 || d.Relationship.TypeStatus != domain.TypeStatusAccepted || d.TypeDefinition == "" {
		t.Fatalf("the detail: %+v %v", d, err)
	}
	// the supplied confidence argument is ignored (host policy by basis)
	res4, err := s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "Bob", Type: "knows_not", Confidence: f64p(0.99)}, agentCtx("e3"))
	_ = res4
	if err == nil {
		t.Fatal("an unaccepted verb is refused whatever the confidence")
	}
	res5, err := s.ConnectReporting(ctx, domain.ConnectRequest{From: "Alice", To: "Bob", Type: "related_to", Confidence: f64p(0.99)}, agentCtx("e3"))
	if err != nil || res5.Confidence != domain.BasisConfidence(domain.BasisAgentAssertion) {
		t.Fatalf("the confidence argument is ignored: %+v %v", res5, err)
	}
}

// The declaration resolver: an existing entity whose alias equals another
// declaration's name refuses the batch; an existing-but-undeclared endpoint
// is skipped and reported; an omitted entity by id is not an endpoint.
func TestDeclarationResolver(t *testing.T) {
	s := newTestSystem(t)
	ctx := context.Background()
	// "Gizmo" exists with the alias "widget"; "Widget" is also declared as a new entity
	if _, err := s.ApplyDistillation(ctx, "seed", DistillationExtraction{Entities: []DistillationEntity{{Name: "Gizmo", Type: "tool", Aliases: []string{"widget"}}}}, hostFor("seed")); err != nil {
		t.Fatal(err)
	}
	_, err := s.ApplyDistillation(ctx, "sess-amb", DistillationExtraction{
		Entities:      []DistillationEntity{{Name: "Widget", Type: "tool"}, {Name: "Alice", Type: "person"}},
		Observations:  []domain.Observation{{Kind: domain.MemoryKindFact, Content: "Alice uses Widget"}},
		Relationships: []DistillationRelationship{{From: "Alice", To: "Widget", Type: "uses", EvidenceSlots: []int{0}, Basis: domain.BasisStated}}}, hostFor("sess-amb"))
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("a declared name that is another stored row's alias refuses the batch: %v", err)
	}
	// an existing but undeclared endpoint is skipped and reported
	gizmo, _, _ := s.EntityByReference(ctx, "gizmo")
	out, err := s.ApplyDistillation(ctx, "sess-und", DistillationExtraction{
		Entities:      []DistillationEntity{{Name: "Alice", Type: "person"}},
		Observations:  []domain.Observation{{Kind: domain.MemoryKindFact, Content: "Alice uses tools"}},
		Relationships: []DistillationRelationship{{From: "Alice", To: gizmo.ID, Type: "uses", EvidenceSlots: []int{0}, Basis: domain.BasisStated}}}, hostFor("sess-und"))
	if err != nil || len(out.Relationships) != 0 || !hasLine(out.Proposals, "not a declared entity") {
		t.Fatalf("an existing-but-undeclared endpoint (by id) is skipped and reported: %v %+v", err, out.Proposals)
	}
}

// A retired relation type is refused by name and never falls back; it
// reaches the kinded correction with the accepted relation types.
func TestRetiredVerbNeverFallsBack(t *testing.T) {
	s := newTestSystem(t)
	ctx := context.Background()
	applyProps(s, "sess-p", ProposedType{Kind: "relation", Name: "hangs_out_with", Definition: "X hangs out with Y.", Parent: "related_to"})
	if _, err := s.DecideOntologyType(ctx, "relation:hangs_out_with", domain.DecisionAccept, 1, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DecideOntologyType(ctx, "relation:hangs_out_with", domain.DecisionRetire, lookup(s, "relation:hangs_out_with").Revision, "test"); err != nil {
		t.Fatal(err)
	}
	_, err := s.ApplyDistillation(ctx, "sess-ret", DistillationExtraction{
		Entities:      []DistillationEntity{{Name: "A", Type: "tool"}, {Name: "B", Type: "tool"}},
		Observations:  []domain.Observation{{Kind: domain.MemoryKindFact, Content: "A hangs out with B"}},
		Relationships: []DistillationRelationship{{From: "A", To: "B", Type: "hangs_out_with", EvidenceSlots: []int{0}, Basis: domain.BasisStated}}}, hostFor("sess-ret"))
	var ud *domain.UndeclaredTypes
	if !errors.As(err, &ud) || len(ud.Relations) != 1 || ud.Relations[0] != "hangs_out_with" || !containsStr(ud.AcceptedRelations, "related_to") {
		t.Fatalf("a retired verb reaches the kinded correction with the accepted relation types: %v", err)
	}
	if edges, _ := s.GraphEdges(ctx, 10); len(edges) != 0 {
		t.Fatalf("nothing is written under a parent: %+v", edges)
	}
}

// The crossing batch uses the relation type it promotes; the third
// DISTINCT session promotes; a same-session retry never voted twice.
func TestRelationPromotionCrossing(t *testing.T) {
	s := newTestSystem(t)
	ctx := context.Background()
	p := ProposedType{Kind: "relation", Name: "hangs_out_with", Definition: "X hangs out with Y.", Parent: "related_to"}
	ballot := func(session string) DistillationExtraction {
		return DistillationExtraction{ProposedTypes: []ProposedType{p},
			Entities:      []DistillationEntity{{Name: "A", Type: "tool"}, {Name: "B", Type: "tool"}},
			Observations:  []domain.Observation{{Kind: domain.MemoryKindFact, Content: "A hangs out with B"}},
			Relationships: []DistillationRelationship{{From: "A", To: "B", Type: "hangs_out_with", EvidenceSlots: []int{0}, Basis: domain.BasisStated}}}
	}
	for _, session := range []string{"s1", "s2"} { // through the real commit: a retry of s1 is the same session (its marker refuses a second run — never a second vote)
		if _, err := s.ApplyDistillation(ctx, session, ballot(session), hostFor(session)); err != nil {
			t.Fatal(err)
		}
	}
	ty, props := lookup2(s, ctx, "relation:hangs_out_with")
	if ty.Status != domain.TypeProposed || len(props) != 2 {
		t.Fatalf("two distinct votes: %+v %d", ty, len(props))
	}
	// the third session's extraction types relationships with the type it promotes
	x := DistillationExtraction{ProposedTypes: []ProposedType{p},
		Entities:      []DistillationEntity{{Name: "A", Type: "tool"}, {Name: "B", Type: "tool"}},
		Observations:  []domain.Observation{{Kind: domain.MemoryKindFact, Content: "A hangs out with B"}},
		Relationships: []DistillationRelationship{{From: "A", To: "B", Type: "hangs_out_with", EvidenceSlots: []int{0}, Basis: domain.BasisStated}}}
	if _, err := s.ApplyDistillation(ctx, "s3", x, hostFor("s3")); err != nil {
		t.Fatal(err)
	}
	ty, _ = lookup2(s, ctx, "relation:hangs_out_with")
	if ty.Status != domain.TypeAccepted || ty.Support != 3 {
		t.Fatalf("promoted on the third distinct vote: %+v", ty)
	}
	// pending occurrences are never relabelled: s1/s2's edge stays related_to;
	// the crossing batch writes under the promoted key itself
	edges, _ := s.GraphEdges(ctx, 10)
	if len(edges) != 2 {
		t.Fatalf("two stored edges: %+v", edges)
	}
	var pending, promoted *domain.Relationship
	for i := range edges {
		switch edges[i].Type {
		case "related_to":
			pending = &edges[i]
		case "hangs_out_with":
			promoted = &edges[i]
		}
	}
	if pending == nil || pending.Support != 2 || promoted == nil || promoted.Support != 1 || promoted.TypeStatus != domain.TypeStatusAccepted {
		t.Fatalf("the crossing batch writes under the promoted key: %+v", edges)
	}
	if units, _, _ := s.RelationshipContributions(ctx, pending.ID, 10); len(units) != 2 || units[0].RequestedType != "hangs_out_with" {
		t.Fatalf("the pending edge's units record the requested type: %+v", units)
	}
}

func lookup2(s *System, ctx context.Context, id string) (domain.OntologyType, []domain.TypeProposal) {
	ty, props, _ := s.GetOntologyType(ctx, id)
	return ty, props
}

func agentCtx(exec string) domain.AlayaHostContext {
	return domain.AlayaHostContext{Source: domain.SourceAgent, SessionID: "s-agent", ExecutionID: exec, AgentID: "root"}
}

func f64p(v float64) *float64 { return &v }
