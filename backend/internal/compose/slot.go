// Typed slots: the named sockets pieces ask for by name.
//
// A Slot[T] is one typed socket. What sits behind it can change: a value
// is provided under a fresh ProviderID, and consumers compare provider
// identity, never value equality — a Binding re-provided by a different
// provider counts as a change even when the new value equals the old one.
// Providing is itself a reversible effect, so withdrawing a Binding is
// tracked and notified like any other mutation.

package compose

import (
	"errors"
	"sync"
)

// ProviderID identifies one provision of a slot. It is fresh per
// registration and never reused, which is what makes "the provider
// changed" detectable by comparing ids alone. Zero means unbound.
type ProviderID uint64

// ErrSlotTaken is returned when a second provider tries to bind a slot
// that already has one. The original Binding and both providers' scopes
// are left untouched.
var ErrSlotTaken = errors.New("compose: slot already provided")

// ErrScopeClosed is returned when a provision is attempted on a scope that
// has begun closing. The piece that owns it is unloading and must not
// install anything new; reporting it beats a silent no-op binding.
var ErrScopeClosed = errors.New("compose: scope is closed")

// Slot is a typed socket holding at most one Binding at a time. Create
// slots through NewSlot so consumers can declare them and the plate can
// notify those consumers when the Binding changes.
type Slot[T any] struct {
	plate *Plate
	label string
	mu    sync.Mutex
	value T
	uid   ProviderID
}

// NewSlot declares a typed socket on the plate. It is a package-level
// function rather than a method because Go methods cannot have their own
// type parameters. The name is for diagnostics and the plate's reports.
func NewSlot[T any](p *Plate, name string) *Slot[T] {
	// The slot needs the plate only to notify consumers; it is not
	// registered in a plate-wide list (pieces reference it in Needs).
	return &Slot[T]{plate: p, label: name}
}

// Provide binds v to the slot under a fresh provider id, registered on
// scope, and returns the disposer that withdraws it. It fails with
// ErrSlotTaken — leaving the existing Binding intact and registering
// nothing — when the slot is already bound. Both providing and withdrawing
// notify the consumers that declare this slot.
func (s *Slot[T]) Provide(scope *Scope, v T) (Disposer, error) {
	if !scope.live.Load() {
		return nil, ErrScopeClosed
	}
	var taken bool
	// do receives the accumulator entry and returns (undo, after); after
	// receives the same entry so the provision can be paired with it.
	entry, d := scope.effect(func(e *undoEntry) (func(), func(*undoEntry)) {
		// Runs under the plate lock: the check and the bind are atomic.
		s.mu.Lock()
		if s.uid != 0 {
			s.mu.Unlock()
			taken = true
			return nil, nil
		}
		s.plate.nextUID++
		s.uid = ProviderID(s.plate.nextUID)
		s.value = v
		s.mu.Unlock()
		undo := func() {
			s.mu.Lock()
			var zero T
			s.value, s.uid = zero, 0
			s.mu.Unlock()
			s.plate.notifySlot(s)
		}
		after := func(e *undoEntry) {
			// Pair the provision with its accumulator entry: withdraw runs
			// this undo first, before any other effect the scope registered.
			scope.binds(s, e)
			s.plate.notifySlot(s)
		}
		return undo, after
	})
	_ = entry
	if taken {
		return nil, ErrSlotTaken
	}
	return d, nil
}

// Get returns the current Binding and the provider that installed it.
func (s *Slot[T]) Get() (v T, uid ProviderID, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, s.uid, s.uid != 0
}

// uidOf reports the current provider id; zero means unbound. Part of the
// plate's type-erased view of a slot (the Binding interface).
func (s *Slot[T]) uidOf() ProviderID {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.uid
}

// snapshottable is implemented by Slot[T]: the plate uses it at
// activation to freeze the value a consumer activated against, under the
// slot's own lock, so the consumer can read that value through its
// committed view for its whole life — teardown included.
type snapshottable interface {
	snapshot() any
}

// snapshot returns the current value boxed, or nil when unbound.
func (s *Slot[T]) snapshot() any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uid == 0 {
		return nil
	}
	return s.value
}

// Binding is the type-erased view the plate keeps of every declared slot,
// so it can notify consumers and compute target digests without knowing T.
type Binding interface {
	uidOf() ProviderID
	name() string
}

func (s *Slot[T]) name() string { return s.label }
