package domain

// GoalProgress is a bounded attributed view of provisional work, not truth.
type GoalProgress struct {
	AttemptID   string                  `json:"attempt_id,omitempty"`
	ExecutionID string                  `json:"execution_id"`
	Revision    int                     `json:"revision"`
	Findings    []ProvisionalFinding    `json:"findings"`
	Unresolved  []UnresolvedRequirement `json:"unresolved"`
	Truncated   bool                    `json:"truncated,omitempty"`
}

// ProvisionalFinding is a post-hook-approved delegation summary.
type ProvisionalFinding struct {
	ExecutionID string `json:"execution_id"`
	Agent       string `json:"agent"`
	Summary     string `json:"summary"`
	Status      string `json:"status"`
	Ref         string `json:"ref,omitempty"`
}

// UnresolvedRequirement is an acceptance criterion not factually verified.
type UnresolvedRequirement struct {
	StepID       string   `json:"step_id"`
	Criterion    string   `json:"criterion"`
	Status       string   `json:"status"`
	EvidenceRefs []string `json:"evidence_refs,omitempty"`
}
