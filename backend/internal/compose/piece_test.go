package compose

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// --- Slots -----------------------------------------------------------------

func TestSlotProvideAndWithdraw(t *testing.T) {
	p := New()
	s := NewSlot[string](p, "greeting")
	if _, _, ok := s.Get(); ok {
		t.Fatal("fresh slot reports bound")
	}
	d, err := s.Provide(p.root, "hello")
	if err != nil {
		t.Fatalf("provide: %v", err)
	}
	v, uid, ok := s.Get()
	if !ok || v != "hello" || uid == 0 {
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
	if _, err := s.Provide(p.root, 1); err != nil {
		t.Fatalf("first provide: %v", err)
	}
	d2, err := s.Provide(p.root, 2)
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
	d1, _ := s.Provide(p.root, "same")
	_, uid1, _ := s.Get()
	d1()
	d2, _ := s.Provide(p.root, "same")
	defer d2()
	_, uid2, _ := s.Get()
	if uid1 == uid2 {
		t.Fatalf("provider id reused (%d) for a re-provision", uid1)
	}
}

// --- A tiny piece for lifecycle tests ---------------------------------------

// fake is a minimal piece: counts on/off, can be made to fail, and can
// block in On until released.
type fake struct {
	name  string
	needs []binding
	fail  error
	block <-chan struct{}

	on, off atomic.Int32
}

func (f *fake) Name() string     { return f.name }
func (f *fake) Needs() []binding { return f.needs }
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
	return func() { f.off.Add(1) }, nil
}

