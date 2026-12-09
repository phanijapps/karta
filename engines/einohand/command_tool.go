package einohand

import (
	"context"
	"errors"
	"log"

	"zbot/shard/engine/store"
	"zbot/zh/domain"
	"zbot/zh/eventbus"
)

// CommandToolOptions is what a plane hands the command tool: the
// capabilities it may dispatch to (already guarded by the plane), the hook
// runner, the store and bus for durable-first hook decisions, and the
// session the decisions belong to. Description overrides the tool's
// description — a plane whose verbs differ from research's says so.
type CommandToolOptions struct {
	Tools       domain.Provider
	Hooks       domain.HookRunner
	Store       *store.Store
	Bus         *eventbus.Bus
	SessionID   string
	Description string
	// RunDir is the chat session's run directory (20): where its shell
	// works when no ward is entered. nil = the product's host policy alone.
	RunDir func(sessionID string) string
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
	desc := c.opts.Description
	if desc == "" {
		desc = toolDescription
	}
	return domain.Def{Name: ToolName, Description: desc, ParamsJSON: bashSchema}
}

func (c *commandTool) Exec(ctx context.Context, argsJSON string) domain.Result {
	inv := inventory(toolList(c.opts.Tools), nil, false)
	rc := runScope{sessionID: c.opts.SessionID, agent: "root", events: nil, losses: &lossLog{}}
	if c.opts.RunDir != nil {
		rc.rundir = c.opts.RunDir(c.opts.SessionID)
	}
	// the shell needs the session (its run directory when no ward is
	// entered); a chat exchange has no bridge, so `karta` is not reachable
	// from a script here — the description says so
	ctx = domain.WithRunScope(ctx, domain.RunScope{SessionID: c.opts.SessionID, Agent: "root"})
	res := c.e.resolveBash(ctx, rc, inv, c.opts.Hooks, argsJSON)
	// a plane has no run to fail on a lost durable write (the engine's
	// rule): the loss is said, never silent
	if n := rc.losses.count(); n > 0 {
		log.Printf("einohand: command tool: %d durable write(s) failed; first: %s", n, rc.losses.first())
	}
	if res.code != "" {
		// a refusal the model reads as text — the plane shows it as-is
		return domain.Result{Output: res.output, ExecutedAs: res.inner}
	}
	res2 := domain.Result{Output: res.output, ExecutedAs: res.inner}
	if res.err != "" {
		res2.Err = errors.New(res.err)
	}
	return res2
}
