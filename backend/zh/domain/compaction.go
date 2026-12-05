package domain

import "context"

// Compactor encapsulates the context-window compaction algorithm. The
// algorithm lives in internal/compaction/ and operates purely on domain
// types; engines integrate it through a thin middleware adapter and never
// implement compaction policy themselves (see backend/AGENTS.md).
type Compactor interface {
	// ShouldCompact reports whether the current context state warrants
	// compaction (evaluated before each LLM call by engine middleware).
	ShouldCompact(ctx context.Context, state ContextState) bool
	// Compact produces a replacement message slice fitting the budget,
	// with statistics for the CompactionTriggered timeline event.
	Compact(ctx context.Context, messages []Message, budget TokenBudget) ([]Message, CompactionStats, error)
}

// Message is one conversation message, engine-agnostic.
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
	// Tokens is the message's token count when known; 0 when unknown.
	Tokens int `json:"tokens,omitempty"`
	// Provenance says where the content came from, so compaction can keep
	// another agent's post bodies out of the summarizer's input.
	Provenance Provenance `json:"provenance,omitempty"`
	// ID is the stable store row ID, so a summary can cite the message for
	// get_message_by_id. Empty when the bridge could not resolve one.
	ID string `json:"id,omitempty"`
}

// Provenance tags a message's origin.
type Provenance string

const (
	// ProvenanceOwn — the agent's own conversation history (the default).
	ProvenanceOwn Provenance = ""
	// ProvenancePeerPost — another agent's post body that arrived through
	// a feed read. Citable by post ID, never summarized as the agent's own.
	ProvenancePeerPost Provenance = "peer_post"
)

// Role is a message author role.
type Role string

const (
	// RoleSystem — Roles a compaction message can take.
	RoleSystem Role = "system"
	// RoleUser — user-authored message role.
	RoleUser Role = "user"
	// RoleAssistant — model-authored message role.
	RoleAssistant Role = "assistant"
	// RoleTool — tool-result message role.
	RoleTool Role = "tool"
)

// TokenBudget bounds the context window for compaction decisions.
type TokenBudget struct {
	// MaxTotalTokens is the model's context window.
	MaxTotalTokens int `json:"max_total_tokens"`
	// ReserveOutput is the token count reserved for the model's reply.
	ReserveOutput int `json:"reserve_output"`
}

// ContextState is the token accounting snapshot evaluated by ShouldCompact.
type ContextState struct {
	SessionID    string      `json:"session_id"`
	TotalTokens  int         `json:"total_tokens"`
	MessageCount int         `json:"message_count"`
	Budget       TokenBudget `json:"budget"`
}

// CompactionStats reports what one compaction pass did. Carried on the
// CompactionTriggered timeline event so compaction is always observable.
type CompactionStats struct {
	Strategy       string `json:"strategy"`
	TokensBefore   int    `json:"tokens_before"`
	TokensAfter    int    `json:"tokens_after"`
	MessagesBefore int    `json:"messages_before"`
	MessagesAfter  int    `json:"messages_after"`
	// LiteralsStripped counts number/identifier literals the fidelity pass
	// removed from the adopted summary because they were absent from the
	// approved input. Zero for non-summarize strategies.
	LiteralsStripped int `json:"literals_stripped,omitempty"`
}
