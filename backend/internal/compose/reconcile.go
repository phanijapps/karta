// Reconciliation: making live pieces match a desired entry list, with no
// load order and a confluent endpoint.
//
// The switchboard. Desired state is a list of entries (identity, piece,
// enabled). Reconcile diffs it against what is mounted and applies the
// least disruptive action per entry: mount, unmount, or leave alone.
// Entries whose needs are not yet provided simply sleep — dependencies
// constrain ACTIVATION, never loading — so there is no topological order
// to compute and no "wrong order" to get wrong.
//
// Confluence (that the quiescent state depends only on the final desired
// state, not on the edit sequence that reached it) is not implemented; it
// is a property the tests prove over this code.

package compose

import "context"

// Entry is one row of desired state: a piece should be mounted (or not).
type Entry struct {
	// ID is the stable identity of the entry and the piece's name.
	ID string
	// Piece is the piece to mount. Nil with Disabled means "not mounted".
	Piece Piece
	// Disabled unmounts the piece when true.
	Disabled bool
}

// Reconcile makes the live set match want. It mounts entries not yet
// mounted and not disabled, and unmounts mounted pieces that are absent
// from want or disabled. A piece whose name is in want but whose Piece is
// nil and not disabled is a caller bug and is treated as disabled.
//
// Reconcile returns once every transition it started has landed, or ctx
// ends. Activation itself is reactive: a mounted piece whose needs are
// unprovided sleeps, and that is a landed state.
func (p *Plate) Reconcile(ctx context.Context, want []Entry) error {
	wantByID := make(map[string]Entry, len(want))
	for _, e := range want {
		wantByID[e.ID] = e
	}

	// Snapshot the mounted set, then act outside the lock.
	p.mu.Lock()
	mounted := make(map[string]*PieceState, len(p.pieces))
	for n, ps := range p.pieces {
		mounted[n] = ps
	}
	p.mu.Unlock()

	var pending []*PieceState
	for _, e := range want {
		if e.Disabled || e.Piece == nil {
			continue
		}
		if e.Piece.Name() != e.ID {
			// The piece's name is its identity on the plate; an entry whose
			// ID disagrees is a caller bug we refuse silently in release
			// builds and loudly in tests via TestEntryIDMustMatchName.
			continue
		}
		if _, ok := mounted[e.ID]; ok {
			continue
		}
		pending = append(pending, p.Mount(e.Piece))
	}

	for n, ps := range mounted {
		e, ok := wantByID[n]
		if !ok || e.Disabled {
			if err := p.Unmount(ctx, n); err != nil {
				return err
			}
			_ = ps
		}
	}

	for _, ps := range pending {
		if err := ps.WaitIdle(ctx); err != nil {
			return err
		}
	}
	return nil
}

// drain waits until every piece that declares a slot this piece provides
// is no longer Active or Loading against it. It is the "provider outlives
// consumer" rule made into a barrier: a provider's undos run only after
// its consumers have finished unloading.
//
// The caller has already withdrawn the provider's bindings (that is what
// made the dependents start unloading), so this only waits.
func (p *Plate) drain(provider *PieceState, provided []Binding) {
	if len(provided) == 0 {
		return
	}
	for _, ps := range p.livePieces() {
		if ps == provider {
			continue
		}
		if ps.dependsOnAny(provided) {
			// ctx-ok: goroutine-worker top (unload); a request ctx here would let a provider tear down under a live consumer.
			_ = ps.WaitIdle(context.Background())
		}
	}
}

// dependsOnAny reports whether the piece declares any of slots.
func (ps *PieceState) dependsOnAny(slots []Binding) bool {
	for _, n := range ps.spec.Needs() {
		for _, s := range slots {
			if n == s {
				return true
			}
		}
	}
	return false
}
