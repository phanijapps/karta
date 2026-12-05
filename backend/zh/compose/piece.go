// Piece lifecycle: the inertial state machine each mounted piece runs.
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
)

// targetDigest is the ordered provider ids of a piece's needs. A changed
// provider — even with an equal value — changes the digest, because
// provider ids are never reused.
type targetDigest []ProviderID

func (t targetDigest) satisfied() bool {
	for _, u := range t {
		if u == 0 {
			return false
		}
	}
	return true
}

func (t targetDigest) equal(o targetDigest) bool {
	if len(t) != len(o) {
		return false
	}
	for i := range t {
		if t[i] != o[i] {
			return false
		}
	}
	return true
}

func (ps *PieceState) computeTarget() targetDigest {
	needs := ps.spec.Needs()
	t := make(targetDigest, len(needs))
	for i, b := range needs {
		t[i] = b.uidOf()
	}
	return t
}

// refresh re-evaluates the piece against the world and schedules the
// transition its state and target call for, unless one is already running
// (inertia: the running transition re-checks the target when it lands).
func (ps *PieceState) refresh() {
	ps.mu.Lock()
	t := ps.computeTarget()
	if ps.targetSet && t.equal(ps.target) {
		ps.mu.Unlock()
		return
	}
	ps.target, ps.targetSet = t, true
	ps.mu.Unlock()
	ps.schedule()
}

// schedule starts the transition the current state and target require.
// The caller must not hold ps.mu.
// schedule starts the transition the current state and target require,
// unless one is already running (inertia: the running transition
// re-checks the target when it lands). The caller must not hold ps.mu.
func (ps *PieceState) schedule() {
	ps.mu.Lock()
	start := ps.startLocked()
	ps.mu.Unlock()
	if start != nil {
		go start()
	}
}

// startLocked is the dispatch: given the current state and target it
// selects and CLAIMS the next transition, setting state and inflight
// before returning the function to run. The caller holds ps.mu. Claiming
// under the lock is what makes inflight never falsely false between two
// chained transitions (the reviewer's P2: a provider's drain could
// otherwise observe a consumer as idle in the gap between load landing
// and its chained unload being scheduled). Returns nil when nothing runs.
//
// A retired (unmounted) piece may only ever unload.
func (ps *PieceState) startLocked() func() {
	if ps.inflight {
		return nil
	}
	if ps.retired {
		if ps.state == Active {
			ps.state, ps.inflight = Unloading, true
			return ps.unload
		}
		return nil
	}
	want := ps.target.satisfied()
	switch ps.state {
	case Sleeping:
		if want {
			ps.state, ps.inflight = Loading, true
			return ps.load
		}
	case Failed:
		// Sticky: only a target that differs from the one we failed at
		// retries — a real change in the environment, not a timer. A target
		// that became unsatisfied clears the failure: the piece is simply
		// dormant again and will load when its needs return.
		if !want {
			if !ps.target.equal(ps.failedAt) {
				ps.err = nil
				ps.state = Sleeping
			}
		} else if !ps.target.equal(ps.failedAt) {
			ps.state, ps.inflight = Loading, true
			return ps.load
		}
	case Active:
		if !want || !ps.committedMatches(ps.target) {
			ps.state, ps.inflight = Unloading, true
			return ps.unload
		}
	case Unloading, Loading:
		// in flight; it re-checks the target on landing
	}
	return nil
}

// committedMatches reports whether the committed view still equals t.
func (ps *PieceState) committedMatches(t targetDigest) bool {
	needs := ps.spec.Needs()
	if len(ps.committed) != len(needs) || len(t) != len(needs) {
		return false
	}
	for i, b := range needs {
		if ps.committed[b].uid != t[i] {
			return false
		}
	}
	return true
}

// landed marks the transition finished, wakes waiters, and — under the
// same lock hold — claims the next transition if the target moved while
// this one ran (inertia's chaining). Claiming under the hold means
// inflight is never false between chained transitions, so a provider's
// drain sees this piece idle only when it truly has nothing more to do.
//
// A retired piece always re-enters dispatch: if its load landed Active,
// startLocked runs the real unload (so its effects are undone, its ctx
// cancelled and its own() called). Parking it as Sleeping here leaked
// exactly those — the reviewer's P1.
func (ps *PieceState) landed() {
	ps.mu.Lock()
	ps.inflight = false
	close(ps.settled)
	ps.settled = make(chan struct{})
	moved := ps.retired || !ps.target.equal(ps.landedAt)
	ps.landedAt = ps.target
	var start func()
	if moved {
		start = ps.startLocked()
	}
	ps.mu.Unlock()
	if start != nil {
		go start()
	}
}

