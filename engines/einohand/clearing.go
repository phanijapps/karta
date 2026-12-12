package einohand

// Context clearing bridged through einohand/compaction (39).

import (
	"context"

	"github.com/cloudwego/eino/schema"

	handcomp "zbot/engine/einohand/compaction"
	"zbot/zh/domain"
)

const clearedPrefix = handcomp.ClearedPrefix

func (e *Engine) clearContext(ctx context.Context, in driveInput, rc runScope, limit int, msgs []*schema.Message, tools []*schema.ToolInfo) []*schema.Message {
	pol := e.contextPolicyForRun(in.provider.Name, in.req.modelID, in.req.compaction)
	stats, text := handcomp.Clear(pol, limit, msgs, tools)
	if stats == nil {
		return msgs
	}
	e.emitEvent(ctx, rc, domain.EventCompactionTriggered, text,
		&domain.TimelineEvent{Kind: domain.EventCompactionTriggered, Compaction: stats},
		map[string]any{"text": text, "agent": rc.agent, "compaction": stats})
	return msgs
}
