// Package sysprompt composes Karta's system prompts from prompt kinds
// (kinds.go): one YAML array per prompt kind under config/prompts/kinds/,
// every section rendered as a tag. This file holds the dynamic sections'
// bodies — the goal-run wrapper's Task Analysis, Skills, Ward step and the
// recall Context — which the kinds list as named inputs. Failures are
// loud and typed (spec: system-prompt).
//
// Boundaries: imports registry + domain (downward, like chat; config
// imports this package for its translator, never the reverse); never
// engine, server, or client code.
package sysprompt

import (
	"fmt"
	"strings"

	"zbot/zh/domain"
)

// TaskAnalysis renders the task_analysis body from a sanitized
// contract (the kind's tag is the heading). Fast-path (approach=simple)
// instructions ride along, matching the operator's first-turn protocol
// idea.
func TaskAnalysis(a domain.IntentAnalysis) string {
	return taskAnalysis(a, false)
}

// TaskAnalysisProgressive is TaskAnalysis for a run whose skills arrive
// through the `skill` tool (engine-adk-spine D3): the recommended skills
// are named as one call away, not as provided.
func TaskAnalysisProgressive(a domain.IntentAnalysis) string {
	return taskAnalysis(a, true)
}

func taskAnalysis(a domain.IntentAnalysis, progressive bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Primary intent: %s\n", a.PrimaryIntent)
	if len(a.HiddenIntents) > 0 {
		fmt.Fprintf(&b, "- Hidden intents: %s\n", strings.Join(a.HiddenIntents, "; "))
	}
	if a.SolutionPath != "" {
		fmt.Fprintf(&b, "- Solution path: %s\n", a.SolutionPath)
	}
	fmt.Fprintf(&b, "- Complexity: %s (step budget honored by the runtime)\n", string(a.Complexity))
	if len(a.RecommendedSkills) > 0 && progressive {
		fmt.Fprintf(&b, "- Skills one call away (load with the karta_skill tool before relying on one): %s\n", strings.Join(a.RecommendedSkills, ", "))
	} else if len(a.RecommendedSkills) > 0 {
		fmt.Fprintf(&b, "- Skills provided in context: %s\n", strings.Join(a.RecommendedSkills, ", "))
	}
	if len(a.RecommendedAgents) > 0 {
		fmt.Fprintf(&b, "- Agents available for delegation: %s\n", strings.Join(a.RecommendedAgents, ", "))
	}
	if len(a.RecommendedMCPs) > 0 {
		fmt.Fprintf(&b, "- MCP tools noted: %s\n", strings.Join(a.RecommendedMCPs, ", "))
	}
	if a.WardRecommendation.WardName != "" {
		fmt.Fprintf(&b, "- Ward: %s (%s) — %s\n", a.WardRecommendation.WardName, string(a.WardRecommendation.Action), a.WardRecommendation.Reason)
	}
	fmt.Fprintf(&b, "- Approach: %s — %s\n", string(a.ExecutionStrategy.Approach), a.ExecutionStrategy.Explanation)
	if a.ExecutionStrategy.Approach == "simple" {
		if progressive {
			b.WriteString("\nFast path: answer directly. Load a recommended skill with the karta_skill tool only if the task needs it; do not plan aloud, do not delegate unless the answer truly needs it.\n")
		} else {
			b.WriteString("\nFast path: answer directly. The runtime already provided the skills above; do not plan aloud, do not delegate unless the answer truly needs it.\n")
		}
	} else {
		b.WriteString("\nGraph path: plan the steps, delegate self-contained tasks to the recommended agents, and verify each result before the next step.\n")
	}
	return b.String()
}

// SkillsProgressive renders the skills body for progressive
// injection (engine-adk-spine D3): no bodies — the names, and the
// instruction to load one with the skill tool before relying on it. Empty
// when nothing is recommended.
func SkillsProgressive(names []string) string {
	if len(names) == 0 {
		return ""
	}
	sorted := append([]string(nil), names...)
	sortStrings(sorted)
	return "Loaded on demand through the karta_skill tool (call karta_skill(name) before relying on one): " + strings.Join(sorted, ", ")
}

// Skills renders the skills body: the full bodies of the
// provisioned skills. On the legacy loop (and skills.injection: bodies)
// this is the ONLY way a skill enters a run — the runtime provides, the
// agent does not fetch (spec: system-prompt); the ADK spine offers them
// through the skill tool instead.
func Skills(bodies map[string]string) string {
	if len(bodies) == 0 {
		return ""
	}
	names := make([]string, 0, len(bodies))
	for n := range bodies {
		names = append(names, n)
	}
	sortStrings(names)
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "\n### Skill: %s\n\n%s\n", n, strings.TrimSpace(bodies[n]))
	}
	return b.String()
}

// Context renders the context body from recalled memory and knowledge
// (the kind's tag is the heading). Empty recall renders no body.
func Context(memory, knowledge []string) string {
	if len(memory) == 0 && len(knowledge) == 0 {
		return ""
	}
	var b strings.Builder
	if len(memory) > 0 {
		b.WriteString("\nRecalled memory:\n")
		for _, m := range memory {
			fmt.Fprintf(&b, "- %s\n", m)
		}
	}
	if len(knowledge) > 0 {
		b.WriteString("\nRelated knowledge:\n")
		for _, k := range knowledge {
			fmt.Fprintf(&b, "- %s\n", k)
		}
	}
	return b.String()
}

// RecallBody renders the quick-chat context body from remembered facts
// (the lean exchange's recall); empty when nothing was recalled.
func RecallBody(hits []string) string {
	if len(hits) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Remembered facts relevant to this message:\n")
	for _, h := range hits {
		fmt.Fprintf(&b, "- %s\n", h)
	}
	return b.String()
}

// KartaWardStep is WardStep for the hand build, whose ward tools are
// `karta …` commands (20).
func KartaWardStep(rec domain.WardRecommendation) string {
	switch rec.Action {
	case domain.WardUseExisting:
		return fmt.Sprintf("Ward step: run `karta ward use %s` to host this run in the recommended ward.", rec.WardName)
	case domain.WardCreateNew:
		arch := rec.Archetype
		if arch == "" {
			arch = "generic"
		}
		return fmt.Sprintf("Ward step: run `karta ward create %s --json {\"archetype\":\"%s\"}` to host this run in a new ward.", rec.WardName, arch)
	}
	return ""
}

// WardStep renders the ward_step body from the analysis's actionable ward
// recommendation: the root calls the ward tool as its first structural
// step — the analysis stays advisory, the MODEL calls the tool. Empty
// when nothing is recommended.
func WardStep(rec domain.WardRecommendation) string {
	switch rec.Action {
	case domain.WardUseExisting:
		return fmt.Sprintf("Ward step: call ward_use(name=%q) to host this run in the recommended ward.", rec.WardName)
	case domain.WardCreateNew:
		arch := rec.Archetype
		if arch == "" {
			arch = "generic"
		}
		return fmt.Sprintf("Ward step: call ward_create(name=%q, archetype=%q) to host this run in a new ward.", rec.WardName, arch)
	}
	return ""
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
