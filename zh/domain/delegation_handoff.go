// Copied by reference from the donor's domain/delegation_handoff.go — the memory
// contract: what shards/memory and zh/eventbus name, and what those names
// reference. Nothing here is copied ahead of a caller.

package domain

type DelegationHandoffStep struct {
	Task     string `json:"task"`
	Required bool   `json:"required"`
}

type DelegationHandoffArtifact struct {
	Path        string `json:"path"`
	Description string `json:"description,omitempty"`
	State       string `json:"state"`
}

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

type DelegationHandoffResponse struct {
	Summary string `json:"summary"`
	Ref     string `json:"ref,omitempty"`
}

// DelegationHandoffStep is advice, not executable input or authorization.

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