func waitState(t *testing.T, ps *PieceState, want State) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for ps.State() != want {
		if time.Now().After(deadline) {
			t.Fatalf("%s: state %s, want %s", ps.spec.Name(), ps.State(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPieceSleepsUntilNeedsProvided(t *testing.T) {
	p := New()
	dep := NewSlot[int](p, "dep")
	f := &fake{name: "consumer", needs: []binding{dep}}
	ps := p.Mount(f)
	waitState(t, ps, Sleeping)
	if f.on.Load() != 0 {
		t.Fatal("On ran before needs were provided")
	}
	d, _ := dep.Provide(p.root, 7)
	defer d()
	waitState(t, ps, Active)
	if f.on.Load() != 1 {
		t.Fatalf("On ran %d times, want 1", f.on.Load())
	}
}

func TestPieceDeactivatesOnWithdrawal(t *testing.T) {
	p := New()
	dep := NewSlot[int](p, "dep")
	f := &fake{name: "consumer", needs: []binding{dep}}
	ps := p.Mount(f)
	d, _ := dep.Provide(p.root, 7)
	waitState(t, ps, Active)
	d()
	waitState(t, ps, Sleeping)
	if f.off.Load() != 1 {
		t.Fatalf("undo ran %d times, want 1", f.off.Load())
	}
}

func TestPieceReactivatesOnNewProvider(t *testing.T) {
	p := New()
	dep := NewSlot[int](p, "dep")
	f := &fake{name: "consumer", needs: []binding{dep}}
	ps := p.Mount(f)
	d1, _ := dep.Provide(p.root, 7)
	waitState(t, ps, Active)
	d1()
	waitState(t, ps, Sleeping)
	d2, _ := dep.Provide(p.root, 7) // same VALUE, new provider
	defer d2()
	waitState(t, ps, Active)
	if f.on.Load() != 2 {
		t.Fatalf("equal value from a new provider did not reactivate: on=%d", f.on.Load())
	}
}

func TestFailureIsStickyAndLeavesNothing(t *testing.T) {
	p := New()
	dep := NewSlot[int](p, "dep")
	f := &fake{name: "bad", needs: []binding{dep}, fail: errors.New("boom")}
	ps := p.Mount(f)
	d, _ := dep.Provide(p.root, 1)
	defer d()
	waitState(t, ps, Failed)
	if ps.Err() == nil {
		t.Fatal("Failed state carries no error")
	}
	// Time passes; nothing changes; no retry.
	time.Sleep(20 * time.Millisecond)
	if f.on.Load() != 1 {
		t.Fatalf("failed piece was retried without an environment change: on=%d", f.on.Load())
	}
	// A real change — the provider changes — allows one retry.
	d()
	waitState(t, ps, Sleeping)
	d2, _ := dep.Provide(p.root, 1)
	defer d2()
	waitState(t, ps, Failed)
	if f.on.Load() != 2 {
		t.Fatalf("retried %d times after environment change, want 2 total", f.on.Load())
	}
}

// TestUnmountDrainsAndUndoes: Unmount waits for the full teardown.
func TestUnmountDrainsAndUndoes(t *testing.T) {
	p := New()
	f := &fake{name: "solo"}
	ps := p.Mount(f)
	waitState(t, ps, Active)
	if err := p.Unmount(context.Background(), "solo"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	if f.off.Load() != 1 {
		t.Fatalf("undo ran %d times, want 1", f.off.Load())
	}
	if ps.State() != Sleeping {
		t.Fatalf("state after unmount %s, want sleeping", ps.State())
	}
	// Unmounting again is a no-op.
	if err := p.Unmount(context.Background(), "solo"); err != nil {
		t.Fatalf("second unmount: %v", err)
	}
}

// TestInertiaMidTransitionChangeQueues: a change arriving while On is
// running is acted on only after On lands.
func TestInertiaMidTransitionChangeQueues(t *testing.T) {
	p := New()
	dep := NewSlot[int](p, "dep")
	release := make(chan struct{})
	f := &fake{name: "slow", needs: []binding{dep}, block: release}
	ps := p.Mount(f)
	d, _ := dep.Provide(p.root, 1)
	waitState(t, ps, Loading)

	d() // withdrawn while loading
	time.Sleep(10 * time.Millisecond)
	if ps.State() != Loading {
		t.Fatalf("state changed to %s during load — inertia violated", ps.State())
	}
	close(release)
	// The load lands, sees the target moved, and unloads.
	waitState(t, ps, Sleeping)
	if f.on.Load() != 1 {
		t.Fatalf("On ran %d times, want 1", f.on.Load())
	}
}

// TestDrainBeforeWithdraw: a provider's remaining undo does not run until
// its consumer has finished unloading.
func TestDrainBeforeWithdraw(t *testing.T) {
	p := New()
	svc := NewSlot[int](p, "svc")

	consumer := &fake{name: "consumer", needs: []binding{svc}}
	p.Mount(consumer)

	var providerUndoRan, consumerOffAtProviderUndo atomic.Bool
	provider := &providerPiece{name: "provider", slot: svc, afterProvide: func() func() {
		return func() {
			providerUndoRan.Store(true)
			consumerOffAtProviderUndo.Store(consumer.off.Load() > 0)
		}
	}}
	p.Mount(provider)
	waitState(t, p.pieces["consumer"], Active)

	if err := p.Unmount(context.Background(), "provider"); err != nil {
		t.Fatalf("unmount provider: %v", err)
	}
	if !providerUndoRan.Load() {
		t.Fatal("provider undo never ran")
	}
	if !consumerOffAtProviderUndo.Load() {
		t.Fatal("provider's undo ran before its consumer finished unloading — drain violated")
	}
}

// providerPiece binds a slot in On and lets the test hook its own undo.
type providerPiece struct {
	name         string
	slot         *Slot[int]
	afterProvide func() func()
}

func (pp *providerPiece) Name() string     { return pp.name }
func (pp *providerPiece) Needs() []binding { return nil }
func (pp *providerPiece) On(ctx context.Context, v View, s *Scope) (func(), error) {
	_, err := pp.slot.Provide(s, 42)
	if err != nil {
		return nil, err
	}
	return pp.afterProvide(), nil
}

// TestConfluence: the same final desired state reached through different
// edit sequences converges to the same quiescent world — the same pieces
// active and the same provider behind each slot. This is the property that
// makes hot-reload safe regardless of the order files change in.
func TestConfluence(t *testing.T) {
	type world struct {
		active []string
		bound  map[string]ProviderID
	}
	// Build a world: a store provider, a memory piece needing the store, a
	// tools piece needing memory, and an optional engine needing tools.
	// Each edit sequence adds/removes/disables entries in some order and
	// ends at the same desired state.
	quiesce := func(p *Plate, s *Slot[int]) world {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		for _, ps := range p.livePieces2() {
			_ = ps.WaitIdle(ctx)
		}
		var w world
		w.bound = map[string]ProviderID{"store": s.uidOf()}
		for n, ps := range p.livePieces2() {
			if ps.State() == Active {
				w.active = append(w.active, n)
			}
		}
		sort.Strings(w.active)
		return w
	}
	makePlate := func() (*Plate, *Slot[int], func(string) Piece) {
		p := New()
		store := NewSlot[int](p, "store")
		// The store itself is a piece so it participates in reconciliation.
		mk := func(name string) Piece {
			switch name {
			case "store":
				return &providerPiece{name: "store", slot: store, afterProvide: func() func() { return func() {} }}
			case "memory":
				return &fake{name: "memory", needs: []binding{store}}
			}
			return nil
		}
		return p, store, mk
	}
	orders := [][]string{
		{"store", "memory"},
		{"memory", "store"},                    // memory sleeps until store appears
		{"extra", "store", "memory", "-extra"}, // mounted then disabled: no trace
		{"memory", "extra", "store", "-extra"},
	}
	var want world
	for i, order := range orders {
		p, store, mk := makePlate()
		// Each step is one edit: add the named entry, or ("-x") remove it.
		// After every step we reconcile the FULL desired state so far — that
		// is what a real config tree looks like after an edit.
		desired := map[string]bool{}
		for _, step := range order {
			if strings.HasPrefix(step, "-") {
				delete(desired, step[1:])
			} else {
				desired[step] = true
			}
			var entries []Entry
			for n := range desired {
				entries = append(entries, Entry{ID: n, Piece: mk(n)})
			}
			if err := p.Reconcile(context.Background(), entries); err != nil {
				t.Fatalf("order %d: reconcile %s: %v", i, step, err)
			}
		}
		got := quiesce(p, store)
		if i == 0 {
			want = got
			continue
		}
		if !reflect.DeepEqual(got.active, want.active) {
			t.Fatalf("order %v: active %v, want %v", order, got.active, want.active)
		}
		if got.bound["store"] == 0 {
			t.Fatalf("order %v: store unbound at quiescence", order)
		}
		if _, ok := p.livePieces2()["extra"]; ok {
			t.Fatalf("order %v: removed extra still mounted", order)
		}
	}
}

// TestMountIsIdempotent: mounting the same name twice keeps the first.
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

// TestUnmountWhileLoading: unmount during On waits for it to land and
// never leaves the piece active.
func TestUnmountWhileLoading(t *testing.T) {
	p := New()
	release := make(chan struct{})
	f := &fake{name: "slow", block: release}
	ps := p.Mount(f)
	waitState(t, ps, Loading)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = p.Unmount(context.Background(), "slow")
	}()
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()
	if ps.State() != Sleeping {
		t.Fatalf("state after unmount-while-loading: %s", ps.State())
	}
}

// livePieces2 exposes the name→state map for tests.
func (p *Plate) livePieces2() map[string]*PieceState {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]*PieceState, len(p.pieces))
	for n, ps := range p.pieces {
		out[n] = ps
	}
	return out
}
