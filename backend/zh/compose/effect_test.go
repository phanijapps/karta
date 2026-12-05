package compose

import (
	"sync"
	"sync/atomic"
	"testing"
)

// ok is the effect helper for tests: an undo and no post-registration hook.
func ok(undo func()) (func(), func()) { return undo, nil }

// TestDisposerFiresOnce: a disposer invoked twice runs its undo exactly once.
func TestDisposerFiresOnce(t *testing.T) {
	p := New()
	var undos atomic.Int32
	d := p.Effect(func() (func(), func()) {
		return ok(func() { undos.Add(1) })
	})
	d()
	d()
	if got := undos.Load(); got != 1 {
		t.Fatalf("undo ran %d times, want 1", got)
	}
}

// TestLIFOWithinOneScope: a scope's effects undo newest-first.
func TestLIFOWithinOneScope(t *testing.T) {
	p := New()
	var order []string
	s := p.Scope()
	s.Effect(func() (func(), func()) { return ok(func() { order = append(order, "A") }) })
	s.Effect(func() (func(), func()) { return ok(func() { order = append(order, "B") }) })
	s.Effect(func() (func(), func()) { return ok(func() { order = append(order, "C") }) })
	s.close()
	if len(order) != 3 || order[0] != "C" || order[1] != "B" || order[2] != "A" {
		t.Fatalf("undo order %v, want [C B A]", order)
	}
}

// TestIndependentScopes: disposing one scope leaves the other's effects
// live and functional — recovery exactness at the effect level.
func TestIndependentScopes(t *testing.T) {
	p := New()
	var aLive, bLive atomic.Bool
	aLive.Store(true)
	bLive.Store(true)

	sa := p.Scope()
	sa.Effect(func() (func(), func()) { return ok(func() { aLive.Store(false) }) })

	sb := p.Scope()
	sb.Effect(func() (func(), func()) { return ok(func() { bLive.Store(false) }) })

	sa.close()
	if aLive.Load() {
		t.Fatal("scope A's effect still live after close")
	}
	if !bLive.Load() {
		t.Fatal("scope B's effect was undone by A's close — scopes are not independent")
	}
	sb.close()
	if bLive.Load() {
		t.Fatal("scope B's effect still live after its own close")
	}
}

// TestSingleDisposerLeavesSiblings: disposing one effect does not touch
// the others the same scope registered.
func TestSingleDisposerLeavesSiblings(t *testing.T) {
	p := New()
	var x, y atomic.Bool
	x.Store(true)
	y.Store(true)
	s := p.Scope()
	dx := s.Effect(func() (func(), func()) { return ok(func() { x.Store(false) }) })
	_ = s.Effect(func() (func(), func()) { return ok(func() { y.Store(false) }) })
	dx()
	if x.Load() {
		t.Fatal("x not undone")
	}
	if !y.Load() {
		t.Fatal("y undone by x's disposer")
	}
	s.close()
	if y.Load() {
		t.Fatal("y not undone by scope close")
	}
}

// TestDeadScopeRefusesEffects: a closed scope registers nothing.
func TestDeadScopeRefusesEffects(t *testing.T) {
	p := New()
	s := p.Scope()
	s.close()
	var ran atomic.Bool
	d := s.Effect(func() (func(), func()) { ran.Store(true); return nil, nil })
	if ran.Load() {
		t.Fatal("do ran under a dead scope")
	}
	d() // must be a harmless no-op
}

// TestNilUndoIsFine: an effect may have nothing to undo.
func TestNilUndoIsFine(t *testing.T) {
	p := New()
	d := p.Effect(func() (func(), func()) { return nil, nil })
	d()
}

// TestAfterRunsOutsideLock: the after hook may call back into the plate.
func TestAfterRunsOutsideLock(t *testing.T) {
	p := New()
	var inAfter atomic.Bool
	p.Effect(func() (func(), func()) {
		return nil, func() {
			// Re-entering the plate from after must not deadlock.
			p.Effect(func() (func(), func()) { inAfter.Store(true); return nil, nil })
		}
	})
	if !inAfter.Load() {
		t.Fatal("after did not run")
	}
}

// TestEffectConcurrent: disposers fired from many goroutines never
// double-undo and never race (run with -race).
func TestEffectConcurrent(t *testing.T) {
	p := New()
	var undos atomic.Int32
	s := p.Scope()
	var ds []Disposer
	for i := 0; i < 100; i++ {
		ds = append(ds, s.Effect(func() (func(), func()) {
			return ok(func() { undos.Add(1) })
		}))
	}
	var wg sync.WaitGroup
	for _, d := range ds {
		wg.Add(2)
		go func(d Disposer) { defer wg.Done(); d() }(d)
		go func(d Disposer) { defer wg.Done(); d() }(d)
	}
	wg.Wait()
	if got := undos.Load(); got != 100 {
		t.Fatalf("undos ran %d times, want 100", got)
	}
}
