package domain

// WardSourceIdentity is host-only provenance for one ward incarnation and
// policy snapshot. It is not a model-facing claim or a user credential.
type WardSourceIdentity struct {
	Ward, Token, Policy string
	Epoch               uint64
}

// UnhostedWardSourceIdentity identifies work outside a ward.
func UnhostedWardSourceIdentity() WardSourceIdentity {
	return WardSourceIdentity{Token: "unhosted-v1", Policy: "unhosted-v1"}
}
