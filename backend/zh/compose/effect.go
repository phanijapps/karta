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
	// bindings are the slot provisions this scope made, paired with their
	// undo entries so withdraw can run exactly those, before anything else.
	bindings []slotBinding
}

// slotBinding is one provision and the accumulator entry that undoes it.
type slotBinding struct {
	slot  Binding
	entry *undoEntry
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
	_, d := s.effect(func(e *undoEntry) (undo func(), after func(*undoEntry)) {
		u, a := do()
		return u, func(*undoEntry) {
			if a != nil {
				a()
			}
		}
	})
	return d
}

// effect is Effect with the accumulator entry exposed: the after hook
// receives the entry, so a caller that must treat one entry specially (a
// slot provision) can pair with it before anything else runs.
func (s *Scope) effect(do func(e *undoEntry) (undo func(), after func(*undoEntry))) (*undoEntry, Disposer) {
	p := s.plate
	p.mu.Lock()
	if !s.live.Load() {
		p.mu.Unlock()
		return nil, func() {}
	}
	e := &undoEntry{}
	undo, after := do(e)
	e.undo = undo
	s.mu.Lock()
	s.undo = append(s.undo, e)
	s.mu.Unlock()
	p.mu.Unlock()
	if after != nil {
		after(e)
	}

	var once sync.Once
	d := func() {
		once.Do(func() {
			s.remove(e)
			e.run()
		})
	}
	return e, d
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

// binds records that this scope bound slot b through entry e; called
// from Slot.Provide.
func (s *Scope) binds(b Binding, e *undoEntry) {
	s.mu.Lock()
	s.bindings = append(s.bindings, slotBinding{slot: b, entry: e})
	s.mu.Unlock()
}

// provides returns the slots this scope bound, in order.
func (s *Scope) provides() []Binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Binding, 0, len(s.bindings))
	for _, b := range s.bindings {
		out = append(out, b.slot)
	}
	return out
}

// run fires the entry's undo exactly once.
func (e *undoEntry) run() {
	e.once.Do(func() {
		if e.undo != nil {
			e.undo()
		}
	})
}

// withdraw runs ONLY the slot provisions this scope made, newest first,
// and takes them off the accumulator. It is step one of a provider's
// teardown: dependents see the loss at once and begin their own unloading,
// while every other effect this scope registered stays in place until
// close. Nothing else is undone here.
func (s *Scope) withdraw() {
	s.mu.Lock()
	entries := make([]*undoEntry, 0, len(s.bindings))
	for _, b := range s.bindings {
		entries = append(entries, b.entry)
	}
	s.bindings = nil
	s.mu.Unlock()
	for i := len(entries) - 1; i >= 0; i-- {
		entries[i].run()
	}
}

// close marks the scope dead and runs every remaining effect's undo
// newest-first — outside every lock, in reverse order. The live flip and
// the take happen under the plate lock so an Effect racing with close is
// either refused or undone, never lost in between.
func (s *Scope) close() {
	p := s.plate
	p.mu.Lock()
	s.live.Store(false)
	s.mu.Lock()
	mine := s.undo
	s.undo = nil
	s.mu.Unlock()
	p.mu.Unlock()
	for i := len(mine) - 1; i >= 0; i-- {
		mine[i].run()
	}
}

// Alive reports whether the scope still accepts effects. False once close
// or withdraw has begun: the piece that owns it is unloading.
func (s *Scope) Alive() bool { return s.live.Load() }

// Root returns the plate's root scope: the one that outlives every piece.
// For callers that are not a piece (wiring, tests) and need to register a
// reversible mutation or hold a provisional slot binding. Pieces must use
// the scope their On receives, never this.
func (p *Plate) Root() *Scope { return p.root }
