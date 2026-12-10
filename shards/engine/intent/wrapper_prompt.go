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
func (w *Wrapper) promptInputs(ctx context.Context, goal string, a domain.IntentAnalysis) sysprompt.Inputs {
	inputs := w.emptyInputs()
	if w.RecallFn != nil {
		mem, kg := w.RecallFn(ctx, goal)
		inputs["recall"] = func() (string, error) { return sysprompt.Context(mem, kg), nil }
	}
	if a.PrimaryIntent != "" {
		taskAnalysis := sysprompt.TaskAnalysis
		if w.ProgressiveSkills {
			taskAnalysis = sysprompt.TaskAnalysisProgressive
		}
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
			// the hand build's kind names its own verb (`einohand.ward_step`)
			inputs["karta_ward_step"] = func() (string, error) { return sysprompt.KartaWardStep(analysis.WardRecommendation), nil }
		}
		var skills string
		if w.ProgressiveSkills {
			skills = sysprompt.SkillsProgressive(w.provisionedSkills(a.RecommendedSkills))
		} else {
			skills = sysprompt.Skills(w.skillBodies(a.RecommendedSkills))
		}
		inputs["skills"] = func() (string, error) { return skills, nil }
	}
	// the budget the engine will apply: the analysis's when there is one,
	// else the default — told to the model either way (28)
	// told whenever there is one (an empty result skips the section — the
	// input is always supplied, as every research input is)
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
	return sysprompt.Inputs{"recall": empty, "task_analysis": empty, "ward_step": empty, "karta_ward_step": empty, "skills": empty, "budget": empty}
}

// skillBodies loads the validated recommended skills' bodies from the
// registry (runtime provisioning; no load_skill tool).
// provisionedSkills filters the analysis's skill names to the provisioned
// ones (an unknown recommendation is dropped, like the bodies path does).
func (w *Wrapper) provisionedSkills(names []string) []string {
	snap := w.snapshot()
	out := []string{} // non-nil: "the analysis ran" (an empty list offers every provisioned skill)
	for _, n := range names {
		if _, ok := snap.Skills[n]; ok {
			out = append(out, n)
		}
	}
	return out
}

func (w *Wrapper) skillBodies(names []string) map[string]string {
	if len(names) == 0 {
		return nil
	}
	snap := w.snapshot()
	bodies := map[string]string{}
	for _, n := range names {
		if s, ok := snap.Skills[n]; ok {
			bodies[n] = s.Body
		}
	}
	return bodies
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
