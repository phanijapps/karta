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

// TestWardStepInSection (20; one engine since 31): the research kind's
// `ward_step: $ward_step` renders the engine's own verb (`karta ward use …`)
// from the analysis's recommendation, and nothing without one.
func TestWardStepInSection(t *testing.T) {
	dir := t.TempDir()
	kind := "- role!: role.md\n- context: $recall\n- task_analysis: $task_analysis\n- ward_step: $ward_step\n"
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte(kind), 0o644); err != nil {
		t.Fatal(err)
	}
	analysis := domain.IntentAnalysis{PrimaryIntent: "research",
		WardRecommendation: domain.WardRecommendation{Action: domain.WardUseExisting, WardName: "stock-analysis"}}
	for name, an := range map[string]domain.IntentAnalysis{"a recommendation": analysis, "none": {PrimaryIntent: "research"}} {
		w := newWrapper(&fakeCompleter{}, wrapSnap(), []WardInfo{{Name: "stock-analysis"}})
		withRole := func() registry.Snapshot {
			snap := snapFn(wrapSnap())()
			snap.Prompts = map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}}
			return snap
		}
		r := sysprompt.NewRenderer(dir, withRole, nil)
		w.Cfg.RenderResearch = func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
			return r.Render("research", inputs, dynamicOnly)
		}
		out, err := w.Cfg.RenderResearch(w.promptInputs(context.Background(), "s", "goal", an), false)
		if err != nil {
			t.Fatal(err)
		}
		want := "<ward_step>\nWard step: run `karta ward use stock-analysis` to host this run in the recommended ward.\n</ward_step>"
		if name == "a recommendation" {
			if !strings.Contains(out, want) {
				t.Fatalf("the ward step is not rendered:\n%s", out)
			}
		} else if strings.Contains(out, "<ward_step>") {
			t.Fatalf("a ward step without a recommendation:\n%s", out)
		}
	}
}
