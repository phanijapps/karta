// Piece types: the brick shape, the lifecycle states, and the per-piece
// record the plate keeps. The state machine that drives them is piece.go.
//
// States: Sleeping → Loading → Active → Unloading → Sleeping, plus Failed.
//
// Three properties make the machine safe, each mapping to code below:
//
//   - Inertia: a piece runs at most one transition at a time. A change that
//     arrives mid-transition is picked up when the transition lands (it
//     re-checks the target), never raced.
//   - Committed view: on activation a piece snapshots the provider ids it
//     activated against and reads those bindings for its whole life — its
//     own teardown included — even if a replacement lands mid-flight.
//   - Drain before withdraw: a piece stops counting as a provider the
//     moment it begins unloading (its slot bindings are withdrawn as the
//     FIRST step, so dependents see the loss immediately), and its remaining
//     undos run only after every dependent has finished unloading.
//
// Failure is sticky: a piece whose On errored reports Failed and is not
// retried until its target changes (a real change in the environment).

package compose

import (
	"context"
	"errors"
	"sync"
)

// State is a piece's lifecycle state.
type State int

const (
	// Sleeping is mounted, waiting for its declared slots to be provided.
	Sleeping State = iota
	// Loading is the state while On is running.
	Loading
	// Active is the state once On has succeeded; its effects are live.
	Active
	// Unloading is the state while its effects are being withdrawn.
	Unloading
	// Failed is the state once On has errored; Err holds why. Not retried until the target moves.
	Failed
)

// String names the state for diagnostics and tests.
func (s State) String() string {
	switch s {
	case Sleeping:
		return "sleeping"
	case Loading:
		return "loading"
	case Active:
		return "active"
	case Unloading:
		return "unloading"
	case Failed:
		return "failed"
	}
	return "unknown"
}

// Piece is the three-part brick shape. Every capability mounted on the
// plate implements exactly this; the plate runs the lifecycle.
type Piece interface {
	// Name identifies the piece on the plate (unique per mount).
	Name() string
	// Needs lists the slots this piece waits for. It activates only once
	// every one is provided, and deactivates when any is withdrawn.
	Needs() []Binding
	// On turns the piece on. It reads its dependencies through view (the
	// committed bindings it activated against) and registers everything it
	// installs through scope so the plate can undo it. The returned undo
	// covers anything that is not a plate effect (a stopped goroutine, a
	// closed listener); it may be nil. A non-nil error fails the load:
	// every effect already registered is undone and the piece reports Failed.
	On(ctx context.Context, view View, scope *Scope) (undo func(), err error)
}

// View is a piece's committed read of the world: the bindings it activated
// against, frozen at activation and stable for its whole life — teardown
// included, which is the moment it matters most. Use the typed Value[T]
// helper to read a slot's value; a piece never type-asserts.
type View interface {
	// Get returns the provider identity bound to s at activation.
	// ok is false only for a slot that is not in the piece's Needs.
	Get(s Binding) (uid ProviderID, ok bool)
}

// committedBinding is one slot's resolved provider in a piece's view:
// its identity and the value frozen at activation.
type committedBinding struct {
	uid   ProviderID
	value any
}

// PieceState is the plate's record of one mounted piece: lifecycle, scope,
// view, and whether a transition goroutine is in flight.
type PieceState struct {
	plate *Plate
	spec  Piece

	mu        sync.Mutex
	state     State
	err       error
	scope     *Scope
	own       func() // the piece's non-effect undo, run after the scope's
	committed map[Binding]committedBinding
	target    targetDigest
	targetSet bool         // whether target has ever been computed
	failedAt  targetDigest // the target at which the last failure happened
	landedAt  targetDigest // the target when the last transition landed
	inflight  bool
	retired   bool               // unmounted: no new transition may start
	cancel    context.CancelFunc // ends the piece's ctx at teardown

	// settled is closed and replaced whenever a transition lands, so
	// Waiters wake without polling.
	settled chan struct{}
}

// ErrNotSatisfied is returned by Wait when the piece is Sleeping (its
// needs are not all provided at the time of the call).
var ErrNotSatisfied = errors.New("compose: piece needs not satisfied")

// Mount registers a piece on the plate. The piece begins Sleeping and
// activates reactively as its needs are provided. Mounting a name that is
// already mounted returns the existing state unchanged.
func (p *Plate) Mount(spec Piece) *PieceState {
	p.mu.Lock()
	if ps, ok := p.pieces[spec.Name()]; ok {
		p.mu.Unlock()
		return ps
	}
	ps := &PieceState{plate: p, spec: spec, settled: make(chan struct{})}
	p.pieces[spec.Name()] = ps
	p.mu.Unlock()
	ps.refresh()
	return ps
}

// Unmount removes a piece from the plate, unloading it first if active.
// Blocks until the piece has fully torn down — its effects undone, its
// ctx cancelled, its own() run — not merely until no transition is in
// flight: a retired piece whose load landed Active has its unload chained
// from landed(), and "idle" alone could return before that chain ran.
func (p *Plate) Unmount(ctx context.Context, name string) error {
	p.mu.Lock()
	ps, ok := p.pieces[name]
	if ok {
		delete(p.pieces, name)
	}
	p.mu.Unlock()
	if !ok {
		return nil
	}
	ps.retire()
	return ps.WaitTornDown(ctx)
}

// WaitTornDown blocks until the piece is retired and no longer Active or
// Loading — i.e. nothing of it is left live — or ctx ends.
func (ps *PieceState) WaitTornDown(ctx context.Context) error {
	for {
		ps.mu.Lock()
		retired, st, ch := ps.retired, ps.state, ps.settled
		ps.mu.Unlock()
		if retired && st != Active && st != Loading && st != Unloading {
			return nil
		}
		if !retired {
			// Not an unmount target; idle is the only meaningful wait.
			return ps.WaitIdle(ctx)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ch:
		}
	}
}

// declares reports whether the piece waits on slot b.
func (ps *PieceState) declares(b Binding) bool {
	for _, n := range ps.spec.Needs() {
		if n == b {
			return true
		}
	}
	return false
}

// State returns the piece's current lifecycle state.
func (ps *PieceState) State() State {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return ps.state
}

// Err returns the load error when State is Failed.
func (ps *PieceState) Err() error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return ps.err
}

// pieceView is the committed view handed to On. It reads through the slot
// itself but only for a provider the piece activated against, so a value
// replaced mid-life is never observed through the view.
type pieceView struct {
	p         *Plate
	committed map[Binding]committedBinding
}

func (v *pieceView) Get(b Binding) (ProviderID, bool) {
	c, ok := v.committed[b]
	return c.uid, ok
}

// Value reads slot s's current value, for a piece that holds it in view.
// The generic keeps the piece's read typed.
// Value reads slot s through the committed view: the value frozen at
// activation and the provider that supplied it. It never consults the
// live slot, so a provider that withdrew mid-teardown cannot make the
// piece's own teardown read a replacement it never activated against.
func Value[T any](v View, s *Slot[T]) (T, ProviderID, bool) {
	pv, ok := v.(*pieceView)
	if !ok {
		var zero T
		return zero, 0, false
	}
	c, ok := pv.committed[s]
	if !ok {
		var zero T
		return zero, 0, false
	}
	val, ok := c.value.(T)
	if !ok {
		var zero T
		return zero, 0, false
	}
	return val, c.uid, true
}
