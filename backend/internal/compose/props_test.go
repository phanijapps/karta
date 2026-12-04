package compose

import (
	"context"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The guarantee tests: each one is a theorem from the composition-runtime
// design turned into a property that runs under -race.

// TestRecoveryExactness: unloading one piece leaves every other piece's
// state exactly as if the unloaded one had never been mounted.
func TestRecoveryExactness(t *testing.T) {
	newWorld := func() (*Plate, *Slot[int]) {
		p := New()
		svc := NewSlot[int](p, "svc")
		consumer := &fake{name: "consumer", needs: []Binding{svc}}
		bystander := &fake{name: "bystander"}
		p.Mount(consumer)
		p.Mount(bystander)
		return p, svc
	}

	// World A: provider mounted, then unmounted.
	pA, svcA := newWorld()
	provA := &providerPiece{name: "provider", slot: svcA, afterProvide: func() func() { return func() {} }}
	pA.Mount(provA)
	waitState(t, pA.pieces["consumer"], Active)
	if err := pA.Unmount(context.Background(), "provider"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	waitState(t, pA.pieces["consumer"], Sleeping)

	// World B: provider never mounted.
	pB, svcB := newWorld()
	idleCtx, idleCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer idleCancel()
	for _, ps := range pA.livePieces2() {
		_ = ps.WaitIdle(idleCtx)
	}
	for _, ps := range pB.livePieces2() {
		_ = ps.WaitIdle(idleCtx)
	}

	// The two worlds must agree on every surviving piece and on the slot.
	if _, _, bound := svcA.Get(); bound {
		t.Fatal("slot still bound after provider unmount")
	}
	if _, _, bound := svcB.Get(); bound {
		t.Fatal("slot bound in a world with no provider")
	}
	stA, stB := pA.livePieces2(), pB.livePieces2()
	for _, n := range []string{"consumer", "bystander"} {
		if stA[n].State() != stB[n].State() {
			t.Fatalf("%s: state after unmount is %s, but %s in a world that never had the provider",
				n, stA[n].State(), stB[n].State())
		}
	}
	// And the consumer must be loadable again by a fresh provider — nothing
	// the departed provider left behind is in the way.
	d, err := svcA.Provide(pA.root, 99)
	if err != nil {
		t.Fatalf("fresh provide after recovery: %v", err)
	}
	defer d()
	waitState(t, pA.pieces["consumer"], Active)
}

// TestCommittedViewStableDuringTeardown: a consumer unloading because its
// provider left still reads the binding it activated against while its own
// teardown runs — never a replacement that landed mid-flight.
func TestCommittedViewStableDuringTeardown(t *testing.T) {
	p := New()
	svc := NewSlot[int](p, "svc")

	var sawAtTeardown, sawValueAtTeardown atomic.Int64
	var teardownStarted = make(chan struct{})
	c := &committedConsumer{slot: svc, teardownStarted: teardownStarted, release: make(chan struct{}), saw: &sawAtTeardown, sawValue: &sawValueAtTeardown}
	p.Mount(c)

	d1, _ := svc.Provide(p.root, 1)
	waitState(t, p.pieces["committed"], Active)

	// Withdraw: the consumer starts unloading and blocks in its teardown.
	go func() { d1() }()
	<-teardownStarted

	// A replacement provider lands while the consumer is still tearing down.
	d2, err := svc.Provide(p.root, 2)
	if err != nil {
		t.Fatalf("replacement provide: %v", err)
	}
	defer d2()
	c.release <- struct{}{}
	// Inertia: the unload lands, sees the new provider, and chains into a
	// reload — the consumer is Active again against provider 2.
	waitState(t, p.pieces["committed"], Active)
	if got := sawAtTeardown.Load(); got != 1 {
		t.Fatalf("teardown read provider %d through the committed view; a committed view is frozen at activation and must report the activated-against provider (1), never the replacement (2)", got)
	}
	if got := sawValueAtTeardown.Load(); got != 1 {
		t.Fatalf("teardown read value %d through the committed view; it must read the frozen activated-against value (1), not the replacement's (2) nor not-ok", got)
	}
	if c.activatedWith.Load() != 2 {
		t.Fatalf("re-activated against provider %d, want 2", c.activatedWith.Load())
	}
}

// committedConsumer records what its teardown reads through its view.
type committedConsumer struct {
	slot            *Slot[int]
	teardownStarted chan struct{}
	release         chan struct{}
	saw             *atomic.Int64 // the uid read through the view at teardown
	sawValue        *atomic.Int64 // the VALUE read through the view at teardown
	activatedWith   atomic.Int64  // the provider uid the latest On saw
	first           sync.Once     // only the first teardown blocks and reports
}

func (c *committedConsumer) Name() string     { return "committed" }
func (c *committedConsumer) Needs() []Binding { return []Binding{c.slot} }

func (c *committedConsumer) On(ctx context.Context, v View, s *Scope) (func(), error) {
	if uid, ok := v.Get(c.slot); ok {
		c.activatedWith.Store(int64(uid))
	}
	return func() {
		c.first.Do(func() {
			close(c.teardownStarted)
			<-c.release
			// Read through the committed view DURING teardown. A committed
			// view is frozen at activation: it reports the provider this
			// activation ran against (1) and the VALUE it bound (1), never
			// the replacement (2) that landed mid-flight — even though the
			// live slot now holds 2. That stability is the property.
			uid, ok := v.Get(c.slot)
			if !ok {
				c.saw.Store(-1)
			} else {
				c.saw.Store(int64(uid))
			}
			if val, _, ok := Value(v, c.slot); ok {
				c.sawValue.Store(int64(val))
			} else {
				c.sawValue.Store(-1)
			}
		})
	}, nil
}

// TestQuiescence: fuzzed mount/unmount/provide/withdraw sequences over an
// acyclic dependency graph always settle — no piece stuck mid-transition.
func TestQuiescence(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for round := 0; round < 40; round++ {
		p := New()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		a := NewSlot[int](p, "a")
		b := NewSlot[int](p, "b")
		// Graph: a → consumerA → consumerAB ← b  (acyclic)
		consumerA := &fake{name: "consumerA", needs: []Binding{a}}
		consumerAB := &fake{name: "consumerAB", needs: []Binding{a, b}}
		p.Mount(consumerA)
		p.Mount(consumerAB)

		var disposers []Disposer
		for step := 0; step < 30; step++ {
			switch rng.Intn(4) {
			case 0, 1:
				// Providing an already-bound slot is rejected (nil disposer);
				// the fuzzer hits that often, which is the point.
				slot := a
				if rng.Intn(2) == 1 {
					slot = b
				}
				if d, err := slot.Provide(p.root, rng.Int()); err == nil {
					disposers = append(disposers, d)
				}
			case 2:
				if n := len(disposers); n > 0 {
					i := rng.Intn(n)
					disposers[i]()
					disposers = append(disposers[:i], disposers[i+1:]...)
				}
			case 3:
				p.Mount(&providerPiece{name: pick(rng, []string{"pa", "pb"}), slot: pick(rng, []*Slot[int]{a, b}), afterProvide: func() func() { return func() {} }})
			}
		}
		for _, d := range disposers {
			d()
		}
		for _, ps := range p.livePieces2() {
			if err := ps.WaitIdle(ctx); err != nil {
				t.Fatalf("round %d: piece %s stuck in %s: %v", round, ps.spec.Name(), ps.State(), err)
			}
		}
		cancel()
	}
}

func pick[T any](rng *rand.Rand, xs []T) T { return xs[rng.Intn(len(xs))] }
