// // The identity of a ward-scoped read, captured before the read is
// dispatched so a result can be re-authorized against the ward it came from.

package domain

// WardSourceIdentity is host-only provenance for one ward incarnation and
// policy snapshot. It is not a model-facing claim or a user credential.
type WardSourceIdentity struct {
	Ward, Token, Policy string
	Epoch               uint64
}
