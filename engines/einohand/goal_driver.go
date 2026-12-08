package einohand

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"zbot/shard/engine/providers"
	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

// driveInput is one run: its scope, the resolved request, the bound model
// (exactly one tool definition) and the run's inventory.
type driveInput struct {
	scope    runScope
	req      resolvedRequest
	chat     model.ToolCallingChatModel
	provider providers.Provider
	tools    []domain.Tool
}

// drive is the loop (design D2): steering → request → model → rows → the
// one tool's calls on the seam → repeat; bounded by steps and cancellation.
// It owns the channel's close and the execution row's finish.
func (e *Engine) drive(ctx context.Context, in driveInput, run *liveRun) {
	rc := in.scope
	defer e.release(rc.sessionID)
	status, errText := "failed", ""
	totals := &schemaUsage{}
	// A run's terminal events are sent even when the run was cancelled: the
	// caller of RunGoal reads "run cancelled" from the channel, not only
	// from the bus (bounded, so a gone consumer cannot block the exit).
	termCtx, stopTerm := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer stopTerm()
	defer func() {
		if n := rc.losses.count(); n > 0 {
			// a lost row is never silent (rule 4): the run is marked failed
			status, errText = "failed", fmt.Sprintf("%d durable write(s) failed; first: %s", n, rc.losses.first())
			e.emit(termCtx, rc, domain.EventAgentStep, "engine: "+errText)
		}
		e.finishRun(ctx, rc, status, errText, totals)
		for _, en := range run.steers.drain() {
			e.steeringOutcome(context.WithoutCancel(ctx), runScope{sessionID: rc.sessionID, execID: rc.execID, agent: rc.agent, events: nil}, en, "undelivered")
		}
		close(rc.events)
	}()
	goalRow, ok := e.startRun(ctx, rc, in.req.goal)
	if !ok {
		errText = "goal could not be persisted"
		return
	}
	history := e.history(rc, goalRow.Seq)
	var live []*schema.Message
	var pending []steerEntry
	for step := 1; step <= in.req.maxSteps; step++ {
		if ctx.Err() != nil {
			status, errText = "cancelled", ""
			e.emit(termCtx, rc, domain.EventSession, "run cancelled")
			return
		}
		for _, en := range run.steers.drain() {
			if _, err := e.appendUserRow(rc, en.text); err == nil {
				live = append(live, schema.UserMessage(en.text))
				pending = append(pending, en)
			}
		}
		msgs := compose(in.req.system, history, in.req.goal, live)
		tools, err := (bashTool{}).Info(ctx)
		if err != nil {
			errText = err.Error()
			return
		}
		if limit := e.inputLimit(in.req.provider, in.req.modelID); limit > 0 {
			if err := checkRequest(in.req.modelID, limit, msgs, []*schema.ToolInfo{tools}); err != nil {
				errText = err.Error()
				e.emit(ctx, rc, domain.EventAgentStep, "engine: "+err.Error())
				return
			}
		}
		callCtx := ctx
		if in.req.modelTimeout > 0 {
			var cancel context.CancelFunc
			callCtx, cancel = context.WithTimeout(ctx, in.req.modelTimeout)
			defer cancel()
		}
		for _, en := range pending {
			e.steeringOutcome(callCtx, rc, en, "dispatched")
		}
		resp, err := in.chat.Generate(callCtx, msgs)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, context.Canceled) {
				status = "cancelled"
				e.emit(termCtx, rc, domain.EventSession, "run cancelled")
				return
			}
			errText = err.Error()
			e.emit(ctx, rc, domain.EventAgentStep, "engine: model error: "+err.Error())
			return
		}
		for _, en := range pending {
			e.steeringOutcome(callCtx, rc, en, "confirmed")
		}
		pending = nil
		addUsage(totals, usageOf(resp))
		callsJSON := ""
		if len(resp.ToolCalls) > 0 {
			b, _ := json.Marshal(resp.ToolCalls)
			callsJSON = string(b)
		}
		if _, err := e.appendAssistant(rc, resp.Content, callsJSON, in.provider.Name, in.req.modelID, usageOf(resp)); err != nil {
			errText = "persist assistant row: " + err.Error()
			e.emit(ctx, rc, domain.EventAgentStep, "engine: "+errText)
			return
		}
		if strings.TrimSpace(resp.Content) != "" {
			e.emit(ctx, rc, domain.EventAgentStep, resp.Content)
		}
		live = append(live, resp)
		if len(resp.ToolCalls) == 0 {
			status = "completed"
			e.emit(ctx, rc, domain.EventSession, "run completed")
			return
		}
		for _, tc := range resp.ToolCalls {
			res := e.executeCall(ctx, rc, in, tc)
			if _, err := e.appendToolRow(rc, tc.ID, res.inner, boundOutput(res.output)); err != nil {
				errText = "persist tool row: " + err.Error()
				e.emit(ctx, rc, domain.EventAgentStep, "engine: "+errText)
				return
			}
			live = append(live, &schema.Message{Role: schema.Tool, Content: res.output, ToolCallID: tc.ID, ToolName: res.inner})
			if ctx.Err() != nil {
				break
			}
		}
		if step == in.req.maxSteps {
			errText = "step bound reached"
			e.emit(termCtx, rc, domain.EventSession, "run stopped: step bound reached")
			return
		}
	}
}

