package domain

import (
	"fmt"
	"time"
)

// SourceReuseTTL bounds reuse of an approved retrieved source across calls.
const SourceReuseTTL = 30 * time.Second

// GoalExecutionBudget holds validated limits in milliseconds and counts.
// Zero means unspecified at an override boundary.
type GoalExecutionBudget struct {
	GoalTimeoutMS            int `json:"goal_timeout_ms,omitempty"`
	ChildTimeoutMS           int `json:"child_timeout_ms,omitempty"`
	ModelTimeoutMS           int `json:"model_timeout_ms,omitempty"`
	SlowObservationMS        int `json:"-"`
	RetrievalTimeoutMS       int `json:"retrieval_timeout_ms,omitempty"`
	RetrievalAttemptsPerHost int `json:"retrieval_attempts_per_host,omitempty"`
	MaxModelCalls            int `json:"max_model_calls,omitempty"`
}

// Validate rejects out-of-contract values; zero is an unspecified override.
func (b GoalExecutionBudget) Validate() error {
	for _, field := range []struct {
		name       string
		value, max int
	}{
		{"goal_timeout_ms", b.GoalTimeoutMS, 86_400_000}, {"child_timeout_ms", b.ChildTimeoutMS, 86_400_000},
		{"model_timeout_ms", b.ModelTimeoutMS, 3_600_000}, {"retrieval_timeout_ms", b.RetrievalTimeoutMS, 3_600_000}, {"retrieval_attempts_per_host", b.RetrievalAttemptsPerHost, 10},
		{"max_model_calls", b.MaxModelCalls, 1000},
	} {
		if field.value < 0 || field.value > field.max {
			return fmt.Errorf("invalid %s", field.name)
		}
	}
	return nil
}

// Override applies only explicitly provided positive values.
func (b GoalExecutionBudget) Override(override GoalExecutionBudget) GoalExecutionBudget {
	if override.GoalTimeoutMS > 0 {
		b.GoalTimeoutMS = override.GoalTimeoutMS
	}
	if override.ChildTimeoutMS > 0 {
		b.ChildTimeoutMS = override.ChildTimeoutMS
	}
	if override.ModelTimeoutMS > 0 {
		b.ModelTimeoutMS = override.ModelTimeoutMS
	}
	if override.RetrievalTimeoutMS > 0 {
		b.RetrievalTimeoutMS = override.RetrievalTimeoutMS
	}
	if override.RetrievalAttemptsPerHost > 0 {
		b.RetrievalAttemptsPerHost = override.RetrievalAttemptsPerHost
	}
	if override.MaxModelCalls > 0 {
		b.MaxModelCalls = override.MaxModelCalls
	}
	return b
}
