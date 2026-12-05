package domain

import (
	"context"
	"time"
)

// AgentEngine abstracts the underlying orchestration framework (CloudWeGo
// Eino by default; Google ADK Go, a custom ReAct loop, or any future Go
// framework behind the same seam). Implementations live in
// internal/engine/<name>/ and are selected by configuration; nothing outside
// an engine package may import the framework directly (see backend/AGENTS.md).
type AgentEngine interface {
	// Name identifies the engine (e.g. "eino").
	Name() string
	// RunGoal starts an autonomous run toward req.Goal, streaming every step
	// as TimelineEvents on the returned channel until the run completes or
	// ctx is cancelled.
	RunGoal(ctx context.Context, req GoalRequest) (<-chan TimelineEvent, error)
	// Resume continues a waiting session with user input, streaming events
	// like RunGoal.
	Resume(ctx context.Context, sessionID string, input UserInput) (<-chan TimelineEvent, error)
	// Cancel stops a session's active run.
	Cancel(ctx context.Context, sessionID string) error
	// IsLive reports whether the engine has a live run for the session —
	// the ONE independent truth about liveness. The durable execution row
	// is opened optimistically ('running') before a run starts and can be
	// left that way by any failure before the engine owns the run; readers
	// that matter (the roster's run flag, deletion's busy check) reconcile
	// the row against this before trusting it.
	IsLive(sessionID string) bool
	// Steer queues a user message for the session's active run; it is
	// injected as a user turn before the next model call. Returns the
	// queue depth. Safe when no run is active (the next run picks it up).
	Steer(ctx context.Context, sessionID string, text string) (int, error)
}

// GoalRequest starts a goal run.
type GoalRequest struct {
	// SessionID optionally names the session; the daemon assigns one when empty.
	SessionID string `json:"session_id,omitempty"`
	// Goal is the objective for the autonomous run.
	Goal string `json:"goal"`
	// Agent optionally selects a registry agent; the default agent is used when empty.
	Agent string `json:"agent,omitempty"`
	// Model optionally names the qualified provider/model ("provider/model-id").
	Model string `json:"model,omitempty"`
	// Context carries prior conversation messages into the run, when resuming
	// history client-side.
	Context []Message `json:"context,omitempty"`
	// MaxSteps optionally bounds this run's model calls (advisory: 0 =
	// the engine default; values above the engine's hard cap clamp to
	// it). The intent middleware sets it from the analysis complexity.
	MaxSteps int `json:"max_steps,omitempty"`
	// SystemPrompt overrides the ROOT run's system prompt. json:"-":
	// it is daemon-only wiring (the intent middleware's composed
	// prompt) — never client input, never contract-visible.
	SystemPrompt string `json:"-"`
	// Skills names the provisioned skills the analysis recommended for
	// this run — the ones the engine's `skill` tool offers on the ADK
	// spine (progressive injection, engine-adk-spine D3). json:"-" for
	// the same reason as SystemPrompt; empty = every provisioned skill.
	Skills []string `json:"-"`
	// PlanSteps are validated advisory steps from intent analysis; the host owns lifecycle.
	PlanSteps           []IntentPlanStep      `json:"-"`
	ModelAssignments    []IntentModelProposal `json:"-"`
	ModelSource         string                `json:"-"`
	ModelReason         string                `json:"-"`
	ProviderFingerprint string                `json:"-"` // internal binding across analysis and invocation
	BoundModelTier      string                `json:"-"` // observed locality before analysis
	FreezeAgentModel    bool                  `json:"-"` // pin presence was resolved before analysis
	LocalOnly           bool                  `json:"-"`
	Budget              GoalExecutionBudget   `json:"budget,omitempty"`
	// Research continuation state is daemon-owned and cannot be supplied by API clients.
	ResearchContinuation     bool                   `json:"-"`
	ResearchIntentOwner      bool                   `json:"-"`
	ResearchOriginalGoal     string                 `json:"-"`
	ResearchOriginalAnalysis *IntentAnalysisPayload `json:"-"`
	// Deadline is set by the daemon before analysis and cannot be supplied by clients.
	Deadline time.Time `json:"-"`
}

// UserInput is a user turn delivered to a waiting session.
type UserInput struct {
	Text string `json:"text"`
}
