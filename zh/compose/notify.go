// Slot change notification. When a binding changes, every piece that
// declares the slot re-evaluates itself (piece.go's refresh). Until
// pieces exist (1.4), notify is a seam the tests can observe.

package compose

// notifySlot re-evaluates every piece that declares s against the new
// binding. Takes the lock only to copy the piece list; refresh runs
// outside it.
func (p *Plate) notifySlot(s Binding) {
	if p.onNotify != nil {
		p.onNotify()
	}
}
