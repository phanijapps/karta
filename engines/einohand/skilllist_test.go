package einohand

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

// TestKartaSkillList (34): `karta skill list` answers with the session's
// skill rows — name, description, path — from the index; with none it
// says so; it is in every run's inventory unless an agent narrows it.
func TestKartaSkillList(t *testing.T) {
	sh := &scriptShell{}
	h := newHarness(t,
		scriptStep{calls: []schema.ToolCall{{ID: "c1", Function: schema.FunctionCall{Name: ToolName, Arguments: toolArgs("karta skill list")}}}},
		scriptStep{text: "done"})
	h.tools = []domain.Tool{sh}
	h.hooks = &fakeHooks{}
	base, err := os.MkdirTemp("", "kl-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	h.runDir = func(sessionID string) string { return base }
	h.start()
	h.engine.deps.SkillsForSession = func(sessionID string) []registry.SkillEntry {
		return []registry.SkillEntry{{Name: "alpha", Description: "Does alpha.", Location: "/skills/alpha/SKILL.md", Source: "user"}}
	}
	ch, err := h.engine.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-" + t.Name(), Goal: "list them", Model: "fake/m"})
	if err != nil {
		t.Fatal(err)
	}
	var out string
	for ev := range ch {
		if ev.Kind == domain.EventToolCall && ev.ToolCall != nil && ev.ToolCall.Tool == "skill_list" {
			out = ev.ToolCall.Output
		}
	}
	// a list keeps the plain sentence: no pointer to the search (35c)
	if !strings.Contains(out, "- alpha: Does alpha. (/skills/alpha/SKILL.md)") || !strings.HasPrefix(out, "Instructions the person keeps") || strings.Contains(out, "skill search") {
		t.Fatalf("karta skill list = %q", out)
	}
	// the verb is in the help
	if hlp := helpText([]domain.Tool{&skillListTool{}}, nil); !strings.Contains(hlp, "karta skill list") {
		t.Fatalf("help lacks the verb:\n%s", hlp)
	}
	// the family asks for its verb; `help skill` lists it
	if r := helpForVerb([]domain.Tool{&skillListTool{}}, nil, "skill"); strings.Contains(r.output, "not available") || !strings.Contains(r.output, "karta skill list") {
		t.Fatalf("karta help skill = %q", r.output)
	}
	// none: said so
	none := (&skillListTool{rows: nil}).Exec(context.Background(), "")
	if !strings.Contains(none.Output, "No skills") {
		t.Fatalf("no rows = %q", none.Output)
	}
}
