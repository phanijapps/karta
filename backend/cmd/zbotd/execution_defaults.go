package main

import (
	"zbot/backend/internal/config"
	"zbot/backend/internal/domain"
)

// executionDefaults keeps retrieval bounded without applying legacy daemon time
// limits to model or agent work. Per-run overrides are applied by the wrapper.
func executionDefaults(cfg config.ExecutionConfig) domain.GoalExecutionBudget {
	return domain.GoalExecutionBudget{SlowObservationMS: cfg.SlowObservationMS, RetrievalTimeoutMS: cfg.RetrievalTimeoutMS,
		RetrievalAttemptsPerHost: cfg.RetrievalAttemptsPerHost, MaxModelCalls: cfg.MaxModelCalls}
}
