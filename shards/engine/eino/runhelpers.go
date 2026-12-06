// Run-loop helpers (extracted from adapter.go, LOC budget): the model
// cache key, the offered-inventory executor, the require_tool_use nudge
// text, and the per-step usage reader.

package eino

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strings"
	"time"
	"zbot/shard/engine/retrieval"

	"github.com/cloudwego/eino/schema"

	"zbot/shard/engine/seams"
	"zbot/zh/domain"
	"zbot/zh/store"
)

// hashToken produces a short stable hash for cache keying (never the
// token itself).
func hashToken(token string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(token))
	return fmt.Sprint(h.Sum32())
}

// execOffered executes one tool call against the step's offered inventory
// (allowlist + delegate). Unknown or non-offered names are typed errors the
// model can see — never silent execution outside the inventory.
func execOffered(ctx context.Context, offered []domain.Tool, name, argsJSON string, native *retrieval.Retrieval, ward domain.WardHost) domain.Result {
	for _, t := range offered {
		if t.Def().Name == name {
			// A ward read is membership in the host's own read plane —
			// set membership, not a Go type: the engine may not name the
			// product's tool structs (rule 6.2).
			wardRead := false
			if ward != nil {
				for _, rt := range ward.Tools().Read {
					if rt == t {
						wardRead = true
						break
					}
				}
			}
			var readIdentity *domain.WardSourceIdentity
			if wardRead {
				identity, err := ward.SourceIdentity()
				if err != nil {
					return domain.Result{Err: err}
				}
				readIdentity = &identity
			}
			result := t.Exec(ctx, argsJSON)
			// Only the engine's own delegate tool can mint a handoff. A user
			// tool must not supply trusted delegation metadata or callbacks.
			_, engineDelegate := t.(delegateTool)
			if result.Delegation != nil && !engineDelegate {
				return domain.Result{Err: fmt.Errorf("unsupported delegation result"), Failed: true}
			}
			retriever, ok := t.(*retrieval.Retrieval)
			// Never trust a tool-supplied claim about its own origin.
			result.NativeFetch = ok && native != nil && retriever == native
			result.ControlOrigin = builtinControlOrigin(t)
			result.WardRead, result.WardReadIdentity = wardRead, readIdentity
			return result
		}
	}
	return domain.Result{Err: fmt.Errorf("%w: %q", ErrToolNotOffered, name)}
}

// toolUseNudge is the one bounded instruction a require_tool_use run
// receives after answering without tools (delegation-truthfulness).
const toolUseNudge = "You answered without using any tools. If the task required reading files, running commands, or searching, do that NOW and report only what you actually did, citing the files you read or the commands you ran. Never describe steps you did not take. If you could not access the evidence you needed, say so explicitly instead of inferring."

// usageOrNull reads one side of a completion's request usage onto a
// message row (NULL when the provider reported none).
func usageOrNull(rm *schema.ResponseMeta, prompt bool) sql.NullInt64 {
	if rm == nil || rm.Usage == nil {
		return sql.NullInt64{}
	}
	if prompt {
		return sql.NullInt64{Int64: int64(rm.Usage.PromptTokens), Valid: true}
	}
	return sql.NullInt64{Int64: int64(rm.Usage.CompletionTokens), Valid: true}
}

// emitToolCall records one tool call durably (the row keeps "tool_call"
// under the call's execution, attributed), publishes it, streams it (a
// child's call surfaces as a delegation event in the parent's stream),
// and appends the transcript's tool row.
// emitToolCall records the transcript's tool row (the AUDIT: the real
// output, always) and mints the event ID the live frame and the durable
// timeline row will share. It does NOT publish or write the timeline row:
// executeTool does both AFTER PostToolUse, with the model-facing text, so a
// hook-denied result never reaches a subscriber or a replay raw (review
// P1). localOnly marks a delegation result whose body stays local.
func (a *Adapter) emitToolCall(ctx context.Context, events chan domain.TimelineEvent, in runInput, tc schema.ToolCall, content string, localOnly, publish bool) string {
	row, err := a.st.Append(store.Message{
		ID: fmt.Sprintf("msg-tool-%d-%d", time.Now().UnixNano(), nextID()), SessionID: in.sessionID,
		ExecutionID: in.execID, Role: "tool", Agent: in.agent(), Content: content,
		ToolCallID: tc.ID, ToolName: tc.Function.Name,
	})
	if err != nil {
		return ""
	}
	visible := content
	if localOnly {
		visible = "Delegation result saved locally"
	}
	if publish {
		a.recordAndPublishToolCall(ctx, events, in, row.ID, tc, visible)
	}
	return row.ID
}

