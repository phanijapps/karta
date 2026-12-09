package intent

import (
	"context"
	"strings"
	"testing"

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
	ch, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-off", Goal: "research the wiki", Model: "fake/m"})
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
