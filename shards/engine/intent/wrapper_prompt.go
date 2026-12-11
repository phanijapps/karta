package intent

import (
	"context"
	"fmt"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
)

// promptInputs supplies the research kind's dynamic inputs for one run.
func (w *Wrapper) promptInputs(ctx context.Context, sessionID, goal string) sysprompt.Inputs {
	inputs := w.emptyInputs()
	if w.RecallFn != nil {
		mem, kg := w.RecallFn(ctx, goal)
		inputs["recall"] = func() (string, error) { return sysprompt.Context(mem, kg), nil }
	}
	// the skills (34, the FreeHand way): the session's rows — name,
	// description, path; the model reads one when a task matches. None,
	// or no index: the section is skipped.
	if w.SkillRows != nil {
		entries := w.SkillRows(sessionID)
		inputs["skills"] = func() (string, error) { return registry.Rows(entries), nil }
	}
	// the MCP servers (36): the configured ones, one line each; none or
	// no seam: the section is skipped. Read only when the kind lists the
	// section: the roster seam is a reconcile, not a free read.
	if w.MCPServers != nil {
		inputs["mcp"] = func() (string, error) { return sysprompt.MCPBody(w.MCPServers()), nil }
	}
	// the budget the engine will apply — the engine's default (28), told
	// to the model whenever there is one; an empty result skips the
	// section (the input is always supplied, as every research input is)
	if n := w.Cfg.DefaultSteps; n > 0 {
		inputs["budget"] = func() (string, error) { return fmt.Sprintf("Step budget: %d steps.", n), nil }
	}
	return inputs
}

// retiredInputs are the analyst's two inputs (38b): supplied as empty
// on every run, so a kind that still lists them renders without the
// sections and without an error — the kind migration removes the lines.
var retiredInputs = []string{"task_analysis", "ward_step"}

// emptyInputs supplies every research input as empty: the kind and its
// files are checked, no dynamic section renders.
func (w *Wrapper) emptyInputs() sysprompt.Inputs {
	empty := func() (string, error) { return "", nil }
	inputs := sysprompt.Inputs{"recall": empty, "skills": empty, "mcp": empty, "budget": empty}
	for _, name := range retiredInputs {
		inputs[name] = empty
	}
	return inputs
}

func (w *Wrapper) snapshot() registry.Snapshot {
	if w.Snapshot == nil {
		return registry.Snapshot{}
	}
	return w.Snapshot()
}
