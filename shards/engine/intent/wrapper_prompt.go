package intent

import (
	"context"
	"fmt"
	"slices"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
)

// promptInputs supplies the research kind's dynamic inputs for a root run.
func (w *Wrapper) promptInputs(ctx context.Context, sessionID, goal string) sysprompt.Inputs {
	return w.promptInputsFor(ctx, sessionID, goal, w.Cfg.DefaultSteps, false, registry.AgentSpec{})
}

// promptInputsFor supplies the prompt kind's dynamic inputs for one run,
// respecting an agent definition's shared-memory recall limit, skills, MCP
// allowlist, and step budget.
func (w *Wrapper) promptInputsFor(ctx context.Context, sessionID, goal string, steps int, hasAgent bool, spec registry.AgentSpec) sysprompt.Inputs {
	inputs := w.emptyInputs()
	if !hasAgent || spec.WantMemoryRecall() {
		if w.RecallLimitFn != nil {
			limit := 8
			if hasAgent {
				limit = spec.EffectiveMemoryRecallLimit()
			}
			mem, kg := w.RecallLimitFn(ctx, goal, limit)
			inputs["recall"] = func() (string, error) { return sysprompt.Context(mem, kg), nil }
		} else if w.RecallFn != nil {
			mem, kg := w.RecallFn(ctx, goal)
			inputs["recall"] = func() (string, error) { return sysprompt.Context(mem, kg), nil }
		}
	}
	if w.SkillRows != nil && (!hasAgent || spec.WantSkills()) {
		entries := w.SkillRows(sessionID)
		inputs["skills"] = func() (string, error) { return registry.Rows(entries), nil }
	}
	if w.MCPServers != nil {
		inputs["mcp"] = func() (string, error) {
			servers := w.MCPServers()
			if hasAgent && len(spec.MCPs) > 0 {
				filtered := make([]sysprompt.MCPServer, 0, len(servers))
				for _, s := range servers {
					if slices.Contains(spec.MCPs, s.Name) {
						filtered = append(filtered, s)
					}
				}
				servers = filtered
			}
			return sysprompt.MCPBody(servers), nil
		}
	}
	if steps > 0 {
		inputs["budget"] = func() (string, error) { return fmt.Sprintf("Step budget: %d steps.", steps), nil }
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
