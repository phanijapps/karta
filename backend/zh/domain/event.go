package domain

import "time"

// TimelineEventKind enumerates the kinds of events in the Timeline Tree.
// Every agent step, delegation, tool call, hook decision, and compaction
// pass emits one; the set here and the contract's event schema must stay
// aligned (contracts/openapi.yaml).
type TimelineEventKind string

const (
	// EventSession — session lifecycle transitions (started, waiting, ...).
	EventSession TimelineEventKind = "session"
	// EventAgentStep — one agent reasoning/writing step.
	EventAgentStep TimelineEventKind = "agent_step"
	// EventDelegation — a delegated child's steps, surfaced in the
	// parent's live stream (the durable rows keep the original kinds
	// under the child's execution, attributed by agent).
	EventDelegation TimelineEventKind = "delegation"
	// EventDelegationQueued records a child waiting for a scheduling slot.
	EventDelegationQueued TimelineEventKind = "delegation_queued"
	// EventDelegationDequeued records a queued call starting or being cancelled.
	EventDelegationDequeued TimelineEventKind = "delegation_dequeued"
	// EventDelegationStarted — a child run began (agent, task,
	// execution). A delegation is a Timeline node.
	EventDelegationStarted TimelineEventKind = "delegation_started"
	// EventDelegationCompleted — the child run ended, with its token
	// usage, duration and status.
	EventDelegationCompleted TimelineEventKind = "delegation_completed"
	// EventToolCall — a tool was invoked (with its outcome).
	EventToolCall TimelineEventKind = "tool_call"
	// EventHookDecision — lifecycle hooks decided allow/block/warn.
	EventHookDecision TimelineEventKind = "hook_decision"
	// EventCompactionTriggered — the context window was compacted.
	EventCompactionTriggered TimelineEventKind = "compaction_triggered"
	// EventExecutionTelemetry reports an attributed execution phase snapshot.
	EventExecutionTelemetry TimelineEventKind = "execution_telemetry"
	// EventGoalProgress reports a bounded snapshot of provisional work.
	EventGoalProgress TimelineEventKind = "goal_progress"
	// EventPlanCreated records a new plan.
	EventPlanCreated TimelineEventKind = "plan_created"
	// EventPlanUpdated records a plan revision.
	EventPlanUpdated TimelineEventKind = "plan_updated"
	// EventPlanStepStarted records a step starting.
	EventPlanStepStarted TimelineEventKind = "plan_step_started"
	// EventPlanStepCompleted records a step completing.
	EventPlanStepCompleted TimelineEventKind = "plan_step_completed"
	// EventPlanStepFailed records a step failing.
	EventPlanStepFailed TimelineEventKind = "plan_step_failed"
	// EventPlanStepCancelled records a step being cancelled.
	EventPlanStepCancelled TimelineEventKind = "plan_step_cancelled"
	// EventAlayaToolInvoked — one alaya tool call (memory_*/knowledge_*),
	// success or failure — every alaya operation is observable.
	EventAlayaToolInvoked TimelineEventKind = "alaya_tool_invoked"

	// EventAnalysisStarted — the intent-analyst's call went out (the
	// trail's first event; the payload rides IntentAnalysis on all four
	// analysis kinds).
	EventAnalysisStarted TimelineEventKind = "analysis_started"
	// EventAnalysisCompleted — the decision landed: the contract + its
	// cost (tokens, ms, attempts). Terminal.
	EventAnalysisCompleted TimelineEventKind = "analysis_completed"
	// EventAnalysisBypassed — the router or the kill-switch skipped
	// analysis (reason in the payload). Terminal.
	EventAnalysisBypassed TimelineEventKind = "analysis_bypassed"
	// EventAnalysisFailed — the decision failed; the run proceeds
	// without it (reason + attempts in the payload). Terminal.
	EventAnalysisFailed TimelineEventKind = "analysis_failed"
	// EventWardEntered — a session entered or switched into an existing
	// ward (hosting is observable; constitution rule 4).
	EventWardEntered TimelineEventKind = "ward_entered"
	// EventWardCreated — a session instantiated a new ward from an
	// archetype and entered it.
	EventWardCreated TimelineEventKind = "ward_created"

	// EventPostCreated — an agent wrote to its own feed. Session-state
	// events carry post ID, feed and actor only, never a private body.
	EventPostCreated TimelineEventKind = "post_created"
	// EventFollowGranted — a feed's owner admitted a follower.
	EventFollowGranted TimelineEventKind = "follow_granted"
	// EventPostReposted — a post was promoted into the shared feed.
	EventPostReposted TimelineEventKind = "post_reposted"
	// EventPostPinned — the orchestrator pinned a shared post.
	EventPostPinned TimelineEventKind = "post_pinned"
	// EventPostClosed — the orchestrator closed a shared post.
	EventPostClosed TimelineEventKind = "post_closed"
	// EventChatDelta — a VOLATILE streamed chat fragment (reasoning or
	// content) during a send; ephemeral typing notification, never
	// persisted to the timeline (the persisted rows are the truth).
	EventChatDelta TimelineEventKind = "chat_delta"
)

