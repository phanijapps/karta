package sysprompt

import (
	"context"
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
	if got := WardStep(domain.WardRecommendation{Action: domain.WardUseExisting, WardName: "stock-analysis"}); got != `Ward step: call ward_use(name="stock-analysis") to host this run in the recommended ward.` {
		t.Fatalf("use_existing = %q", got)
	}
	if got := WardStep(domain.WardRecommendation{Action: domain.WardCreateNew, WardName: "fintech"}); !strings.Contains(got, `ward_create(name="fintech", archetype="generic")`) {
		t.Fatalf("create_new = %q", got)
	}
	if WardStep(domain.WardRecommendation{}) != "" {
		t.Fatal("no recommendation, no step")
	}
}

// TestRosterSectionFills (27): the eino.roster section is the marker the
// engine fills; on the hand build the section is not there at all.
func TestRosterSectionFills(t *testing.T) {
	dir := writeKinds(t, map[string]string{"research.yaml": "- role!: role.md\n- eino.roster: $roster\n"})
	snap := snapWith(map[string]string{"role": "You are Karta."})
	k, _ := LoadKind(dir, "research")
	marker := func() (string, error) { return domain.ToolRosterMarker, nil }
	got, err := k.Render("eino", snap, Inputs{"roster": marker})
	if err != nil || got != "<role>\nYou are Karta.\n</role>\n\n<roster>\n"+domain.ToolRosterMarker+"\n</roster>" {
		t.Fatalf("eino render = %q, %v", got, err)
	}
	tools := []domain.Tool{fakeNamedTool("memory_recall")}
	filled := domain.WithRoster(got, tools, nil)
	if strings.Contains(filled, domain.ToolRosterMarker) || !strings.Contains(filled, "memory_recall") {
		t.Fatalf("filled = %q", filled)
	}
	names := domain.RosterNames(filled)
	if len(names) != 1 || names[0] != "memory_recall" {
		t.Fatalf("RosterNames = %v (the roster section ends at </roster>)", names)
	}
	hand, err := k.Render("einohand", snap, nil)
	if err != nil || hand != "<role>\nYou are Karta.\n</role>" {
		t.Fatalf("hand render = %q, %v", hand, err)
	}
	// Quick Chat on eino: the seeded kind lists eino.roster; the base input
	// (the marker) renders it and WithRoster fills it with the chat plane's
	// tools — 15's advertisement holds on the chat plane too.
	chat := writeKinds(t, map[string]string{"quick_chat.yaml": "- role!: role.md\n- context: $recall\n- eino.roster: $roster\n"})
	r := NewRenderer(chat, "eino", func() registry.Snapshot { return snap }, Inputs{"roster": func() (string, error) { return domain.ToolRosterMarker, nil }})
	out, err := r.Render("quick_chat", Inputs{"recall": func() (string, error) { return "", nil }}, false)
	if err != nil || !strings.Contains(out, "<roster>\n"+domain.ToolRosterMarker+"\n</roster>") {
		t.Fatalf("quick_chat on eino = %q, %v", out, err)
	}
	if filled := domain.WithRoster(out, tools, nil); strings.Contains(filled, domain.ToolRosterMarker) || len(domain.RosterNames(filled)) != 1 {
		t.Fatalf("the chat plane's roster is advertised: %q", filled)
	}
	rh := NewRenderer(chat, "einohand", func() registry.Snapshot { return snap }, nil)
	if out, err := rh.Render("quick_chat", Inputs{"recall": func() (string, error) { return "", nil }}, false); err != nil || strings.Contains(out, "roster") {
		t.Fatalf("quick_chat on the hand build = %q, %v", out, err)
	}
}

type fakeNamedTool string

func (f fakeNamedTool) Name() string { return string(f) }
func (f fakeNamedTool) Def() domain.Def {
	return domain.Def{Name: string(f), Description: "d " + string(f), ParamsJSON: `{"type":"object"}`}
}
func (f fakeNamedTool) Exec(_ context.Context, _ string) domain.Result {
	return domain.Result{Output: "ok"}
}