// recordAndPublishToolCall writes the durable timeline row and streams the
// live frame under ONE id, carrying `visible` — never the raw output.
func (a *Adapter) recordAndPublishToolCall(ctx context.Context, events chan domain.TimelineEvent, in runInput, id string, tc schema.ToolCall, visible string) {
	name := tc.Function.Name
	toolEvt := domain.TimelineEvent{ID: id, SessionID: in.sessionID, ExecutionID: in.execID, Kind: domain.EventToolCall, Text: name, Agent: in.agent(),
		ToolCall: &domain.ToolCallPayload{Tool: name, Output: visible}}
	payload, _ := json.Marshal(map[string]any{"tool": name, "output": visible, "agent": in.agent()})
	_ = a.st.AppendEvent(store.Event{ID: id, SessionID: in.sessionID, ExecutionID: in.execID, Kind: "tool_call", Payload: string(payload)})
	if in.isChild {
		toolEvt.Kind = domain.EventDelegation
	}
	if in.ids != nil {
		in.ids.recordResult(tc.ID, id) // compaction cites this row by call ID
	}
	if a.bus != nil {
		_ = a.bus.Publish(context.Background(), toolEvt) // ctx-ok: F-15
	}
	select {
	case events <- toolEvt:
	case <-ctx.Done():
	}
}

// offeredTools assembles this run's EXECUTABLE inventory (the offered
// set is also the execution inventory — an allowlist binds execution,
// not just the menu): the builtin provider through the agent allowlist,
// the ward plane, the depth-granted delegate tool and the live MCP
// plane (the composed ancestor and agent allowlist bounds work tools).
// `tools: []` is an EXPLICIT no-tools inventory — but delegation is
// governed by the DEPTH grant, not the allowlist: an orchestrator with
// tools:[] still delegates.
func (a *Adapter) offeredTools(ctx context.Context, events chan domain.TimelineEvent, in runInput) []domain.Tool {
	kept, _, _ := a.inventory(ctx, events, in)
	return kept
}

// inventory assembles the plane ONCE and splits it: tools kept, and the
// reserved-prefixed user tools dropped (the ADK driver names the drops on
// the stream; the legacy loop drops silently).
func (a *Adapter) inventory(ctx context.Context, events chan domain.TimelineEvent, in runInput) (kept, dropped []domain.Tool, collided []string) {
	var offered []domain.Tool // collided (the named return) holds agents whose wire name collides
	if in.toolAllow != nil && len(in.toolAllow) == 0 {
		if a.delegationGranted(in) {
			offered, collided = a.delegationTools(ctx, events, in)
		}
		return offered, nil, collided
	}
	offered = engine.FilterTools(a.toolProv, in.toolAllow)
	offered = append(offered, filterWardTools(wardToolSet(in), in.toolAllow)...)
	if a.delegationGranted(in) {
		var dt []domain.Tool
		dt, collided = a.delegationTools(ctx, events, in)
		offered = append(offered, dt...)
	}

	if a.mcpTools != nil {
		offered = append(offered, filterWardTools(a.mcpTools(), in.toolAllow)...)
	}
	// The `karta_` prefix is RESERVED for engine tools (they would shadow
	// an engine tool or break a notice's pointer).
	for _, t := range offered {
		if in.localOnly && domain.SharedMemoryWriteTool(t.Def().Name) {
			continue
		}
		if strings.HasPrefix(t.Def().Name, reservedToolPrefix) {
			dropped = append(dropped, t)
			continue
		}
		kept = append(kept, t)
	}
	if in.plan.active() && !in.isChild {
		kept = append(kept, filterWardTools([]domain.Tool{goalPlanTool{plan: in.plan}, goalPlanUpdateTool{plan: in.plan}, goalEvidenceTool{in: in, adapter: a}, goalAssessmentTool{in: in, adapter: a}}, in.toolAllow)...)
		if a.evidenceReviewer != nil {
			kept = append(kept, filterWardTools([]domain.Tool{goalSynthesisTool{in: in, adapter: a, events: events}}, in.toolAllow)...)
		}
	}
	if in.retrieval != nil {
		kept = append(kept, filterWardTools([]domain.Tool{in.retrieval}, in.toolAllow)...)
	}
	return kept, dropped, collided
}

// delegationGranted: this run may delegate (agent grant, bounded by the
// operator's depth cap) and there is a roster to read.
func (a *Adapter) delegationGranted(in runInput) bool {
	return in.depth < in.grant && in.depth < a.depthCap && a.snapFn != nil
}

// delegationTools: the spine's per-agent task tools (decision D1); the
// legacy loop keeps its single dispatch tool.
func (a *Adapter) delegationTools(ctx context.Context, events chan domain.TimelineEvent, in runInput) (tools_ []domain.Tool, collided []string) {
	if a.loop == LoopADK {
		return a.perAgentDelegationTools(ctx, events, in)
	}
	return []domain.Tool{a.delegateTool(ctx, events, in)}, nil
}

// dispatchDelegate runs the legacy dispatch form (`delegate_agent`,
// {agent, task}) — on the spine it is the alias prompts that still name
// it reach through the unknown-tool handler.
func (a *Adapter) dispatchDelegate(ctx context.Context, events chan domain.TimelineEvent, in runInput, argsJSON string) domain.Result {
	return a.delegateTool(ctx, events, in).Exec(ctx, argsJSON)
}
