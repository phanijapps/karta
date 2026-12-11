package einohand

import (
	"encoding/json"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"zbot/shard/engine/compaction"
	"zbot/shard/engine/store"
)

// modelRequests assembles what the model sees (design D2/D3/D6): the
// system prompt, the session's earlier rows, this run's goal, and this
// run's own assistant/tool messages — plus ONE tool definition.

type schemaUsage struct{ prompt, completion int64 }

func usageOf(m *schema.Message) *schemaUsage {
	if m == nil || m.ResponseMeta == nil || m.ResponseMeta.Usage == nil {
		return nil
	}
	return &schemaUsage{prompt: int64(m.ResponseMeta.Usage.PromptTokens), completion: int64(m.ResponseMeta.Usage.CompletionTokens)}
}

// rowToMessage maps one durable row to the framework's message; the wire
// name ("bash") stays on the assistant row's tool calls, the inner name on
// the tool row (design D6).
func rowToMessage(r store.Message) *schema.Message {
	switch r.Role {
	case "user":
		return schema.UserMessage(r.Content)
	case "assistant":
		m := &schema.Message{Role: schema.Assistant, Content: r.Content}
		if r.ToolCalls != "" {
			var calls []schema.ToolCall
			if json.Unmarshal([]byte(r.ToolCalls), &calls) == nil {
				m.ToolCalls = calls
			}
		}
		return m
	case "tool":
		return &schema.Message{Role: schema.Tool, Content: r.Content, ToolCallID: r.ToolCallID, ToolName: r.ToolName}
	}
	return nil
}

// historyMessages is the session's earlier rows as the model's messages,
// built once per run: the same pointers serve every step, so a stub the
// context policy writes (39) sticks for the run.
func historyMessages(rows []store.Message) []*schema.Message {
	var out []*schema.Message
	for _, r := range rows {
		if r.Role == "tool" && strings.HasPrefix(r.ToolCallID, "script:") {
			continue // a call a script made: the person's record, never the model's message (20)
		}
		if m := rowToMessage(r); m != nil {
			out = append(out, m)
		}
	}
	return out
}

// compose builds the request: system, history, the goal, the live tail.
func compose(system string, history []*schema.Message, goal string, live []*schema.Message) []*schema.Message {
	var out []*schema.Message
	if strings.TrimSpace(system) != "" {
		out = append(out, schema.SystemMessage(system))
	}
	out = append(out, history...)
	if goal != "" {
		out = append(out, schema.UserMessage(goal))
	}
	return append(out, live...)
}

// requestBytes is the guard's measure (design D6): the serialized request
// plus the tool definitions, never a token guess.
func requestBytes(msgs []*schema.Message, tools []*schema.ToolInfo) int {
	n := 0
	for _, m := range msgs {
		b, _ := json.Marshal(m)
		n += len(b)
	}
	for _, t := range tools {
		b, _ := json.Marshal(t)
		n += len(b)
	}
	return n
}

// checkRequest asks the run's context policy — the standard `One` unless
// the composition root maps the model to another (37); an oversized request
// fails BEFORE the provider is called (the junk in it was cleared first, 39).
func (e *Engine) checkRequest(provider, modelID string, limit int, msgs []*schema.Message, tools []*schema.ToolInfo) error {
	return e.contextPolicyFor(provider, modelID).Check(compaction.Request{Model: modelID, Limit: limit, Bytes: requestBytes(msgs, tools)})
}

// contextPolicyFor is the policy a send consults: the root's mapping,
// else the standard one — the guard and the clearing.
func (e *Engine) contextPolicyFor(provider, modelID string) compaction.ContextPolicy {
	if e.deps.ContextPolicyFor != nil {
		if pol := e.deps.ContextPolicyFor(provider, modelID); pol != nil {
			return pol
		}
	}
	return compaction.One{} // the input guard and the clearing (39)
}

// bindTools is the one WithTools call: exactly one definition, ever.
func bindTools(chat model.ToolCallingChatModel, info *schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return chat.WithTools([]*schema.ToolInfo{info})
}
