package domain

// GoalPlan is the authoritative, revisioned plan for one goal execution.
type GoalPlan struct {
	ExecutionID string         `json:"execution_id"`
	Revision    int            `json:"revision"`
	Steps       []GoalPlanStep `json:"steps"`
}

// GoalPlanStep records dependencies and acceptance criteria alongside its lifecycle.
type GoalPlanStep struct {
	ID                 string   `json:"id"`
	Task               string   `json:"task"`
	DependsOn          []string `json:"depends_on"`
	AcceptanceCriteria []string `json:"acceptance_criteria"`
	Status             string   `json:"status"`
	Agent              string   `json:"agent,omitempty"`
	ExecutionID        string   `json:"execution_id,omitempty"`
}

// GoalPlanEvent carries the latest plan and the step changed by a lifecycle event.
type GoalPlanEvent struct {
	Plan   GoalPlan `json:"plan"`
	StepID string   `json:"step_id,omitempty"`
}
