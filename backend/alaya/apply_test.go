package alaya

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"zbot/backend/internal/domain"
)

// The distiller's single transaction through the real path (knowledge-
// ontology D-O5, D-O9): a batch commits whole, an undeclared type
// writes nothing, a failure at any step rolls everything back, a re-run
// is refused, and exactly one event is emitted per batch.

func extractionFixture() DistillationExtraction {
	return DistillationExtraction{
		ProposedTypes: []ProposedType{{Kind: "entity", Name: "editor", Definition: "A text editor.", Parent: "tool"}},
		Entities: []DistillationEntity{
			{Name: "Neovim", Type: "editor", Aliases: []string{"nvim"}},
			{Name: "Acme", Type: "org"},
			{Name: "Alice", Type: "person"},
		},
		Observations: []domain.Observation{
			{Kind: domain.MemoryKindFact, Content: "Alice uses Neovim at Acme", Confidence: f64(0.9), Entities: []string{"Neovim", "Acme"}},
			{Kind: domain.MemoryKindPreference, Content: "Prefers modal editing", Confidence: f64(0.8)},
		},
		Relationships: []DistillationRelationship{{From: "Alice", To: "Neovim", Type: "uses"}, {From: "Alice", To: "Acme", Type: "member_of"}},
	}
}

func f64(v float64) *float64 { return &v }

// fakeBus records every published event.
type fakeBus struct {
	mu     sync.Mutex
	events []domain.TimelineEvent
}

func (b *fakeBus) Publish(ctx context.Context, ev domain.TimelineEvent) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, ev)
	return nil
}
func (b *fakeBus) Subscribe(ctx context.Context, sessionID string) domain.Subscription {
	return &fakeSub{}
}

// fakeSub is an empty subscription (these tests never subscribe).
type fakeSub struct{}

func (f *fakeSub) Events() <-chan domain.TimelineEvent { return make(chan domain.TimelineEvent) }
func (f *fakeSub) OverflowCount() int64                { return 0 }

// newTestSystemWithBus is newTestSystem with a recording bus; the fault
// injections need the fake driver, so the ladybug run skips those tests.
func newTestSystemWithBus(t *testing.T) (*System, *fakeBus) {
	t.Helper()
	bus := &fakeBus{}
	if os.Getenv("ALAYA_DRIVER") == "ladybug" {
		sys, cleanup, err := openForTest(bus)
		if err != nil {
			t.Fatalf("ladybug driver: %v", err)
		}
		t.Cleanup(cleanup)
		return sys, bus
	}
	return &System{store: newFakeDriver(), bus: bus}, bus
}

func TestApplyDistillationCommitsWhole(t *testing.T) {
	s, bus := newTestSystemWithBus(t)
	ctx := context.Background()
	// an existing entity typed tool that the batch narrows to editor's parent (editor is pending → tool)
	if _, err := s.UpsertEntity(ctx, domain.EntityUpsert{Name: "Acme", Type: "organization"}); err != nil {
		t.Fatal(err)
	}
	out, err := s.ApplyDistillation(ctx, "sess-1", extractionFixture(), hostFor("sess-1"))
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(out.Entities) != 3 || len(out.Relationships) != 2 || len(out.Results) != 2 || out.Votes != 1 {
		t.Fatalf("outcome: %+v", out)
	}
	neovim, found, _ := s.storeSnapshot().ResolveEntity(ctx, "nvim")
	if !found || neovim.Type != "tool" || neovim.OntologyType != "tool" { // editor is pending: the reference carries its parent
		t.Fatalf("Neovim: %+v", neovim)
	}
	acme, _, _ := s.storeSnapshot().ResolveEntity(ctx, "acme")
	if acme.OntologyType != "organization" || acme.MentionCount != 2 {
		t.Fatalf("Acme bumped, type kept: %+v", acme)
	}
	// the observation mentions the NEW entity through the overlay
	var rec domain.MemoryRecord
	page, _ := s.storeSnapshot().ListRecords(ctx, domain.HistoryRequest{Subject: "user", ActiveOnly: true, Limit: 10})
	for _, r := range page.Items {
		if strings.Contains(r.Content, "Alice uses") {
			rec = r
		}
	}
	if len(rec.Entities) != 2 {
		t.Fatalf("the record's entities: %+v", rec)
	}
	// the marker is inside the transaction
	markers, _ := s.storeSnapshot().DistillationMarkers(ctx)
	if m, ok := markers["sess-1"]; !ok || m.Attempts != 0 || m.DeadLetter {
		t.Fatalf("marker: %+v", markers)
	}
	// a re-run is refused and writes nothing
	if _, err := s.ApplyDistillation(ctx, "sess-1", extractionFixture(), hostFor("sess-1")); err == nil || !strings.Contains(err.Error(), "already distilled") {
		t.Fatalf("re-run: %v", err)
	}
	// exactly two events: one per batch (the second an error)
	if n := countToolEvents(bus); n != 2 {
		t.Fatalf("events: %d (want one per batch)", n)
	}
}

