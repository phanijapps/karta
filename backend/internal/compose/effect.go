// Effect tracking: the one primitive every context mutation passes through.
//
// An effect pairs a mutation with the function that undoes it. The scope
// holds the undo (not the caller), so cleanup is structural: a scope's
// teardown runs its effects' undos newest-first, and a disposer fires at
// most once. This file owns that primitive; piece.go owns who registers.
//
// A scope is passed EXPLICITLY to the code that registers against it. There
// is no ambient "current scope": pieces load concurrently, and an implicit
// one would attribute one piece's effects to another (the quiescence fuzz
// test found exactly that). Explicit is also simpler to read.

package compose

import (
	"sync"
	"sync/atomic"
)

// Disposer withdraws exactly one effect. Safe from any goroutine; it fires
// at most once — later calls are no-ops. The once-guard is what lets a
// half-finished load be abandoned without double-undoing.
type Disposer func()

// undoEntry is one inverse on a scope's accumulator. The disposer holds the
// entry's address, so removal is a pointer comparison — no closure tricks.
type undoEntry struct {
	undo func()
	once sync.Once // fires the undo at most once, whoever gets there first
}

// Scope is one owner of effects: a piece's lifetime. Effects registered on
// it are undone by close, newest first, and nothing else — every other
// scope's effects stay intact. The scope also records which slots it binds,
// so the plate knows who provides what when it drains dependents.
//
// A Scope is created through Plate.Scope and handed to a piece's On. Code
// outside a piece (tests, wiring) may use the plate's root scope, which
// outlives every piece.
type Scope struct {
	plate *Plate
	live  atomic.Bool // false once close began; refuses new effects
	mu    sync.Mutex
	undo  []*undoEntry
	bound []binding // slots this scope currently binds
}

// Scope opens a new ownership scope on the plate.
func (p *Plate) Scope() *Scope { s := &Scope{plate: p}; s.live.Store(true); return s }

// Effect performs a reversible mutation on this scope and returns its
// disposer.
//
// do applies the mutation and returns the function that reverts it (nil
// when there is nothing to undo). do runs under the plate lock so effects
// apply in a well-defined order; do must NOT call back into the plate —
// return an after hook for work that must run once the lock is released
// (notifying consumers), and the plate runs it. The returned undo also
// runs outside the lock.
//
// A closed scope refuses the registration: do never runs and the
// disposer is a no-op — a piece that is already unloading must not
// install anything new.
func (s *Scope) Effect(do func() (undo, after func())) Disposer {
	p := s.plate
	p.mu.Lock()
	if !s.live.Load() {
		p.mu.Unlock()
		return func() {}
	}
	undo, after := do()
	e := &undoEntry{undo: undo}
	s.mu.Lock()
	s.undo = append(s.undo, e)
	s.mu.Unlock()
	p.mu.Unlock()
	if after != nil {
		after()
	}

	var once sync.Once
	return func() {
		once.Do(func() {
			s.remove(e)
			e.run()
		})
	}
}

// Effect registers a reversible mutation on the plate's root scope, for
// callers that are not a piece (wiring, tests). Pieces use the scope their
// On receives.
func (p *Plate) Effect(do func() (undo, after func())) Disposer {
	return p.root.Effect(do)
}

// remove takes one entry off the scope's accumulator; it has either fired
// on its own or the scope is closing.
func (s *Scope) remove(e *undoEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, x := range s.undo {
		if x == e {
			s.undo = append(s.undo[:i], s.undo[i+1:]...)
			return
		}
	}
}

// binds records that this scope bound slot b; called from Slot.Provide.
func (s *Scope) binds(b binding) {
	s.mu.Lock()
	s.bound = append(s.bound, b)
	s.mu.Unlock()
}

// provides returns the slots this scope bound, in order.
func (s *Scope) provides() []binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]binding(nil), s.bound...)
}

// run fires the entry's undo exactly once.
func (e *undoEntry) run() {
	e.once.Do(func() {
		if e.undo != nil {
			e.undo()
		}
	})
}

// close marks the scope dead, takes its effects, and runs their undos
// newest-first — outside every lock, in reverse order.
func (s *Scope) close() {
	s.live.Store(false)
	s.mu.Lock()
	mine := s.undo
	s.undo = nil
	s.mu.Unlock()
	for i := len(mine) - 1; i >= 0; i-- {
		mine[i].run()
	}
}
