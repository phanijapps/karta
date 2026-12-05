// Copied by reference from the donor's domain/ward_source.go — the memory
// contract: what shards/memory and zh/eventbus name, and what those names
// reference. Nothing here is copied ahead of a caller.

package domain

type WardSourceIdentity struct {
	Ward, Token, Policy string
	Epoch               uint64
}
