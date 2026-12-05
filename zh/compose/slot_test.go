package compose

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestSlotProvideAndWithdraw(t *testing.T) {
	p := New()
	s := NewSlot[string](p, "greeting")
	if _, _, ok := s.Get(); ok {
		t.Fatal("fresh slot reports bound")
	}
	d, err := s.Provide(p.Root(), "hello")
	if err != nil {
		t.Fatalf("provide: %v", err)
	}
	if v, uid, ok := s.Get(); !ok || v != "hello" || uid == 0 {
		t.Fatalf("after provide: %q uid=%d ok=%v", v, uid, ok)
	}
	d()
	if _, _, ok := s.Get(); ok {
		t.Fatal("slot still bound after withdraw")
	}
}

func TestSlotDoubleProvideRejected(t *testing.T) {
	p := New()
	s := NewSlot[int](p, "n")
	if _, err := s.Provide(p.Root(), 1); err != nil {
		t.Fatalf("first provide: %v", err)
	}
	d2, err := s.Provide(p.Root(), 2)
	if !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("second provide err = %v, want ErrSlotTaken", err)
	}
	if d2 != nil {
		t.Fatal("rejected provider received a disposer")
	}
	if v, _, ok := s.Get(); !ok || v != 1 {
		t.Fatalf("original binding disturbed: %d ok=%v", v, ok)
	}
}

// TestProviderIDNeverReused: a re-provided slot gets a fresh id even with
// an equal value — the basis of identity-based change detection.
func TestProviderIDNeverReused(t *testing.T) {
	p := New()
	s := NewSlot[string](p, "x")
	d1, _ := s.Provide(p.Root(), "same")
	_, uid1, _ := s.Get()
	d1()
	d2, _ := s.Provide(p.Root(), "same")
	defer d2()
	_, uid2, _ := s.Get()
	if uid1 == uid2 {
		t.Fatalf("provider id reused (%d) for a re-provision", uid1)
	}
}

// TestProvideOnClosedScopeIsAnError: a closing scope must report, never
// silently bind nothing.
func TestProvideOnClosedScopeIsAnError(t *testing.T) {
	p := New()
	s := NewSlot[int](p, "n")
	sc := p.Scope()
	sc.close()
	if _, err := s.Provide(sc, 1); !errors.Is(err, ErrScopeClosed) {
		t.Fatalf("err = %v, want ErrScopeClosed", err)
	}
	if _, _, ok := s.Get(); ok {
		t.Fatal("a closed scope bound the slot")
	}
}

// TestWithdrawUndoIsTheBindings: the provision's disposer IS the entry
// withdraw() runs — so after a provider's withdraw the slot is empty and
// the plate's notify saw it.
func TestWithdrawUndoIsTheBindings(t *testing.T) {
	p := New()
	var notified atomic.Int32
	p.onNotify = func() { notified.Add(1) }
	s := NewSlot[int](p, "svc")
	sc := p.Scope()
	if _, err := s.Provide(sc, 7); err != nil {
		t.Fatal(err)
	}
	sc.withdraw()
	if _, _, ok := s.Get(); ok {
		t.Fatal("binding survived the scope's withdraw")
	}
	if notified.Load() < 2 {
		t.Fatalf("notify ran %d times, want ≥2 (provide + withdraw)", notified.Load())
	}
}