// load runs On under a fresh scope, commits the view on success, fails
// cleanly on error, and chains if the target moved while loading.
func (ps *PieceState) load() {
	ps.mu.Lock()
	t0 := ps.target
	scope := ps.plate.Scope()
	committed := make(map[Binding]committedBinding, len(t0))
	for i, b := range ps.spec.Needs() {
		var frozen any
		if sn, ok := b.(snapshottable); ok {
			frozen = sn.snapshot()
		}
		committed[b] = committedBinding{uid: t0[i], value: frozen}
	}
	ps.scope = scope
	view := &pieceView{p: ps.plate, committed: committed}
	ps.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background()) // ctx-ok: goroutine-worker top (the piece load); this ctx IS the piece's lifetime and is canceled at unload
	own, err := ps.spec.On(ctx, view, scope)

	ps.mu.Lock()
	if err != nil {
		ps.err = err
		ps.failedAt = t0
		ps.state = Failed
		ps.scope = nil
		cancel()
		ps.mu.Unlock()
		scope.close() // undoes whatever On registered before failing
		ps.landed()
		return
	}
	ps.err = nil
	ps.own = own
	ps.cancel = cancel
	ps.committed = committed
	ps.state = Active
	ps.mu.Unlock()
	ps.landed()
}

// unload is the one teardown path. Order matters and is the drain rule:
//  1. withdraw this piece's slot bindings first (dependents now see the
//     loss and begin their own teardown while we wait);
//  2. wait until every dependent has finished unloading;
//  3. run the scope's remaining undos newest-first, then the piece's own.
func (ps *PieceState) unload() {
	ps.mu.Lock()
	scope, own, cancel := ps.scope, ps.own, ps.cancel
	ps.scope, ps.own, ps.cancel = nil, nil, nil
	ps.mu.Unlock()

	// What this piece provides, read before its bindings are withdrawn:
	// these are the slots whose consumers must drain before we undo more.
	var provided []Binding
	if scope != nil {
		provided = scope.provides()
	}

	if cancel != nil {
		cancel() // the piece's ctx ends before its undos run
	}
	// Step 1 — withdraw ONLY the slot bindings. Dependents see the loss at
	// once and begin their own unloading. Every other effect this piece
	// registered (a store it opened, a listener it bound) is still live.
	if scope != nil {
		scope.withdraw()
	}
	// Step 2 — wait for every dependent to finish unloading, while those
	// other effects are still in place to serve the teardown they read.
	ps.plate.drain(ps, provided) // ctx-ok: drain is a teardown barrier, never a request ctx
	// Step 3 — now undo everything else, newest first, then the piece's own.
	if scope != nil {
		scope.close()
	}
	if own != nil {
		own()
	}

	ps.mu.Lock()
	ps.committed = nil
	// Land as Sleeping; if needs came back while unloading, landed() sees a
	// target that differs from what this transition was for and chains a
	// load. Either way there is no gap with inflight false.
	ps.state = Sleeping
	ps.mu.Unlock()
	ps.landed()
}

// retire marks the piece removed from the plate so no new transition
// starts; the current one, if any, lands into Sleeping.
func (ps *PieceState) retire() {
	ps.mu.Lock()
	ps.retired = true
	ps.mu.Unlock()
	ps.schedule()
}

// Wait blocks until the piece is Active or Failed, or ctx ends. A piece
// that is Sleeping returns ErrNotSatisfied immediately: nothing is in
// flight to wait for.
func (ps *PieceState) Wait(ctx context.Context) error {
	for {
		ps.mu.Lock()
		st, err, ch := ps.state, ps.err, ps.settled
		ps.mu.Unlock()
		switch st {
		case Active:
			return nil
		case Failed:
			return err
		case Sleeping:
			return ErrNotSatisfied
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ch:
		}
	}
}

// WaitIdle blocks until no transition is in flight, or ctx ends.
func (ps *PieceState) WaitIdle(ctx context.Context) error {
	for {
		ps.mu.Lock()
		inflight, ch := ps.inflight, ps.settled
		ps.mu.Unlock()
		if !inflight {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ch:
		}
	}
}
