package intent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// TestAnalysisOffSkipsTheAnalyst (28): with analysis off the wrapper never
// calls the analyst, emits the typed bypass with the configured reason,
// and hands the engine the goal unbudgeted by an analysis (MaxSteps 0 =
// the engine's default).
func TestAnalysisOffSkipsTheAnalyst(t *testing.T) {
	fc := &fakeCompleter{responses: []string{wrapperContract}}
	w := newWrapper(fc, wrapSnap(), []WardInfo{{Name: "stock-analysis"}})
	w.Cfg.Enabled = false
	w.Cfg.BypassReason = "the one engine: the model picks its own ward, plan and tools"
	w.Cfg.DefaultSteps = 32
	var titled string
	w.Cfg.TitleSession = func(_, title string) { titled = title }
	ch, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-off", Goal: "research the wiki\nwith the journal", Model: "fake/m"})
	if err != nil {
		t.Fatal(err)
	}
	var bypassed *domain.IntentAnalysisPayload
	for ev := range ch {
		if ev.IntentAnalysis != nil {
			bypassed = ev.IntentAnalysis
		}
	}
	fc.mu.Lock()
	calls := fc.calls
	fc.mu.Unlock()
	if calls != 0 {
		t.Fatalf("the analyst was called %d time(s) with analysis off", calls)
	}
	if bypassed == nil || bypassed.Status != domain.IntentStatusBypassed || !strings.Contains(bypassed.Reason, "the one engine") {
		t.Fatalf("bypass = %+v", bypassed)
	}
	eng := w.Engine.(*fakeEngine)
	eng.mu.Lock()
	maxSteps := eng.lastReq.MaxSteps
	eng.mu.Unlock()
	if maxSteps != 0 {
		t.Fatalf("MaxSteps = %d; an unbudgeted run hands the engine 0 (its default)", maxSteps)
	}
	if titled != "research the wiki" {
		t.Fatalf("without an analysis the session is titled from the goal's first line; titled = %q", titled)
	}
}

// TestResearchKindTellsTheBudget (28; one engine since 31): the research
// kind's lines render — the budget told, the engine's protocol from the
// prompt file, no analysis section without an analysis — and the budget
// input is always supplied (a kind listing it never fails for a missing
// supplier when the budget is empty).
func TestResearchKindTellsTheBudget(t *testing.T) {
	dir := t.TempDir()
	kind := "- role!: role.md\n- protocol: hand-research.md\n- budget: $budget\n- task_analysis: $task_analysis\n- skills: $skills\n"
	if err := os.MkdirAll(filepath.Join(dir, "k"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "k", "research.yaml"), []byte(kind), 0o644); err != nil {
		t.Fatal(err)
	}
	prompts := map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}, "hand-research": {Name: "hand-research", Raw: "Wards are optional. Do the work by script."}}
	snap := func() registry.Snapshot {
		s := snapFn(wrapSnap())()
		s.Prompts = prompts
		return s
	}
	w := newWrapper(&fakeCompleter{}, wrapSnap(), nil)
	w.Cfg.DefaultSteps = 32
	r := sysprompt.NewRenderer(filepath.Join(dir, "k"), snap, nil)
	out, err := r.Render("research", w.promptInputs(context.Background(), "s", "goal", domain.IntentAnalysis{}), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<budget>\nStep budget: 32 steps.\n</budget>", "<protocol>\nWards are optional. Do the work by script.\n</protocol>"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the prompt lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<task_analysis>") || strings.Contains(out, "<skills>") || strings.Contains(out, "<budget></budget>") {
		t.Fatalf("an empty section rendered:\n%s", out)
	}
	// the budget input empty (no default configured): supplied, the section skipped
	w.Cfg.DefaultSteps = 0
	out, err = r.Render("research", w.promptInputs(context.Background(), "s", "goal", domain.IntentAnalysis{}), false)
	if err != nil || strings.Contains(out, "<budget>") {
		t.Fatalf("an empty budget must skip its section: %v\n%s", err, out)
	}
}

// TestBudgetInputNamesTheBudget (28): the budget input states the run's
// step budget — the analysis's when there is one, the default when
// analysis is off.
func TestBudgetInputNamesTheBudget(t *testing.T) {
	w := newWrapper(&fakeCompleter{}, wrapSnap(), nil)
	w.Cfg.DefaultSteps = 32
	in := w.promptInputs(context.Background(), "s", "goal", domain.IntentAnalysis{})
	if got, _ := in["budget"](); !strings.Contains(got, "Step budget: 32") {
		t.Fatalf("budget input without analysis = %q", got)
	}
	in = w.promptInputs(context.Background(), "s", "goal", domain.IntentAnalysis{Complexity: domain.ComplexityL})
	if got, _ := in["budget"](); !strings.Contains(got, "16") {
		t.Fatalf("budget input with complexity L = %q", got)
	}
}
