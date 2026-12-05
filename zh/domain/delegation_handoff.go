// // The delegation handoff vocabulary a delegate tool returns:
// what the child did, what it produced, and what the orchestrator may read.

package domain

// DelegationResult separates the answer from trusted handoff metadata.
// BodyBytes is the length of the free-text prefix of the rendered result.
type DelegationResult struct {
	BodyBytes    int
	Status       string
	Outcome      string
	Receipts     string
	Advisory     string
	Summary      string
	Model        *string
	FinishReason string
	ModelSource  string
	ModelReason  string
	NextSteps    []DelegationHandoffStep
	Artifacts    []DelegationHandoffArtifact
	Completion   *DelegationPayload
	FinalizePlan func(bool) `json:"-"` // host-only: settle plan after handoff approval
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

// DelegationPayload details a sub-agent delegation.
type DelegationPayload struct {
	ChildAgent     string `json:"child_agent"`
	ChildSessionID string `json:"child_session_id,omitempty"`
	Task           string `json:"task"`
	// ExecutionID, tokens, duration and status ride the completed
	// event (the started one carries the execution id only).
	ExecutionID string             `json:"execution_id,omitempty"`
	CallID      string             `json:"call_id,omitempty"`
	TokensIn    int64              `json:"tokens_in,omitempty"`
	TokensOut   int64              `json:"tokens_out,omitempty"`
	DurationMS  int64              `json:"duration_ms,omitempty"`
	Status      string             `json:"status,omitempty"`
	Handoff     *DelegationHandoff `json:"handoff,omitempty"`
}
