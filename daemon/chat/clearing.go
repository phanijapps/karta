package chat

// The context policy on the chat plane (39): the same `compaction.Clearing`
// the engine applies, over the chat's messages — when the request's
// estimate reaches half the model's input limit, the OLDEST tool results
// are cleared (stubs in the request), the newest kept, an event on the
// Timeline. The stored rows keep every byte.

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"zbot/shard/engine/compaction"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

// ContextPolicy clears a request's junk: it returns the indexes to clear
// and the estimate before and after; nil = no policy.
type ContextPolicy func(limit int, msgs []providers.ChatMessage) (cleared []int, before, after int)

// ClearingPolicy is the engine's policy, over chat messages.
func ClearingPolicy() ContextPolicy {
	return func(limit int, msgs []providers.ChatMessage) ([]int, int, int) {
		desc := make([]compaction.Message, len(msgs))
		for i, m := range msgs {
			desc[i] = compaction.Message{Role: m.Role, Bytes: len(m.Content)}
		}
		plan := (compaction.One{}).Plan(limit, desc)
		return plan.Clear, plan.Before, plan.After
	}
}

// SetContextPolicy installs the policy (39).
func (s *Service) SetContextPolicy(fn ContextPolicy) { s.contextPolicy = fn }

// SetInputBudget names the model's input ceiling in tokens (0 or nil =
// unknown: nothing is cleared).
func (s *Service) SetInputBudget(fn func(provider, model string) int) { s.inputBudget = fn }

// clearContext applies the policy to a request before it is sent.
func (s *Service) clearContext(ctx context.Context, sessionID, execID, provider, model string, msgs []providers.ChatMessage) []providers.ChatMessage {
	if s.contextPolicy == nil || s.inputBudget == nil || len(msgs) == 0 {
		return msgs
	}
	limit := s.inputBudget(provider, model)
	if limit <= 0 {
		return msgs
	}
	cleared, before, after := s.contextPolicy(limit, msgs)
	if len(cleared) == 0 {
		return msgs
	}
	for _, i := range cleared {
		msgs[i].Content = compaction.Stub(len(msgs[i].Content))
	}
	s.emitCompaction(ctx, sessionID, execID, cleared, before, after, limit)
	return msgs
}

// emitCompaction records the clearing on the Timeline, durable first.
func (s *Service) emitCompaction(ctx context.Context, sessionID, execID string, cleared []int, before, after, limit int) {
	stats := domain.CompactionStats{Strategy: "clear", TokensBefore: before, TokensAfter: after, MessagesBefore: 0, MessagesAfter: 0}
	payload, _ := json.Marshal(map[string]any{
		"text":  fmt.Sprintf("context: cleared %d tool results (about %d → %d tokens of the model's %d) — the oldest first; the stored rows keep their text", len(cleared), before, after, limit),
		"agent": "root", "compaction": stats,
	})
	evt := store.Event{ID: s.idGen(), SessionID: sessionID, ExecutionID: execID, Kind: string(domain.EventCompactionTriggered), Payload: string(payload)}
	if err := s.store.AppendEvent(evt); err == nil && s.bus != nil {
		_ = s.bus.Publish(context.WithoutCancel(ctx), domain.TimelineEvent{ID: evt.ID, SessionID: sessionID, ExecutionID: execID, Agent: "root", Timestamp: time.Now().UTC(), Kind: domain.EventCompactionTriggered, Compaction: &stats}) // the caller's, detached: a durable row's publish outlives the request
	}
}
