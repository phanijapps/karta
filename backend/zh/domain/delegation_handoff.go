package domain

// DelegationHandoff is the approved, compact receipt returned to a parent.
type DelegationHandoff struct {
	Status         string                      `json:"status"`
	Outcome        string                      `json:"outcome"`
	Model          *string                     `json:"model"`
	FinishReason   string                      `json:"finish_reason,omitempty"`
	ModelSource    string                      `json:"model_source,omitempty"`
	ModelReason    string                      `json:"model_reason,omitempty"`
	Response       DelegationHandoffResponse   `json:"response"`
	NextSteps      []DelegationHandoffStep     `json:"next_steps"`
	Artifacts      []DelegationHandoffArtifact `json:"artifacts"`
	SharedFeedRefs []string                    `json:"shared_feed_refs,omitempty"`
	Advisory       string                      `json:"advisory,omitempty"`
	OmittedDetail  bool                        `json:"omitted_detail,omitempty"`
}

// DelegationHandoffResponse refers to a local, execution-scoped result.
type DelegationHandoffResponse struct {
	Summary string `json:"summary"`
	Ref     string `json:"ref,omitempty"`
}

// DelegationHandoffStep is advice, not executable input or authorization.
type DelegationHandoffStep struct {
	Task     string `json:"task"`
	Required bool   `json:"required"`
}

// DelegationHandoffArtifact is a host check, not a claim of authorship.
type DelegationHandoffArtifact struct {
	Path        string `json:"path"`
	Description string `json:"description,omitempty"`
	State       string `json:"state"`
}
