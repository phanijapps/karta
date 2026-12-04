package compose

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

// TestEntryIDMustMatchName: an entry whose ID disagrees with its piece's
// name is a caller bug and is skipped — the name is the identity.
func TestEntryIDMustMatchName(t *testing.T) {
	p := New()
	f := &fake{name: "real"}
	if err := p.Reconcile(context.Background(), []Entry{{ID: "wrong", Piece: f}}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if _, mounted := p.livePieces2()["real"]; mounted {
		t.Fatal("mismatched entry was mounted")
	}
	if _, mounted := p.livePieces2()["wrong"]; mounted {
		t.Fatal("mismatched entry was mounted under its ID")
	}
}

// TestReconcileFailingEntryIsIsolated: the spec scenario — one entry
// failing during reconciliation leaves no partial registrations while the
// other entries still reconcile.
func TestReconcileFailingEntryIsIsolated(t *testing.T) {
	p := New()
	var leaked atomic.Bool
	leaked.Store(true)
	bad := &failingPiece{name: "bad", leaked: &leaked}
	good := &fake{name: "good"}
	if err := p.Reconcile(context.Background(), []Entry{
		{ID: "bad", Piece: bad},
		{ID: "good", Piece: good},
	}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	waitState(t, p.livePieces2()["bad"], Failed)
	waitState(t, p.livePieces2()["good"], Active)
	if leaked.Load() {
		t.Fatal("failed entry left a registration behind")
	}
}

// failingPiece registers one effect then fails; its effect's undo clears
// leaked, so a surviving registration is detectable.
type failingPiece struct {
	name    string
	leaked  *atomic.Bool
	onCalls atomic.Int32
}

func (f *failingPiece) Name() string     { return f.name }
func (f *failingPiece) Needs() []Binding { return nil }
func (f *failingPiece) On(ctx context.Context, v View, s *Scope) (func(), error) {
	f.onCalls.Add(1)
	s.Effect(func() (func(), func()) { return func() { f.leaked.Store(false) }, nil })
	return nil, errors.New("boom")
}

// TestReconcileUnmatchesDisabledAndAbsent: the three ways an entry leaves.
func TestReconcileUnmatchesDisabledAndAbsent(t *testing.T) {
	p := New()
	mk := func(n string) Piece { return &fake{name: n} }
	ctx := context.Background()
	if err := p.Reconcile(ctx, []Entry{{ID: "a", Piece: mk("a")}, {ID: "b", Piece: mk("b")}}); err != nil {
		t.Fatal(err)
	}
	// a becomes disabled; b is absent from the new desired state.
	if err := p.Reconcile(ctx, []Entry{{ID: "a", Piece: mk("a"), Disabled: true}}); err != nil {
		t.Fatal(err)
	}
	if len(p.livePieces2()) != 0 {
		t.Fatalf("disabled/absent entries still mounted: %v", keys(p))
	}
}

func keys(p *Plate) []string {
	var out []string
	for n := range p.livePieces2() {
		out = append(out, n)
	}
	return out
}
