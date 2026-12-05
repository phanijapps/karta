package compose

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fake is a minimal piece: counts on/off, can fail, can block in On.
type fake struct {
	name  string
	needs []Binding
	fail  error
	block <-chan struct{}
	rec   func(string) // records its undo for ordering tests

	on, off atomic.Int32
}

func (f *fake) Name() string     { return f.name }
func (f *fake) Needs() []Binding { return f.needs }
func (f *fake) On(ctx context.Context, v View, s *Scope) (func(), error) {
	f.on.Add(1)
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.fail != nil {
		return nil, f.fail
	}
	return func() {
		f.off.Add(1)
		if f.rec != nil {
			f.rec(f.name + "-off")
		}
	}, nil
}

// providerPiece binds a slot in On and lets the test hook its undo.
type providerPiece struct {
	name         string
	slot         *Slot[int]
	afterProvide func() func()  // the piece's own undo
	extraEffect  func(s *Scope) // an additional scope effect, for ordering
}

func (pp *providerPiece) Name() string     { return pp.name }
func (pp *providerPiece) Needs() []Binding { return nil }
func (pp *providerPiece) On(ctx context.Context, v View, s *Scope) (func(), error) {
	if _, err := pp.slot.Provide(s, 42); err != nil {
		return nil, err
	}
	if pp.extraEffect != nil {
		pp.extraEffect(s)
	}
	return pp.afterProvide(), nil
}

// settleTimeout bounds how long tests wait for a transition to land.
const settleTimeout = 3 * time.Second

