package domain

// EvidenceReview describes an independent, unverified relevance assessment.
type EvidenceReview struct {
	Status      string `json:"status"`
	Model       string `json:"model,omitempty"`
	UsageStatus string `json:"usage_status"`
	TokensIn    *int64 `json:"tokens_in,omitempty"`
	TokensOut   *int64 `json:"tokens_out,omitempty"`
	DurationMS  *int64 `json:"duration_ms,omitempty"`
}
