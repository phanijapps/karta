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

// TestWardStepPerEngine (20): the research kind names each engine-prefixed
// ward verb — `ward_use(...)` under `eino.`, `karta ward use …` under
// `einohand.` — each rendered only for the engine it names (one engine
// since 30; the prefixes go with 31).
func TestWardStepPerEngine(t *testing.T) {
	dir := t.TempDir()
	kind := "- role!: role.md\n- context: $recall\n- task_analysis: $task_analysis\n- eino.ward_step: $ward_step\n- einohand.ward_step: $karta_ward_step\n- skills: $skills\n"
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte(kind), 0o644); err != nil {
		t.Fatal(err)
	}
	analysis := domain.IntentAnalysis{PrimaryIntent: "research",
		WardRecommendation: domain.WardRecommendation{Action: domain.WardUseExisting, WardName: "stock-analysis"}}
	for engine, want := range map[string]string{"eino": `ward_use(name="stock-analysis")`, "einohand": "`karta ward use stock-analysis`"} {
		w := newWrapper(&fakeCompleter{}, wrapSnap(), []WardInfo{{Name: "stock-analysis"}})
		withRole := func() registry.Snapshot {
			snap := snapFn(wrapSnap())()
			snap.Prompts = map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}}
			return snap
		}
		r := sysprompt.NewRenderer(dir, engine, withRole, nil)
		w.Cfg.RenderResearch = func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
			return r.Render("research", inputs, dynamicOnly)
		}
		sp, err := w.Cfg.RenderResearch(w.promptInputs(context.Background(), "goal", analysis), false)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(sp, "<ward_step>") || !strings.Contains(sp, want) {
			t.Fatalf("%s: prompt lacks %q:\n%s", engine, want, sp)
		}
		if strings.Count(sp, "<ward_step>") != 1 {
			t.Fatalf("%s: one ward step per engine:\n%s", engine, sp)
		}
	}
	// the one engine's own wording, straight from the builder
	if got := sysprompt.KartaWardStep(domain.WardRecommendation{Action: domain.WardCreateNew, WardName: "fresh"}); !strings.Contains(got, "`karta ward create fresh --json {\"archetype\":\"generic\"}`") {
		t.Fatalf("create wording = %q", got)
	}
}
