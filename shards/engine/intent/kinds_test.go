package intent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// TestResearchKindThroughTheWrapper (27): a root run's system prompt is
// the research kind — the role section first, then the dynamic inputs in
// the kind's order, each as a tag — and a broken kind fails the run
// before the analysis spends a model call.
func TestResearchKindThroughTheWrapper(t *testing.T) {
	t.Run("the kind, in order", func(t *testing.T) {
		fc := &fakeCompleter{responses: []string{wrapperContract}}
		w := newWrapper(fc, wrapSnap(), []WardInfo{{Name: "stock-analysis", Scope: "equity research"}})
		w.SkillRows = skillRows
		evs, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"})
		if err != nil {
			t.Fatalf("RunGoal: %v", err)
		}
		for range evs {
		}
		eng := w.Engine.(*fakeEngine)
		eng.mu.Lock()
		sp := eng.lastReq.SystemPrompt
		eng.mu.Unlock()
		tags := []string{"<role>\nI am Karta.\n</role>", "<context>", "</context>", "<task_analysis>", "</task_analysis>", "<ward_step>", "</ward_step>", "<skills>", "</skills>"}
		last := -1
		for _, tag := range tags {
			i := strings.Index(sp, tag)
			if i < 0 || i < last {
				t.Fatalf("%q missing or out of order in:\n%s", tag, sp)
			}
			last = i
		}
		for _, line := range strings.Split(sp, "\n") {
			if strings.HasPrefix(line, "## ") {
				t.Fatalf("no section heading rides the kind (tags are the headings): %q", line)
			}
		}
	})
	t.Run("a broken kind fails before the analysis call", func(t *testing.T) {
		fc := &fakeCompleter{responses: []string{wrapperContract}}
		w := newWrapper(fc, wrapSnap(), nil)
		w.Cfg.RenderResearch = func(sysprompt.Inputs, bool) (string, error) {
			return "", errors.New("kind research: required file config/prompts/role.md is missing")
		}
		if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"}); err == nil {
			t.Fatal("a broken kind must fail the run")
		}
		fc.mu.Lock()
		calls := fc.calls
		fc.mu.Unlock()
		if calls != 0 {
			t.Fatalf("the analysis ran %d time(s) on a broken kind; the check must come first", calls)
		}
	})
}

// TestAllDynamicResearchKindServesAgentRuns (27, review P2-5): a research
// kind with no static section is valid for agent-named runs (dynamic
// only) — the pre-analysis check must not fail it.
func TestAllDynamicResearchKindServesAgentRuns(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte("- context: $recall\n- task_analysis: $task_analysis\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fc := &fakeCompleter{responses: []string{wrapperContract}}
	w := newWrapper(fc, wrapSnap(), nil)
	r := sysprompt.NewRenderer(dir, snapFn(wrapSnap()), nil)
	w.Cfg.RenderResearch = func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
		return r.Render("research", inputs, dynamicOnly)
	}
	evs, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel", Agent: "research-agent"})
	if err != nil {
		t.Fatalf("an all-dynamic kind must serve an agent run: %v", err)
	}
	for range evs {
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"}); err == nil {
		t.Fatal("a root run on an all-dynamic kind renders nothing and must fail")
	}
}

// TestAgentRunGetsDynamicSectionsOnly (27): an agent-named run receives
// the research kind's dynamic sections alone — the engine appends them to
// the agent's own body, the agent's identity is never replaced.
func TestAgentRunGetsDynamicSectionsOnly(t *testing.T) {
	fc := &fakeCompleter{responses: []string{wrapperContract}}
	w := newWrapper(fc, wrapSnap(), []WardInfo{{Name: "stock-analysis"}})
	w.SkillRows = skillRows
	evs, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel", Agent: "research-agent"})
	if err != nil {
		t.Fatalf("RunGoal: %v", err)
	}
	for range evs {
	}
	eng := w.Engine.(*fakeEngine)
	eng.mu.Lock()
	sp := eng.lastReq.SystemPrompt
	eng.mu.Unlock()
	if strings.Contains(sp, "<role>") || strings.Contains(sp, "I am Karta.") {
		t.Fatalf("an agent run must not carry the root persona:\n%s", sp)
	}
	for _, want := range []string{"<context>", "<task_analysis>", "<ward_step>", "<skills>"} {
		if !strings.Contains(sp, want) {
			t.Fatalf("agent run missing %q:\n%s", want, sp)
		}
	}
	if !strings.HasPrefix(sp, "<context>") {
		t.Fatalf("the dynamic-only prompt starts with the first dynamic tag:\n%s", sp)
	}
}

