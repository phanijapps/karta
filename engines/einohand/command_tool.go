package einohand

import (
	"context"
	"errors"
	"time"

	"zbot/shard/engine/store"
	"zbot/zh/domain"
	"zbot/zh/eventbus"
)

// CommandToolOptions is what a plane hands the command tool: the
// capabilities it may dispatch to (already guarded by the plane), the hook
// runner, the store and bus for durable-first hook decisions, and the
// session the decisions belong to.
type CommandToolOptions struct {
	Tools     domain.Provider
	Hooks     domain.HookRunner
	Store     *store.Store
	Bus       *eventbus.Bus
	SessionID string
}

// NewCommandTool returns einohand's model-facing surface as one tool any
// plane can mount (24: the chat exchange under the einohand build): `bash`,
// FreeHand's schema; a `karta …` command is parsed once and dispatched to
// the plane's capability under its INNER name through the same seam the
// engine uses — hooks match the inner name — and the result names it
// (Result.ExecutedAs) so the plane records what ran, not the wire word.
func NewCommandTool(opts CommandToolOptions) domain.Tool {
	e := New(Deps{Store: opts.Store, Bus: opts.Bus, Hooks: opts.Hooks})
	return &commandTool{e: e, opts: opts}
}

type commandTool struct {
	e    *Engine
	opts CommandToolOptions
}

func (c *commandTool) Def() domain.Def {
	return domain.Def{Name: ToolName, Description: toolDescription, ParamsJSON: bashSchema}
}

func (c *commandTool) Exec(ctx context.Context, argsJSON string) domain.Result {
	args, err := parseBashArgs(argsJSON)
	if err != nil {
		return facadeResult(ToolName, refusal(CodeInvalidInput, boundTo(err.Error(), 512)), "", "")
	}
	if !Mediated(args.Command) {
		return facadeResult(ToolName, refusal(CodeWardRequired, "a plain shell command needs an active ward — `karta ward use NAME` (arrives in change 20); nothing ran"), "", "")
	}
	cmd, err := Parse(args.Command)
	if err != nil {
		return facadeResult(ToolName, refusal(CodeInvalidInput, boundTo(err.Error(), 512)), "", "")
	}
	if args.TimeoutS != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(*args.TimeoutS)*time.Second)
		defer cancel()
	}
	rc := runScope{sessionID: c.opts.SessionID, agent: "root", events: nil, losses: &lossLog{}}
	res := c.e.dispatch(ctx, rc, inventory(toolList(c.opts.Tools), nil, false), c.opts.Hooks, cmd, time.Now())
	if res.code != "" {
		// a refusal the model reads as text — the plane shows it as-is
		return facadeResult(res.inner, res.output, "", "")
	}
	return facadeResult(res.inner, res.output, res.err, "")
}

// facadeResult maps the engine's toolResult to a plane-facing result: the
// inner name on ExecutedAs, an error only for a real failure.
func facadeResult(inner, output, errText, _ string) domain.Result {
	res := domain.Result{Output: output, ExecutedAs: inner}
	if errText != "" {
		res.Err = errors.New(errText)
	}
	return res
}
