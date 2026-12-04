// The Plate: one per daemon. It owns the accumulator of reversible
// effects, the set of declared slots, and the pieces mounted on it.
//
// Locking rule, in one place: p.mu guards the accumulator (undo), the
// current scope, the slot list and the uid counter. Piece state has its
// own per-piece lock (see piece.go). Caller code — do and undo — never
// runs under p.mu except do in Effect, which must be atomic with its
// registration; undos run outside every plate lock because they call
// back into the plate.

package compose

import "sync"

// Plate is the socket plate. Create one with New.
type Plate struct {
	mu      sync.Mutex
	root    *Scope    // outlives every piece; for wiring and tests
	nextUID uint64    // provider ids, never reused
	slots   []binding // every declared slot, type-erased
	pieces  map[string]*PieceState
}

// New returns an empty plate.
func New() *Plate {
	p := &Plate{pieces: map[string]*PieceState{}}
	p.root = p.Scope()
	return p
}

// addSlot records a declared slot.
func (p *Plate) addSlot(b binding) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.slots = append(p.slots, b)
}

// notifySlot re-evaluates every piece that declares s against the new
// binding. Runs outside p.mu (callers may already hold it, so we take it
// only to copy the piece list).
func (p *Plate) notifySlot(s binding) {
	p.mu.Lock()
	pieces := make([]*PieceState, 0, len(p.pieces))
	for _, ps := range p.pieces {
		pieces = append(pieces, ps)
	}
	p.mu.Unlock()
	for _, ps := range pieces {
		if ps.declares(s) {
			ps.refresh()
		}
	}
}

// livePieces returns a snapshot of the mounted pieces.
func (p *Plate) livePieces() []*PieceState {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]*PieceState, 0, len(p.pieces))
	for _, ps := range p.pieces {
		out = append(out, ps)
	}
	return out
}
