package einohand

// The clearing policy applied (39): before the input guard sees a request,
// its junk is cleared — the oldest tool results' bodies replaced by a
// stub, the newest kept — so a run goes on where it used to fail on the
// guard. Request-only: the stored rows keep every byte. One policy for
// both planes; the chat plane applies the same `compaction.Clearing`.

import (
	"context"
	"fmt"

	"zbot/shard/engine/compaction"
	"zbot/zh/domain"

	"github.com/cloudwego/eino/schema"
)

// clearedPrefix starts every stub a cleared tool result carries.
const clearedPrefix = compaction.ClearedPrefix

// clearContext clears a composed request's junk when the policy clears
// and the model's limit is known; it emits `compaction_triggered` with
// the structured stats when it cleared anything.
func (e *Engine) clearContext(ctx context.Context, in driveInput, rc runScope, limit int, msgs []*schema.Message) []*schema.Message {
	if limit <= 0 || len(msgs) == 0 {
		return msgs
	}
	c, ok := e.contextPolicyFor(in.provider.Name, in.req.modelID).(compaction.Cleaner)
	if !ok {
		return msgs
	}
	desc := make([]compaction.Message, len(msgs))
	for i, m := range msgs {
		desc[i] = compaction.Message{Role: string(m.Role), Bytes: len(m.Content)}
	}
	plan := c.Plan(limit, desc)
	if len(plan.Clear) == 0 {
		return msgs
	}
	for _, i := range plan.Clear {
		msgs[i].Content = compaction.Stub(len(msgs[i].Content))
	}
	stats := &domain.CompactionStats{
		Strategy: "clear", TokensBefore: plan.Before, TokensAfter: plan.After, MessagesBefore: len(msgs), MessagesAfter: len(msgs),
	}
	text := fmt.Sprintf("context: cleared %d tool results (about %d → %d tokens of the model's %d) — the oldest first; the stored rows keep their text",
		len(plan.Clear), plan.Before, plan.After, limit)
	// the durable row carries the stats in its payload; the stream carries them on the event
	e.emitEvent(ctx, rc, domain.EventCompactionTriggered, text,
		&domain.TimelineEvent{Kind: domain.EventCompactionTriggered, Compaction: stats},
		map[string]any{"text": text, "agent": rc.agent, "compaction": stats})
	return msgs
}
