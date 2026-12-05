package compose

// ProviderID identifies one provision of a slot. It is fresh per
// registration and never reused, which is what makes "the provider
// changed" detectable by comparing ids alone. Zero means unbound.
type ProviderID uint64

// Binding is the type-erased view of a slot: what a piece lists in Needs
// and what the plate notifies. Slot[T] implements it; *Slot[T] values go
// straight into a Needs slice.
type Binding interface {
	uidOf() ProviderID
	name() string
}
