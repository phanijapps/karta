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
	w.Cfg.BypassReason = "the hand build: the model picks its own ward, plan and tools"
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
	if bypassed == nil || bypassed.Status != domain.IntentStatusBypassed || !strings.Contains(bypassed.Reason, "the hand build") {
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

// TestResearchKindTellsTheBudget (28): the seeded research kind's hand
// lines render — the budget told, the hand protocol from the prompt
// file, no analysis section without an analysis — and under eino, where
// the budget input is empty without an analysis, a kind listing it
// renders without a "no supplier" error (the input is always supplied).
func TestResearchKindTellsTheBudget(t *testing.T) {
	dir := t.TempDir()
	hand := "- role!: role.md\n- einohand.protocol: hand-research.md\n- einohand.budget: $budget\n- task_analysis: $task_analysis\n"
	eino := "- role!: role.md\n- eino.budget: $budget\n- task_analysis: $task_analysis\n"
	for name, kind := range map[string]string{"hand": hand, "eino": eino} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "research.yaml"), []byte(kind), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prompts := map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}, "hand-research": {Name: "hand-research", Raw: "Wards are optional. Do the work by script."}}
	snap := func() registry.Snapshot {
		s := snapFn(wrapSnap())()
		s.Prompts = prompts
		return s
	}
	w := newWrapper(&fakeCompleter{}, wrapSnap(), nil)
	w.Cfg.DefaultSteps = 32
	cases := []struct{ engine, kindDir, want string }{
		{"einohand", filepath.Join(dir, "hand"), "<budget>\nStep budget: 32 steps.\n</budget>"},
		{"eino", filepath.Join(dir, "eino"), ""},
	}
	for _, c := range cases {
		engine, kindDir, want := c.engine, c.kindDir, c.want
		r := sysprompt.NewRenderer(kindDir, engine, snap, nil)
		out, err := r.Render("research", w.promptInputs(context.Background(), "goal", domain.IntentAnalysis{}), false)
		if err != nil {
			t.Fatalf("%s: %v", engine, err)
		}
		if want != "" && !strings.Contains(out, want) {
			t.Fatalf("%s: the budget is not told: %q in %q", engine, want, out)
		}
		if engine == "einohand" && !strings.Contains(out, "<protocol>\nWards are optional. Do the work by script.\n</protocol>") {
			t.Fatalf("the hand protocol is not rendered:\n%s", out)
		}
		if strings.Contains(out, "<task_analysis>") || strings.Contains(out, "<budget></budget>") {
			t.Fatalf("%s: an empty section rendered:\n%s", engine, out)
		}
	}
}

// TestBudgetInputNamesTheBudget (28): the budget input states the run's
// step budget — the analysis's when there is one, the default when
// analysis is off.
func TestBudgetInputNamesTheBudget(t *testing.T) {
	w := newWrapper(&fakeCompleter{}, wrapSnap(), nil)
	w.Cfg.DefaultSteps = 32
	in := w.promptInputs(context.Background(), "goal", domain.IntentAnalysis{})
	if got, _ := in["budget"](); !strings.Contains(got, "Step budget: 32") {
		t.Fatalf("budget input without analysis = %q", got)
	}
	in = w.promptInputs(context.Background(), "goal", domain.IntentAnalysis{Complexity: domain.ComplexityL})
	if got, _ := in["budget"](); !strings.Contains(got, "16") {
		t.Fatalf("budget input with complexity L = %q", got)
	}
}