func waitState(t *testing.T, ps *PieceState, want State) {
	t.Helper()
	deadline := time.Now().Add(settleTimeout)
	for ps.State() != want {
		if time.Now().After(deadline) {
			t.Fatalf("%s: state %s, want %s (err %v)", ps.spec.Name(), ps.State(), want, ps.Err())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPieceSleepsUntilNeedsProvided(t *testing.T) {
	p := New()
	dep := NewSlot[int](p)
	ps := p.Mount(&fake{name: "consumer", needs: []Binding{dep}})
	if ps.State() != Sleeping {
		t.Fatalf("state %s before any need, want sleeping", ps.State())
	}
	d, _ := dep.Provide(p.Root(), 7)
	defer d()
	waitState(t, ps, Active)
	if got := p.livePieces()[0].State(); got != Active {
		t.Fatalf("state %s", got)
	}
}

func TestPieceDeactivatesOnWithdrawal(t *testing.T) {
	p := New()
	dep := NewSlot[int](p)
	f := &fake{name: "consumer", needs: []Binding{dep}}
	ps := p.Mount(f)
	d, _ := dep.Provide(p.Root(), 7)
	waitState(t, ps, Active)
	d()
	waitState(t, ps, Sleeping)
	if f.off.Load() != 1 {
		t.Fatalf("undo ran %d times, want 1", f.off.Load())
	}
}

// TestPieceReactivatesOnNewProvider: equal value, new provider.
func TestPieceReactivatesOnNewProvider(t *testing.T) {
	p := New()
	dep := NewSlot[int](p)
	f := &fake{name: "consumer", needs: []Binding{dep}}
	ps := p.Mount(f)
	d1, _ := dep.Provide(p.Root(), 7)
	waitState(t, ps, Active)
	d1()
	waitState(t, ps, Sleeping)
	d2, _ := dep.Provide(p.Root(), 7)
	defer d2()
	waitState(t, ps, Active)
	if f.on.Load() != 2 {
		t.Fatalf("equal value from a new provider did not reactivate: on=%d", f.on.Load())
	}
}

func TestFailureIsStickyAndLeavesNothing(t *testing.T) {
	p := New()
	dep := NewSlot[int](p)
	var leaked atomic.Bool
	leaked.Store(true)
	bad := &failingPiece{name: "bad", leaked: &leaked, needs: []Binding{dep}}
	ps := p.Mount(bad)
	if ps.State() != Sleeping {
		t.Fatalf("a piece with an unmet need loaded: %s", ps.State())
	}
	d, _ := dep.Provide(p.Root(), 1)
	defer d()
	waitState(t, ps, Failed)
	if leaked.Load() {
		t.Fatal("a failed load left its registered effect behind")
	}
	time.Sleep(20 * time.Millisecond)
	if bad.onCalls.Load() != 1 {
		t.Fatalf("failed piece retried without an environment change: on=%d", bad.onCalls.Load())
	}
	d()
	waitState(t, ps, Sleeping)
	d2, _ := dep.Provide(p.Root(), 1)
	defer d2()
	waitState(t, ps, Failed)
	if bad.onCalls.Load() != 2 {
		t.Fatalf("retried %d times after a change, want 2 total", bad.onCalls.Load())
	}
}

type failingPiece struct {
	name    string
	needs   []Binding
	leaked  *atomic.Bool
	onCalls atomic.Int32
}

func (f *failingPiece) Name() string     { return f.name }
func (f *failingPiece) Needs() []Binding { return f.needs }
func (f *failingPiece) On(ctx context.Context, v View, s *Scope) (func(), error) {
	f.onCalls.Add(1)
	s.Effect(func() (func(), func()) { return func() { f.leaked.Store(false) }, nil })
	return nil, errors.New("boom")
}

// TestDrainBeforeWithdraw: bindings withdraw FIRST, dependents finish,
// and ONLY THEN does any other undo run — scope effects and own().
func TestDrainBeforeWithdraw(t *testing.T) {
	p := New()
	svc := NewSlot[int](p)
	var mu sync.Mutex
	var events []string
	rec := func(e string) { mu.Lock(); defer mu.Unlock(); events = append(events, e) }
	consumer := &fake{name: "consumer", needs: []Binding{svc}, rec: rec}
	p.Mount(consumer)
	provider := &providerPiece{
		name: "provider", slot: svc,
		extraEffect:  func(s *Scope) { s.Effect(func() (func(), func()) { return func() { rec("scope-effect-undo") }, nil }) },
		afterProvide: func() func() { return func() { rec("own-undo") } },
	}
	p.Mount(provider)
	waitState(t, p.livePieces()[0], Active)
	waitState(t, p.livePieces()[1], Active)
	if err := p.Unmount(context.Background(), "provider"); err != nil {
		t.Fatal(err)
	}
	waitState(t, pieceByName(p, "consumer"), Sleeping)
	mu.Lock()
	defer mu.Unlock()
	want := []string{"consumer-off", "scope-effect-undo", "own-undo"}
	if len(events) != len(want) || events[0] != want[0] || events[1] != want[1] || events[2] != want[2] {
		t.Fatalf("teardown order %v, want %v (bindings → drain → other effects → own)", events, want)
	}
}

func pieceByName(p *Plate, n string) *PieceState {
	for _, ps := range p.livePieces() {
		if ps.spec.Name() == n {
			return ps
		}
	}
	return nil
}

func TestInertiaMidTransitionChangeQueues(t *testing.T) {
	p := New()
	dep := NewSlot[int](p)
	release := make(chan struct{})
	f := &fake{name: "slow", needs: []Binding{dep}, block: release}
	ps := p.Mount(f)
	d, _ := dep.Provide(p.Root(), 1)
	waitState(t, ps, Loading)
	d()
	time.Sleep(10 * time.Millisecond)
	if ps.State() != Loading {
		t.Fatalf("state changed to %s during load — inertia violated", ps.State())
	}
	close(release)
	waitState(t, ps, Sleeping)
	if f.on.Load() != 1 {
		t.Fatalf("On ran %d times, want 1", f.on.Load())
	}
}

func TestUnmountDrainsAndUndoes(t *testing.T) {
	p := New()
	f := &fake{name: "solo"}
	ps := p.Mount(f)
	waitState(t, ps, Active)
	if err := p.Unmount(context.Background(), "solo"); err != nil {
		t.Fatal(err)
	}
	if f.off.Load() != 1 {
		t.Fatalf("undo ran %d times, want 1", f.off.Load())
	}
	if err := p.Unmount(context.Background(), "solo"); err != nil {
		t.Fatalf("second unmount: %v", err)
	}
}

func TestMountIsIdempotent(t *testing.T) {
	p := New()
	f1 := &fake{name: "x"}
	f2 := &fake{name: "x"}
	ps1 := p.Mount(f1)
	ps2 := p.Mount(f2)
	if ps1 != ps2 {
		t.Fatal("second mount returned a different state")
	}
	waitState(t, ps1, Active)
	if f2.on.Load() != 0 {
		t.Fatal("second piece's On ran")
	}
}

// TestUnmountWhileLoading: unmount during On waits for it to land, then
// runs the REAL unload — scope effects undone, ctx cancelled, own() run.
func TestUnmountWhileLoading(t *testing.T) {
	p := New()
	release := make(chan struct{})
	var scopeUndone, ownRan, ctxCancelled atomic.Bool
	f := &recordingPiece{name: "slow", block: release, ctxWasCancelled: &ctxCancelled, scopeUndone: &scopeUndone, ownRan: &ownRan}
	ps := p.Mount(f)
	waitState(t, ps, Loading)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); _ = p.Unmount(context.Background(), "slow") }()
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()
	if !ctxCancelled.Load() || !scopeUndone.Load() || !ownRan.Load() {
		t.Fatalf("leak: ctxCancelled=%v scopeUndone=%v ownRan=%v — the landed-Active piece was not unloaded", ctxCancelled.Load(), scopeUndone.Load(), ownRan.Load())
	}
}

type recordingPiece struct {
	name            string
	block           <-chan struct{}
	ctxWasCancelled *atomic.Bool
	scopeUndone     *atomic.Bool
	ownRan          *atomic.Bool
}

func (r *recordingPiece) Name() string     { return r.name }
func (r *recordingPiece) Needs() []Binding { return nil }
func (r *recordingPiece) On(ctx context.Context, v View, s *Scope) (func(), error) {
	r.scopeUndone.Store(false)
	r.ownRan.Store(false)
	s.Effect(func() (func(), func()) { return func() { r.scopeUndone.Store(true) }, nil })
	select {
	case <-r.block:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return func() {
		r.ctxWasCancelled.Store(ctx.Err() != nil)
		r.ownRan.Store(true)
	}, nil
}
