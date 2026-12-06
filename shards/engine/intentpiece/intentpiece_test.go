package intentpiece

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
	"zbot/zh/domain"

	einoengine "zbot/shard/engine/eino"
	"zbot/shard/engine/intent"
	"zbot/shard/engine/memtest"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
	"zbot/zh/compose"
	"zbot/zh/eventbus"
)

func waitState(t *testing.T, ps *compose.PieceState, want compose.State) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for ps.State() != want {
		if time.Now().After(deadline) {
			t.Fatalf("intent piece: state %s, want %s (err %v)", ps.State(), want, ps.Err())
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// world is a plate with the three provider slots and the intent piece.
type world struct {
	t     *testing.T
	p     *compose.Plate
	slots Slots
	out   *compose.Slot[*intent.Wrapper]
	ps    *compose.PieceState

	configures atomic.Int32
	undos      atomic.Int32
	failWith   error
	seen       chan Live
}

func newWorld(t *testing.T) *world {
	t.Helper()
	p := compose.New()
	w := &world{t: t, p: p, seen: make(chan Live, 4)}
	w.slots = Slots{
		Registry: compose.NewSlot[*registry.Registry](p),
		Memory:   compose.NewSlot[domain.MemoryStore](p),
		Engine:   compose.NewSlot[*einoengine.Adapter](p),
	}
	w.out = compose.NewSlot[*intent.Wrapper](p)
	w.ps = p.Mount(&Piece[struct{}]{
		Slots: w.slots,
		Slot:  w.out,
		Configure: func(live Live, _ Deps[struct{}]) (*intent.Wrapper, func(), error) {
			w.configures.Add(1)
			if w.failWith != nil {
				return nil, nil, w.failWith
			}
			w.seen <- live
			return &intent.Wrapper{Engine: live.Engine}, func() { w.undos.Add(1) }, nil
		},
	})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = p.Unmount(ctx, "intent")
	})
	return w
}

func TestSleepsUntilEveryNeedIsLive(t *testing.T) {
	w := newWorld(t)
	reg := registry.New()
	d1, _ := w.slots.Registry.Provide(w.p.Root(), reg)
	time.Sleep(20 * time.Millisecond)
	if w.configures.Load() != 0 {
		t.Fatal("Configure ran before every need was live")
	}
	if st := w.ps.State(); st != compose.Sleeping {
		t.Fatalf("state %s with two needs missing, want sleeping", st)
	}
	mem, _ := memtest.New()
	d2, _ := w.slots.Memory.Provide(w.p.Root(), mem)
	time.Sleep(20 * time.Millisecond)
	if w.configures.Load() != 0 {
		t.Fatal("Configure ran with the engine still missing")
	}
	db, _ := store.Open(t.TempDir() + "/db")
	eng := einoengine.New(nil, db, eventbus.New(), standInProvider{}, reg.Snapshot)
	d3, _ := w.slots.Engine.Provide(w.p.Root(), eng)

	waitState(t, w.ps, compose.Active)
	if w.configures.Load() != 1 {
		t.Fatalf("Configure ran %d times, want 1", w.configures.Load())
	}
	live := <-w.seen
	if live.Registry != reg || live.Memory != mem || live.Engine != eng {
		t.Fatal("Configure did not receive the live providers through the view")
	}
	if got, _, ok := w.out.Get(); !ok || got.Engine != eng {
		t.Fatal("wrapper not published, or not bound to the live engine")
	}
	d1()
	d2()
	d3()
}

func TestReformsWhenAProviderIsReplaced(t *testing.T) {
	w := newWorld(t)
	ds := w.provideEach()
	waitState(t, w.ps, compose.Active)
	<-w.seen // the first activation

	// Withdraw the registry: the wrapper loses a need, unloads (its undo
	// runs), and the output slot goes empty.
	ds.Registry()
	waitState(t, w.ps, compose.Sleeping)
	if w.undos.Load() != 1 {
		t.Fatalf("undo ran %d times after a need was withdrawn, want 1", w.undos.Load())
	}
	if _, _, ok := w.out.Get(); ok {
		t.Fatal("output slot still bound after a need was withdrawn")
	}

	// A NEW registry provider: the wrapper re-forms against it.
	reg2 := registry.New()
	d, err := w.slots.Registry.Provide(w.p.Root(), reg2)
	if err != nil {
		t.Fatal(err)
	}
	waitState(t, w.ps, compose.Active)
	if w.configures.Load() != 2 {
		t.Fatalf("Configure ran %d times, want 2 (re-formed)", w.configures.Load())
	}
	if live := <-w.seen; live.Registry != reg2 {
		t.Fatal("re-formed wrapper did not bind the replacement provider")
	}
	d()
}

// provideEach binds the three slots and returns their disposers by name.
func (w *world) provideEach() (d struct{ Registry, Memory, Engine func() }) {
	reg := registry.New()
	mem, _ := memtest.New()
	db, _ := store.Open(w.t.TempDir() + "/db")
	eng := einoengine.New(nil, db, eventbus.New(), standInProvider{}, reg.Snapshot)
	d.Registry, _ = w.slots.Registry.Provide(w.p.Root(), reg)
	d.Memory, _ = w.slots.Memory.Provide(w.p.Root(), mem)
	d.Engine, _ = w.slots.Engine.Provide(w.p.Root(), eng)
	w.t.Cleanup(func() { _ = db.Close(); _ = mem.Close() })
	return d
}

func TestFailedConfigureLeavesNothing(t *testing.T) {
	w := newWorld(t)
	w.failWith = errors.New("recipe refused")
	ds := w.provideEach()
	defer func() { ds.Registry(); ds.Memory(); ds.Engine() }()
	waitState(t, w.ps, compose.Failed)
	if !errors.Is(w.ps.Err(), w.failWith) {
		t.Fatalf("err = %v", w.ps.Err())
	}
	if _, _, ok := w.out.Get(); ok {
		t.Fatal("a failed Configure published a wrapper")
	}
}

func TestUnmountRunsTheRecipesUndo(t *testing.T) {
	w := newWorld(t)
	_ = w.provideEach()
	waitState(t, w.ps, compose.Active)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := w.p.Unmount(ctx, "intent"); err != nil {
		t.Fatal(err)
	}
	if w.undos.Load() != 1 {
		t.Fatalf("recipe undo ran %d times on unmount, want 1", w.undos.Load())
	}
	if _, _, ok := w.out.Get(); ok {
		t.Fatal("output slot still bound after unmount")
	}
}

// standInProvider offers the builtins' names without importing the tools
// shard (rule 6.2): the piece under test composes whatever it is handed.
type standInProvider struct{}

func (standInProvider) Tools() []domain.Tool {
	return []domain.Tool{standInTool{"clock.now"}, standInTool{"echo"}}
}

type standInTool struct{ name string }

func (t standInTool) Def() domain.Def                                { return domain.Def{Name: t.name} }
func (t standInTool) Exec(_ context.Context, _ string) domain.Result { return domain.Result{} }
