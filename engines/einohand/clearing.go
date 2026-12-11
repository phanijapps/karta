package einohand

// The clearing policy applied (39): before the input guard sees a request,
// its junk is cleared — the oldest read tool results' bodies replaced by
// a stub, the newest and the unread kept — so a run goes on where it used
// to fail on the guard. The stubs stick for the rest of the run (the
// live messages are the run's own); the stored rows keep every byte. One
// policy for both planes; the chat plane applies the same
// `compaction.Clearing`.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"zbot/shard/engine/compaction"
	"zbot/zh/domain"

	"github.com/cloudwego/eino/schema"
)

// clearedPrefix starts every stub a cleared tool result carries.
const clearedPrefix = compaction.ClearedPrefix

// clearContext clears a composed request's junk when the policy clears
// and the model's limit is known; it emits `compaction_triggered` with
// the structured stats when it cleared anything. Sizes are measured as
// the guard measures them (the serialized message; the tool definition
// as fixed overhead).
func (e *Engine) clearContext(ctx context.Context, in driveInput, rc runScope, limit int, msgs []*schema.Message, tools []*schema.ToolInfo) []*schema.Message {
	if limit <= 0 || len(msgs) == 0 {
		return msgs
	}
	c, ok := e.contextPolicyFor(in.provider.Name, in.req.modelID).(compaction.Cleaner)
	if !ok {
		return msgs
	}
	desc := make([]compaction.Message, 0, len(msgs)+1)
	for _, m := range msgs {
		desc = append(desc, described(m))
	}
	if len(tools) > 0 {
		desc = append(desc, compaction.Message{Role: compaction.RoleDef, Bytes: requestBytes(nil, tools)})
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

// described measures one message as the input guard does, the size it
// would have once cleared, and marks a stub as cleared.
func described(m *schema.Message) compaction.Message {
	b, _ := json.Marshal(m)
	d := compaction.Message{Role: string(m.Role), Bytes: len(b), Cleared: strings.HasPrefix(m.Content, clearedPrefix)}
	if m.Role == schema.Tool && !d.Cleared {
		cp := *m
		cp.Content = compaction.Stub(len(m.Content))
		if sb, err := json.Marshal(&cp); err == nil {
			d.StubBytes = len(sb)
		}
	}
	return d
}