func TestApplyDistillationUndeclaredWritesNothing(t *testing.T) {
	s, bus := newTestSystemWithBus(t)
	ctx := context.Background()
	x := extractionFixture()
	x.Entities = append(x.Entities, DistillationEntity{Name: "Thing", Type: "gizmo"})
	_, err := s.ApplyDistillation(ctx, "sess-2", x, hostFor("sess-2"))
	var ud *domain.UndeclaredTypes
	if !errors.As(err, &ud) || len(ud.Names) != 1 || ud.Names[0] != "gizmo" || !containsStr(ud.Accepted, "tool") {
		t.Fatalf("the refusal names the labels and the choices: %v", err)
	}
	// nothing: no votes (the editor proposal was valid, but the batch is one), no entities, no marker
	if ty, _, found, _ := s.storeSnapshot().GetOntologyType(ctx, "entity:editor"); found {
		t.Fatalf("no vote may persist: %+v", ty)
	}
	if _, found, _ := s.storeSnapshot().ResolveEntity(ctx, "neovim"); found {
		t.Fatal("no entity may persist")
	}
	if markers, _ := s.storeSnapshot().DistillationMarkers(ctx); len(markers) != 0 {
		t.Fatalf("no marker may persist: %+v", markers)
	}
	if n := countToolEvents(bus); n != 1 {
		t.Fatalf("events: %d (want the one error outcome)", n)
	}
}

func TestApplyDistillationRollsBackAtEveryStep(t *testing.T) {
	if os.Getenv("ALAYA_DRIVER") == "ladybug" {
		t.Skip("fault injections run on the fake driver only (the real driver's rollback is the next test)")
	}
	for _, step := range []string{"votes", "entities", "observations", "relationships", "marker"} {
		t.Run(step, func(t *testing.T) {
			s := newTestSystem(t)
			s.store.(*fakeDriver).failAt = step
			ctx := context.Background()
			_, err := s.ApplyDistillation(ctx, "sess-3", extractionFixture(), hostFor("sess-3"))
			if err == nil || !strings.Contains(err.Error(), "injected failure at "+step) {
				t.Fatalf("%s: %v", step, err)
			}
			drv := s.storeSnapshot()
			if _, _, found, _ := drv.GetOntologyType(ctx, "entity:editor"); found {
				t.Fatalf("%s: a vote persisted", step)
			}
			if _, found, _ := drv.ResolveEntity(ctx, "neovim"); found {
				t.Fatalf("%s: an entity persisted", step)
			}
			if page, _ := drv.ListRecords(ctx, domain.HistoryRequest{ActiveOnly: true, Limit: 10}); len(page.Items) != 0 {
				t.Fatalf("%s: an observation persisted", step)
			}
			if page, _ := drv.ListRecords(ctx, domain.HistoryRequest{ActiveOnly: true, Limit: 10}); len(page.Items) != 0 {
				t.Fatalf("%s: an observation persisted", step)
			}
			if n := len(drv.(*fakeDriver).relationships); n != 0 {
				t.Fatalf("%s: %d relationships persisted", step, n)
			}
			if markers, _ := drv.DistillationMarkers(ctx); len(markers) != 0 {
				t.Fatalf("%s: a marker persisted", step)
			}
			// the session is retryable
			s.store.(*fakeDriver).failAt = ""
			if _, err := s.ApplyDistillation(ctx, "sess-3", extractionFixture(), hostFor("sess-3")); err != nil {
				t.Fatalf("%s: the retry must commit: %v", step, err)
			}
		})
	}
}

func countToolEvents(bus *fakeBus) int {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	n := 0
	for _, ev := range bus.events {
		if ev.Kind == domain.EventAlayaToolInvoked {
			n++
		}
	}
	return n
}

// On the REAL driver a failure inside the transaction must roll back
// everything the engine already wrote: a relationship to an entity that
// does not exist makes the CREATE's MATCH fail after the entities and
// observations were written — nothing survives, the session is retryable.
func TestApplyDistillationRollsBackOnTheRealDriver(t *testing.T) {
	if os.Getenv("ALAYA_DRIVER") != "ladybug" {
		t.Skip("the real driver's rollback runs under ALAYA_DRIVER=ladybug")
	}
	s := newTestSystem(t)
	ctx := context.Background()
	x := extractionFixture()
	x.Relationships = append(x.Relationships, DistillationRelationship{From: "Alice", To: "ent_does_not_exist", Type: "uses"})
	batch, _, _, err := s.prepareDistillation(ctx, "sess-real", x, hostFor("sess-real"))
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	batch.Relationships = append(batch.Relationships, domain.Relationship{From: EntityIDForName("alice"), To: "ent_does_not_exist", Type: "uses",
		Confidence: baseConfidence, Provenance: hostFor("sess-real").Provenance(), CreatedAt: time.Now().UTC()})
	if _, err := s.storeSnapshot().ApplyDistillation(ctx, batch); err == nil {
		t.Fatal("a relationship to a missing entity must fail the batch")
	}
	drv := s.storeSnapshot()
	if _, found, _ := drv.ResolveEntity(ctx, "neovim"); found {
		t.Fatal("an entity survived the rollback")
	}
	if page, _ := drv.ListRecords(ctx, domain.HistoryRequest{ActiveOnly: true, Limit: 10}); len(page.Items) != 0 {
		t.Fatal("an observation survived the rollback")
	}
	if markers, _ := drv.DistillationMarkers(ctx); len(markers) != 0 {
		t.Fatal("a marker survived the rollback")
	}
	if _, _, found, _ := drv.GetOntologyType(ctx, "entity:editor"); found {
		t.Fatal("a vote survived the rollback")
	}
}

// The entity-id formula is pinned by a vector shared with the driver's
// test (ladybug/hash_test.go): the batch overlay must name the id the
// driver will assign.
func TestEntityIDForNameVector(t *testing.T) {
	if got, want := EntityIDForName("neovim"), "ent_"+sha256Hex20("neovim"); got != want {
		t.Fatalf("EntityIDForName = %s (want %s)", got, want)
	}
}

func sha256Hex20(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:20]
}
