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
	return taskAnalysis(a)
}

func taskAnalysis(a domain.IntentAnalysis) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Primary intent: %s\n", a.PrimaryIntent)
	if len(a.HiddenIntents) > 0 {
		fmt.Fprintf(&b, "- Hidden intents: %s\n", strings.Join(a.HiddenIntents, "; "))
	}
	if a.SolutionPath != "" {
		fmt.Fprintf(&b, "- Solution path: %s\n", a.SolutionPath)
	}
	fmt.Fprintf(&b, "- Complexity: %s (step budget honored by the runtime)\n", string(a.Complexity))
	if len(a.RecommendedSkills) > 0 {
		fmt.Fprintf(&b, "- Skills recommended: %s (the skills section or `karta skill search` finds them; read a file when a task matches)\n", strings.Join(a.RecommendedSkills, ", "))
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
		b.WriteString("\nFast path: answer directly. Read a recommended skill's file only if the task needs it; do not plan aloud, do not delegate unless the answer truly needs it.\n")
	} else {
		b.WriteString("\nGraph path: plan the steps, delegate self-contained tasks to the recommended agents, and verify each result before the next step.\n")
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

// WardStep renders the ward_step body from the analysis's actionable ward
// recommendation: the root enters the ward as its first structural step —
// the analysis stays advisory, the MODEL runs the verb (`karta …`, the one
// engine's ward tools, 20). Empty when nothing is recommended.
func WardStep(rec domain.WardRecommendation) string {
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
