// The timeline: the harness's record of what happened, one append-only
// event per step, published on domain.EventBus. The envelope and the
// generic payloads come from the donor's domain/event.go by reference;
// the engine-only payload fields arrive with the engine shard (05).

package domain

import (
	"time"
)

// TimelineEventKind enumerates the kinds of events in the Timeline Tree.
// Every agent step, delegation, tool call, hook decision, and compaction
// pass emits one; the set here and the contract's event schema must stay
// aligned (contracts/openapi.yaml).
type TimelineEventKind string

const (
	EventAgentStep        TimelineEventKind = "agent_step"
	EventAlayaToolInvoked TimelineEventKind = "alaya_tool_invoked"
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
	//
	// The envelope carries the payloads the harness's own kinds need.
	// The engine's kinds (hook, compaction, telemetry, goal plan/progress,
	// evidence review, steering, intent analysis) add their payload
	// fields here when the engine shard (05) adds their emitters — a
	// contract grows by reference, one emitter at a time.
	// SessionState carries metadata for the post_*/follow_granted kinds:
	// post ID, feed, actor and cited post — never a private feed's body.
	// AlayaToolInvoked carries one alaya tool invocation's observability
	// record (tool, outcome, affected ids, host provenance).
	AlayaToolInvoked *AlayaToolInvokedPayload `json:"alaya_tool_invoked,omitempty"`
	// IntentAnalysis carries the pre-execution analysis outcome
	// (exactly one of analyzed/bypassed/failed).
}

// AlayaToolInvokedPayload details one alaya tool call. Publication is
// best-effort; a failed publication never fails the tool call.
type AlayaToolInvokedPayload struct {
	Tool        string            `json:"tool"`
	Outcome     string            `json:"outcome"` // "success" | "error"
	ErrorCode   string            `json:"error_code,omitempty"`
	AffectedIDs []string          `json:"affected_ids"`
	Provenance  *MemoryProvenance `json:"provenance,omitempty"`
}
