package sysprompt

import (
	"strings"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

func snapWith(prompts map[string]string) registry.Snapshot {
	snap := registry.Snapshot{}
	snap.Prompts = map[string]registry.Prompt{}
	for name, raw := range prompts {
		snap.Prompts[name] = registry.Prompt{Name: name, Raw: raw}
	}
	return snap
}

func TestTaskAnalysisBody(t *testing.T) {
	a := domain.IntentAnalysis{PrimaryIntent: "compare-providers", HiddenIntents: []string{"cost"}, Complexity: "L",
		RecommendedSkills: []string{"clean-code"}, RecommendedAgents: []string{"cloud-research"}, RecommendedMCPs: []string{"brave_search"},
		WardRecommendation: domain.WardRecommendation{WardName: "stock-analysis", Action: domain.WardUseExisting, Reason: "exists"}}
	a.ExecutionStrategy.Approach = "research"
	a.ExecutionStrategy.Explanation = "multi-domain"
	got := TaskAnalysis(a)
	for _, want := range []string{"Primary intent: compare-providers", "Hidden intents: cost", "Complexity: L", "clean-code", "cloud-research", "brave_search", "Ward: stock-analysis (use_existing) — exists", "Graph path"} {
		if !strings.Contains(got, want) {
			t.Errorf("TaskAnalysis lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "## ") {
		t.Fatalf("the body carries no markdown heading (the kind's tag is the heading):\n%s", got)
	}
	if p := TaskAnalysisProgressive(a); !strings.Contains(p, "karta_skill") || strings.Contains(p, "Skills provided in context") {
		t.Fatalf("progressive = %s", p)
	}
	a.ExecutionStrategy.Approach = "simple"
	if !strings.Contains(TaskAnalysis(a), "Fast path: answer directly") {
		t.Fatal("the simple approach keeps its fast path")
	}
}

func TestSkillsAndContextBodies(t *testing.T) {
	skills := Skills(map[string]string{"zeta": "Zeta body.", "alpha": "Alpha body."})
	if strings.HasPrefix(skills, "## ") || strings.Index(skills, "Alpha body.") > strings.Index(skills, "Zeta body.") {
		t.Fatalf("skills = %q", skills)
	}
	if Skills(nil) != "" || SkillsProgressive(nil) != "" {
		t.Fatal("no skills, no body")
	}
	ctx := Context([]string{"prefers concise answers"}, []string{"ECB — an organization"})
	for _, want := range []string{"Recalled memory:", "prefers concise answers", "Related knowledge:", "ECB"} {
		if !strings.Contains(ctx, want) {
			t.Fatalf("Context lacks %q:\n%s", want, ctx)
		}
	}
	if Context(nil, nil) != "" || strings.Contains(ctx, "## ") {
		t.Fatalf("Context = %q", ctx)
	}
}

func TestWardStep(t *testing.T) {
	if got := WardStep(domain.WardRecommendation{Action: domain.WardUseExisting, WardName: "stock-analysis"}); got != "Ward step: run `karta ward use stock-analysis` to host this run in the recommended ward." {
		t.Fatalf("use_existing = %q", got)
	}
	if got := WardStep(domain.WardRecommendation{Action: domain.WardCreateNew, WardName: "fintech", Archetype: "research"}); !strings.Contains(got, "`karta ward create fintech --json {\"archetype\":\"research\"}`") {
		t.Fatalf("create_new = %q", got)
	}
	if got := WardStep(domain.WardRecommendation{}); got != "" {
		t.Fatalf("nothing recommended = %q", got)
	}
}