// TimelineEvent is a single observable node in the Timeline Tree. Events
// stream to all clients over SSE and persist for recall.
type TimelineEvent struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	// ParentID nests events (a delegation's children reference it); empty at root.
	ParentID string `json:"parent_id,omitempty"`
	// Agent names the ACTING agent: "root", a named root agent, the
	// delegated sub-agent's name, or "intent-analyst". Every frame and
	// durable row carries it.
	Agent string `json:"agent,omitempty"`
	// ExecutionID is the execution the event belongs to (root, analyst,
	// or the delegated child's) — attribution for grouping and cost.
	ExecutionID string            `json:"execution_id,omitempty"`
	Kind        TimelineEventKind `json:"kind"`
	Timestamp   time.Time         `json:"timestamp"`
	// Text is the human-readable description of the step.
	Text string `json:"text,omitempty"`

	// Kind-specific payloads; exactly the one matching Kind is set.
	ToolCall           *ToolCallPayload    `json:"tool_call,omitempty"`
	Delegation         *DelegationPayload  `json:"delegation,omitempty"`
	Hook               *HookDecision       `json:"hook,omitempty"`
	Compaction         *CompactionStats    `json:"compaction,omitempty"`
	ExecutionTelemetry *ExecutionTelemetry `json:"execution_telemetry,omitempty"`
	GoalPlan           *GoalPlanEvent      `json:"goal_plan,omitempty"`
	GoalProgress       *GoalProgress       `json:"goal_progress,omitempty"`
	EvidenceReview     *EvidenceReview     `json:"evidence_review,omitempty"`
	Steering           *SteeringEvent      `json:"steering,omitempty"`
	// SessionState carries metadata for the post_*/follow_granted kinds:
	// post ID, feed, actor and cited post — never a private feed's body.
	SessionState *SessionStatePayload `json:"session_state,omitempty"`
	// AlayaToolInvoked carries one alaya tool invocation's observability
	// record (tool, outcome, affected ids, host provenance).
	AlayaToolInvoked *AlayaToolInvokedPayload `json:"alaya_tool_invoked,omitempty"`
	// IntentAnalysis carries the pre-execution analysis outcome
	// (exactly one of analyzed/bypassed/failed).
	IntentAnalysis *IntentAnalysisPayload `json:"intent_analysis,omitempty"`
	Ward           *WardEventPayload      `json:"ward,omitempty"`
}

// SteeringEvent records one user instruction's submission or lifecycle.
// A queued instruction has not necessarily reached a model.
type SteeringEvent struct {
	SubmissionID string `json:"submission_id"`
	Status       string `json:"status"`
	Text         string `json:"text,omitempty"`
}

