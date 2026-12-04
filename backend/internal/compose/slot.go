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
	s := &Slot[T]{plate: p, label: name}
	p.addSlot(s)
	return s
}

// Provide binds v to the slot under a fresh provider id, registered on
// scope, and returns the disposer that withdraws it. It fails with
// ErrSlotTaken — leaving the existing Binding intact and registering
// nothing — when the slot is already bound. Both providing and withdrawing
// notify the consumers that declare this slot.
func (s *Slot[T]) Provide(scope *Scope, v T) (Disposer, error) {
	var taken bool
	d := scope.Effect(func() (undo, after func()) {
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
		scope.binds(s)
		return func() {
			s.mu.Lock()
			var zero T
			s.value, s.uid = zero, 0
			s.mu.Unlock()
			s.plate.notifySlot(s)
		}, func() { s.plate.notifySlot(s) }
	})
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

// Binding is the type-erased view the plate keeps of every declared slot,
// so it can notify consumers and compute target digests without knowing T.
type Binding interface {
	uidOf() ProviderID
	name() string
}

func (s *Slot[T]) name() string { return s.label }
