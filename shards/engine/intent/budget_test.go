package intent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
)

// TestResearchKindTellsTheBudget (28; one engine since 31): the research
// kind's lines render — the budget told, the engine's protocol from the
// prompt file, no analysis section without an analysis — and the budget
// input is always supplied (a kind listing it never fails for a missing
// supplier when the budget is empty).
func TestResearchKindTellsTheBudget(t *testing.T) {
	dir := t.TempDir()
	kind := "- role!: role.md\n- protocol: hand-research.md\n- budget: $budget\n- skills: $skills\n"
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
	w := newWrapper(wrapSnap())
	w.Cfg.DefaultSteps = 32
	r := sysprompt.NewRenderer(filepath.Join(dir, "k"), snap, nil)
	out, err := r.Render("research", w.promptInputs(context.Background(), "s", "goal"), false)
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
	out, err = r.Render("research", w.promptInputs(context.Background(), "s", "goal"), false)
	if err != nil || strings.Contains(out, "<budget>") {
		t.Fatalf("an empty budget must skip its section: %v\n%s", err, out)
	}
}

// TestBudgetInputNamesTheBudget (28): the budget input states the run's
// step budget — the engine's default (the analyst's complexity budget
// left with the analyst, 38b).
func TestBudgetInputNamesTheBudget(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.Cfg.DefaultSteps = 32
	in := w.promptInputs(context.Background(), "s", "goal")
	if got, _ := in["budget"](); !strings.Contains(got, "Step budget: 32") {
		t.Fatalf("budget input = %q", got)
	}
}
