package intent

// The analyst's prompt (27): the rubric — the analyst agent's own text,
// rendered with the resource slots — and the plan protocol, composed
// through the intent_analysis kind when a renderer is wired, else as the
// same two tags. A broken or deleted plan file falls back to the embedded
// paragraph; a broken rubric falls back to the embedded default: the
// analyst degrades, it never blocks the run.

import (
	"strings"
	"text/template"

	"zbot/shard/engine/config"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
)

// planProtocolName is the seeded prompt file holding the plan protocol
// (config/prompts/intent-plan.md).
var planProtocolName = strings.TrimSuffix(config.PlanProtocolPromptName, ".md")

// PlanProtocol is the embedded plan protocol (27): what the analyst must
// add to its contract for goal execution. The seeded intent-plan.md
// carries the same words, editable; absent or empty, this is used.
const PlanProtocol = config.PlanProtocolBody // the embedded fallback; the seeded intent-plan.md carries the same words

// render renders the rubric with the resource slots. The rubric text
// is the analyst agent's own (analyst.go: inline body → its prompt
// reference → intent-analysis → embedded default); a candidate is
// selected only when it parses, carries every required slot, and
// renders successfully; ANY failure falls back to the embedded default
// (a broken user file degrades analysis to the shipped behavior — it
// never blocks the run).
func (a *Analyzer) render(data promptData) (string, error) {
	render := func(text string) (string, error) {
		tmpl, err := template.New("intent").Parse(text)
		if err != nil {
			return "", err
		}
		var b strings.Builder
		if err := tmpl.Execute(&b, data); err != nil {
			return "", err
		}
		return b.String(), nil
	}
	rubric := ""
	for _, candidate := range a.rubricCandidates() {
		if out, err := render(candidate); err == nil && hasAllSlots(candidate) && strings.TrimSpace(out) != "" {
			rubric = out
			break
		}
		// broken/shape-invalid/empty candidate → next, then default
	}
	if rubric == "" {
		out, err := render(defaultPrompt)
		if err != nil {
			return "", &AnalysisUnavailable{Reason: "embedded prompt broken (build bug)"}
		}
		rubric = out
	}
	plan := PlanProtocol
	if a.Snapshot != nil {
		if p, ok := a.Snapshot().Prompts[planProtocolName]; ok && strings.TrimSpace(p.Raw) != "" {
			plan = strings.TrimSpace(p.Raw)
		}
	}
	inputs := sysprompt.Inputs{
		"rubric":        func() (string, error) { return rubric, nil },
		"plan_protocol": func() (string, error) { return plan, nil },
	}
	if a.RenderPrompt != nil {
		out, err := a.RenderPrompt(inputs)
		if err == nil {
			return out, nil
		}
		// a broken kind degrades to the shipped shape — the analyst never
		// blocks the run (the spec's degrade rule) — and says so through
		// the hook the composition root wires to its log
		if a.OnPromptDegraded != nil {
			a.OnPromptDegraded(err)
		}
	}
	return "<rubric>\n" + rubric + "\n</rubric>\n\n<plan_protocol>\n" + plan + "\n</plan_protocol>", nil
}

// rubricCandidates lists the rubric texts in precedence order (see
// AnalystSpec): the agent's inline body, the prompt it references, the
// intent-analysis prompt.
func (a *Analyzer) rubricCandidates() []string {
	var out []string
	snap := registry.Snapshot{}
	if a.Snapshot != nil {
		snap = a.Snapshot()
	}
	if spec, ok := snap.Agents[AnalystAgentName]; ok {
		if strings.TrimSpace(spec.SystemPrompt) != "" {
			out = append(out, spec.SystemPrompt)
		}
		if spec.Prompt != "" {
			if p, ok := snap.Prompts[spec.Prompt]; ok {
				out = append(out, p.Raw)
			}
		}
	}
	if p, ok := snap.Prompts[intentPromptName]; ok {
		out = append(out, p.Raw)
	}
	return out
}

// hasAllSlots reports whether the template text carries every required
// resource-slot marker.
func hasAllSlots(text string) bool {
	for _, slot := range requiredSlots {
		if !strings.Contains(text, slot) {
			return false
		}
	}
	return true
}