// IntentAnalysisPayload details one pre-execution intent analysis. A
// failed analysis is NON-FATAL: the run proceeds without one and
// Reason says why. The cost fields (Model, TokensIn/Out, DurationMS,
// Attempts, Trimmed) are filled on the terminal kinds of an analyzed
// run; the window fields on every analyzed event.
type IntentAnalysisPayload struct {
	Status        IntentAnalysisStatus `json:"status"`
	Reason        string               `json:"reason,omitempty"`
	PrimaryIntent string               `json:"primary_intent,omitempty"`
	Complexity    IntentComplexity     `json:"complexity,omitempty"`
	StepBudget    int                  `json:"step_budget,omitempty"`
	Approach      ExecutionApproach    `json:"approach,omitempty"`
	WardAction    WardAction           `json:"ward_action,omitempty"`
	WardName      string               `json:"ward_name,omitempty"`
	// RecommendedSkills/Agents carry the SANITIZED (provisioned)
	// rosters — the session-state surface renders them (the analysis
	// card's skill chips and the context panel's roster).
	RecommendedSkills []string              `json:"recommended_skills,omitempty"`
	RecommendedAgents []string              `json:"recommended_agents,omitempty"`
	ModelProposals    []IntentModelProposal `json:"model_proposals,omitempty"`
	RecommendedMCPs   []string              `json:"recommended_mcp_tools,omitempty"`
	Dropped           []string              `json:"dropped,omitempty"`
	// The rest of the v1 contract the analyst decided (intent-analysis-
	// detail): what it read into the request, how it plans to proceed,
	// and why.
	HiddenIntents []string `json:"hidden_intents,omitempty"`
	SolutionPath  string   `json:"solution_path,omitempty"`
	Explanation   string   `json:"explanation,omitempty"`
	WardArchetype string   `json:"ward_archetype,omitempty"`
	WardReason    string   `json:"ward_reason,omitempty"`

	// Model is the resolved analysis model as "provider/model".
	Model string `json:"model,omitempty"`
	// Mode is the output mode the analyst used ("text_json" until the
	// provider-mode ladder lands).
	Mode string `json:"mode,omitempty"`
	// ContextWindow + WindowSource: the model-derived limits the decision
	// ran under.
	ContextWindow int                `json:"context_window,omitempty"`
	WindowSource  IntentWindowSource `json:"window_source,omitempty"`
	// TokensIn/Out sum over every attempt; DurationMS covers the whole
	// decision; Attempts counts completions including correction retries.
	TokensIn   int64 `json:"tokens_in,omitempty"`
	TokensOut  int64 `json:"tokens_out,omitempty"`
	DurationMS int64 `json:"duration_ms,omitempty"`
	Attempts   int   `json:"attempts,omitempty"`
	// Trimmed: the one safety valve fired (packet caps shrank to fit
	// window − reserve).
	Trimmed bool `json:"trimmed,omitempty"`
}

// IntentWindowSource says where the analysis model's context window came
// from (the resolution chain: discovered → table → fallback).
type IntentWindowSource string

const (
	// WindowOllama — discovered from the provider (Ollama /api/show).
	WindowOllama IntentWindowSource = "ollama"
	// WindowTable — the built-in or user-editable limits table.
	WindowTable IntentWindowSource = "table"
	// WindowFallback — unknown model, the conservative default.
	WindowFallback IntentWindowSource = "fallback"
)

// WardEventPayload details a ward hosting transition (entered /
// switched / created). Previous names the ward a switch left.
type WardEventPayload struct {
	Ward      string `json:"ward"`
	Archetype string `json:"archetype"`
	Previous  string `json:"previous,omitempty"`
	Digest    string `json:"digest,omitempty"`
}

// SessionStatePayload is the metadata for a session-state mutation. Bodies
// never travel in events; a private feed's content is readable only through
// the feed's visibility rules.
type SessionStatePayload struct {
	PostID string `json:"post_id"`
	Feed   string `json:"feed"`
	Actor  string `json:"actor"`
	Ref    string `json:"ref,omitempty"`
}

// IntentAnalysisStatus is the analysis outcome.
type IntentAnalysisStatus string

const (
	// IntentStatusStarted marks the in-flight call (analysis_started).
	IntentStatusStarted IntentAnalysisStatus = "started"
	// IntentStatusAnalyzed marks a successful analysis.
	IntentStatusAnalyzed IntentAnalysisStatus = "analyzed"
	// IntentStatusBypassed marks a trivial goal (deterministic router).
	IntentStatusBypassed IntentAnalysisStatus = "bypassed"
	// IntentStatusFailed marks a non-fatal analysis failure.
	IntentStatusFailed IntentAnalysisStatus = "failed"
)

// AlayaToolInvokedPayload details one alaya tool call. Publication is
// best-effort; a failed publication never fails the tool call.
type AlayaToolInvokedPayload struct {
	Tool        string            `json:"tool"`
	Outcome     string            `json:"outcome"` // "success" | "error"
	ErrorCode   string            `json:"error_code,omitempty"`
	AffectedIDs []string          `json:"affected_ids"`
	Provenance  *MemoryProvenance `json:"provenance,omitempty"`
}

// ToolCallPayload details one tool invocation.
type ToolCallPayload struct {
	Tool       string         `json:"tool"`
	Input      map[string]any `json:"input,omitempty"`
	Output     string         `json:"output,omitempty"`
	Error      string         `json:"error,omitempty"`
	DurationMS int64          `json:"duration_ms,omitempty"`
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

// AgentRoot names the root run's acting agent on rows and events.
const AgentRoot = "root"
