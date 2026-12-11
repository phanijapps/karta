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

// TestARetiredInputRendersNothing (38b, verify round): a research kind
// that still lists the analyst's inputs (`task_analysis`, `ward_step`)
// renders without them and without an error — the daemon supplies them
// as empty; the kind migration (`migrateRetiredInputs`) removes the lines once.
func TestARetiredInputRendersNothing(t *testing.T) {
	dir := t.TempDir()
	kind := "- role!: role\n- context: $recall\n- task_analysis: $task_analysis\n- ward_step: $ward_step\n- skills: $skills\n"
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte(kind), 0o644); err != nil {
		t.Fatal(err)
	}
	withRole := func() registry.Snapshot {
		s := wrapSnap()
		s.Prompts = map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}}
		return s
	}
	w := newWrapper(wrapSnap())
	w.Cfg.RenderResearch = func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
		return sysprompt.NewRenderer(dir, withRole, nil).Render("research", inputs, dynamicOnly)
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-retired", Goal: "research the weather"}); err != nil {
		t.Fatalf("a kind with the retired inputs must still render: %v", err)
	}
	sp := w.Engine.(*fakeEngine).lastReq.SystemPrompt
	if strings.Contains(sp, "<task_analysis>") || strings.Contains(sp, "<ward_step>") || !strings.Contains(sp, "<role>") {
		t.Fatalf("the prompt:\n%s", sp)
	}
}
