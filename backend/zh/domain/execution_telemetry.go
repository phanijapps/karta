package domain

import "time"

// ExecutionTelemetry describes one execution at a phase boundary. Missing
// measurements remain absent instead of being reported as zero.
type ExecutionTelemetry struct {
	Phase             string           `json:"phase"`
	ObservedAt        time.Time        `json:"observed_at"`
	PhaseStartedAt    *time.Time       `json:"phase_started_at,omitempty"`
	ElapsedMS         *int64           `json:"elapsed_ms,omitempty"`
	PhaseElapsedMS    *int64           `json:"phase_elapsed_ms,omitempty"`
	PhaseDurationsMS  map[string]int64 `json:"phase_durations_ms,omitempty"`
	Model             string           `json:"model,omitempty"`
	ModelSource       string           `json:"model_source,omitempty"`
	ModelReason       string           `json:"model_reason,omitempty"`
	UsageStatus       string           `json:"usage_status"`
	TerminationReason string           `json:"termination_reason,omitempty"`
	TokensIn          *int64           `json:"tokens_in,omitempty"`
	TokensOut         *int64           `json:"tokens_out,omitempty"`
	BudgetMS          *int64           `json:"budget_ms,omitempty"`
	BudgetRemainingMS *int64           `json:"budget_remaining_ms,omitempty"`
}
