package intent

import (
	"context"
	"fmt"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// promptInputs builds the research kind's dynamic inputs (27). Every
// input is supplied — an absent slice renders empty and the kind skips
// the section — so a run without analysis still composes.
func (w *Wrapper) promptInputs(ctx context.Context, sessionID, goal string, a domain.IntentAnalysis) sysprompt.Inputs {
	inputs := w.emptyInputs()
	if w.RecallFn != nil {
		mem, kg := w.RecallFn(ctx, goal)
		inputs["recall"] = func() (string, error) { return sysprompt.Context(mem, kg), nil }
	}
	if a.PrimaryIntent != "" {
		taskAnalysis := sysprompt.TaskAnalysis
		analysis := a
		inputs["task_analysis"] = func() (string, error) { return taskAnalysis(analysis), nil }
		if w.Wards != nil {
			// The ward recommendation is ACTIONABLE: instruct the root to
			// call the ward tool as its first structural step. The analysis
			// stays advisory — the MODEL calls the tool; the middleware
			// never enters a ward itself. With no ward index bound (a
			// product without wards) the ward tools are not offered, so
			// the step is omitted — commanding an unoffered tool only
			// earns the model a not-offered refusal (reviewer P2-11).
			inputs["ward_step"] = func() (string, error) { return sysprompt.WardStep(analysis.WardRecommendation), nil }
		}
	}
	// the skills (34, the FreeHand way): the session's rows — name,
	// description, path — whatever the analysis said; the model reads one
	// when a task matches. None, or no index: the section is skipped.
	if w.SkillRows != nil {
		entries := w.SkillRows(sessionID)
		inputs["skills"] = func() (string, error) { return registry.Rows(entries), nil }
	}
	// the MCP servers (36): the configured ones, one line each, whatever the
	// analysis said; none or no seam: the section is skipped
	if w.MCPServers != nil {
		// read only when the kind lists the section: the roster seam is a
		// reconcile, not a free read
		inputs["mcp"] = func() (string, error) { return sysprompt.MCPBody(w.MCPServers()), nil }
	}
	// the budget the engine will apply: the analysis's when there is one,
	// else the default (28) — told to the model whenever there is one; an
	// empty result skips the section (the input is always supplied, as
	// every research input is)
	if n := w.budgetFor(a); n > 0 {
		inputs["budget"] = func() (string, error) { return fmt.Sprintf("Step budget: %d steps.", n), nil }
	} else {
		inputs["budget"] = func() (string, error) { return "", nil }
	}
	return inputs
}

// budgetFor is the step budget the run gets for an analysis: its
// complexity's, else the configured default, else none (0).
func (w *Wrapper) budgetFor(a domain.IntentAnalysis) int {
	if len(a.Complexity) > 0 {
		if b, err := a.Complexity.StepBudget(); err == nil {
			return b
		}
	}
	return w.Cfg.DefaultSteps
}

// emptyInputs supplies every research input as empty: the kind and its
// files are checked, no dynamic section renders.
func (w *Wrapper) emptyInputs() sysprompt.Inputs {
	empty := func() (string, error) { return "", nil }
	return sysprompt.Inputs{"recall": empty, "task_analysis": empty, "ward_step": empty, "skills": empty, "mcp": empty, "budget": empty}
}

func (w *Wrapper) snapshot() registry.Snapshot {
	if w.Snapshot == nil {
		return registry.Snapshot{}
	}
	return w.Snapshot()
}

func (w *Wrapper) knownSkills() func(string) bool {
	return func(n string) bool { _, ok := w.snapshot().Skills[n]; return ok }
}

// knownAgents: root is always valid; system agents (the analyst) are
// never a recommendation.
func (w *Wrapper) knownAgents() func(string) bool {
	return func(n string) bool {
		if n == "root" {
			return true
		}
		if registry.IsSystemAgent(n) {
			return false
		}
		_, ok := w.snapshot().Agents[n]
		return ok
	}
}

func (w *Wrapper) knownWards() func(string) bool {
	if w.Wards == nil {
		return nil
	}
	names := w.Wards()
	set := make(map[string]bool, len(names))
	for _, ward := range names {
		set[ward.Name] = true
	}
	return func(n string) bool { return set[n] }
}

// knownMCP validates recommended MCP tool names: the semantic seam
// when wired, else every recommendation drops (MCP tools are not
// offered at runtime until slice 3).
func (w *Wrapper) knownMCP() func(string) bool {
	if w.Cfg.KnownMCPs != nil {
		return w.Cfg.KnownMCPs
	}
	return func(string) bool { return false }
}