// TestAnalystKindPlanProtocol (27): the analyst's prompt is the
// intent_analysis kind — the rubric body the candidate chain renders and
// the plan protocol from the seeded intent-plan.md, the embedded paragraph
// when the file is absent — each as a tag, in the kind's order.
func TestAnalystKindPlanProtocol(t *testing.T) {
	systemOf := func(t *testing.T, a *Analyzer) string {
		t.Helper()
		fc := &fakeCompleter{responses: []string{validContract}}
		a.Completer = fc
		if _, err := a.Analyze(context.Background(), "goal", Packet{}, "p", "m", Limits{}); err != nil {
			t.Fatalf("Analyze: %v", err)
		}
		fc.mu.Lock()
		defer fc.mu.Unlock()
		return fc.lastSystem
	}
	t.Run("the file's plan protocol", func(t *testing.T) {
		snap := func() registry.Snapshot {
			return registry.Snapshot{Prompts: map[string]registry.Prompt{"intent-plan": {Name: "intent-plan", Raw: "OWNER EDIT: include plan_steps, max 8."}}}
		}
		got := systemOf(t, &Analyzer{Snapshot: snap})
		if !strings.Contains(got, "<plan_protocol>\nOWNER EDIT: include plan_steps, max 8.\n</plan_protocol>") || strings.Contains(got, PlanProtocol) {
			t.Fatalf("system =\n%s", got)
		}
	})
	t.Run("absent, the embedded paragraph", func(t *testing.T) {
		got := systemOf(t, &Analyzer{Snapshot: func() registry.Snapshot { return registry.Snapshot{} }})
		if !strings.Contains(got, "<plan_protocol>\n"+PlanProtocol+"\n</plan_protocol>") {
			t.Fatalf("system =\n%s", got)
		}
	})
	t.Run("a broken kind falls back to the two tags and says so", func(t *testing.T) {
		var degraded []string
		got := systemOf(t, &Analyzer{Snapshot: func() registry.Snapshot { return registry.Snapshot{} },
			OnPromptDegraded: func(err error) { degraded = append(degraded, err.Error()) },
			RenderPrompt:     func(sysprompt.Inputs) (string, error) { return "", errors.New("kind intent_analysis: broken") }})
		if !strings.HasPrefix(got, "<rubric>") || !strings.Contains(got, "<plan_protocol>\n"+PlanProtocol+"\n</plan_protocol>") {
			t.Fatalf("fallback = %s", got)
		}
		if len(degraded) != 1 || !strings.Contains(degraded[0], "intent_analysis: broken") {
			t.Fatalf("the degrade must be reported, got %v", degraded)
		}
	})
	t.Run("the kind decides the shape and order", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "intent_analysis.yaml"), []byte("- plan_protocol!: role.md\n- rubric: $rubric\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		snap := func() registry.Snapshot {
			return registry.Snapshot{Prompts: map[string]registry.Prompt{"role": {Name: "role", Raw: "You are the analyst."}}}
		}
		r := sysprompt.NewRenderer(dir, snap, nil)
		got := systemOf(t, &Analyzer{Snapshot: snap, RenderPrompt: func(inputs sysprompt.Inputs) (string, error) { return r.Render("intent_analysis", inputs, false) }})
		if !strings.HasPrefix(got, "<plan_protocol>\nYou are the analyst.\n</plan_protocol>\n\n<rubric>") {
			t.Fatalf("system =\n%s", got)
		}
	})
}

// skillRows is the index as the tests' wrapper sees it: one skill.
func skillRows(string) []registry.SkillEntry {
	return []registry.SkillEntry{{Name: "clean-code", Description: "Pragmatic coding standards.", Location: "/skills/clean-code/SKILL.md"}}
}