// executeCall is one model tool call: only `bash` exists; its arguments
// are parsed strictly; a mediated command goes to the seam under its inner
// name; anything else is a typed refusal the model can read.
func (e *Engine) executeCall(ctx context.Context, rc runScope, in driveInput, tc schema.ToolCall) toolResult {
	started := time.Now()
	if tc.Function.Name != ToolName {
		return e.finishCall(ctx, rc, started, tc.Function.Name, refusal(CodeNotOffered, fmt.Sprintf("%q is not offered — the one tool is bash", tc.Function.Name)), "")
	}
	args, err := parseBashArgs(tc.Function.Arguments)
	if err != nil {
		return e.finishCall(ctx, rc, started, ToolName, "", err.Error())
	}
	if !Mediated(args.Command) {
		return e.finishCall(ctx, rc, started, ToolName, refusal(CodeWardRequired, "a plain shell command needs an active ward — `karta ward use NAME` (arrives in change 20); nothing ran"), "")
	}
	cmd, err := Parse(args.Command)
	if err != nil {
		return e.finishCall(ctx, rc, started, ToolName, "", err.Error())
	}
	return e.dispatch(ctx, rc, in.tools, e.deps.Hooks, cmd)
}

// startRun opens the run: the session-start hook, the session event, the
// goal row.
func (e *Engine) startRun(ctx context.Context, rc runScope, goal string) (store.Message, bool) {
	if e.deps.Hooks != nil {
		if d, err := e.deps.Hooks.Run(ctx, domain.HookEvent{Event: domain.HookSessionStart, SessionID: rc.sessionID, Payload: map[string]any{"goal": firstLine(goal)}}); err == nil {
			e.emitHookDecision(ctx, rc, domain.HookEvent{Event: domain.HookSessionStart}, d)
		}
	}
	e.emit(ctx, rc, domain.EventSession, "goal: "+firstLine(goal))
	row, err := e.appendUserRow(rc, goal)
	if err != nil {
		e.emit(ctx, rc, domain.EventAgentStep, "engine: failed to persist goal: "+err.Error())
		return row, false
	}
	return row, true
}

// finishRun closes the execution row after the last event was streamed.
func (e *Engine) finishRun(_ context.Context, rc runScope, status, errText string, u *schemaUsage) {
	finishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // ctx-ok: einohand-finish — the run's ctx may be done; closing the row must outlive it
	defer cancel()
	if e.deps.Hooks != nil {
		d, err := e.deps.Hooks.Run(finishCtx, domain.HookEvent{Event: domain.HookSessionEnd, SessionID: rc.sessionID, Payload: map[string]any{"status": status}})
		rc.losses.add("session-end hook", err)
		if err == nil {
			e.emitHookDecision(finishCtx, rc, domain.HookEvent{Event: domain.HookSessionEnd}, d)
		}
	}
	if e.deps.Store != nil {
		rc.losses.add("finish execution", e.deps.Store.FinishExecution(rc.execID, status, errText, u.prompt, u.completion))
	}
}

// history reads the session's earlier rows (the goal row and this run's
// rows are appended after it and are carried in memory instead).
func (e *Engine) history(rc runScope, goalSeq int64) []store.Message {
	rows, err := e.deps.Store.Replay(rc.sessionID, 0, 500)
	if err != nil {
		return nil
	}
	var out []store.Message
	for _, r := range rows {
		if r.Seq < goalSeq {
			out = append(out, r)
		}
	}
	return out
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func addUsage(t *schemaUsage, u *schemaUsage) {
	if u != nil {
		t.prompt += u.prompt
		t.completion += u.completion
	}
}

func (e *Engine) inputLimit(provider, modelID string) int {
	if e.deps.InputBudget == nil {
		return 0
	}
	return e.deps.InputBudget(provider, modelID)
}
