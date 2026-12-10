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

// TestKartaSkillSearch (35): `karta skill search QUERY` answers with the
// ranked rows — the skill whose semantic field matches leads over one
// whose name does not; no match says so; help carries the verb.
func TestKartaSkillSearch(t *testing.T) {
	sh := &scriptShell{}
	h := newHarness(t,
		scriptStep{calls: []schema.ToolCall{{ID: "c1", Function: schema.FunctionCall{Name: ToolName, Arguments: toolArgs(`karta skill search "market data"`)}}}},
		scriptStep{text: "done"})
	h.tools = []domain.Tool{sh}
	h.hooks = &fakeHooks{}
	base, err := os.MkdirTemp("", "ks-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	h.runDir = func(sessionID string) string { return base }
	h.start()
	h.engine.deps.SkillsForSession = func(string) []registry.SkillEntry {
		return []registry.SkillEntry{
			{Name: "alpha", Description: "Nothing about markets.", Location: "/s/alpha/SKILL.md", Source: "user"},
			{Name: "yfinance-market-analysis", Description: "yfinance workflows.", SemanticMeaning: "market data pulls", Location: "/s/y/SKILL.md", Source: "user"},
		}
	}
	ch, err := h.engine.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-" + t.Name(), Goal: "find one", Model: "fake/m"})
	if err != nil {
		t.Fatal(err)
	}
	var out string
	for ev := range ch {
		if ev.Kind == domain.EventToolCall && ev.ToolCall != nil && ev.ToolCall.Tool == "skill_search" {
			out = ev.ToolCall.Output
		}
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "- yfinance-market-analysis: ") {
		t.Fatalf("karta skill search = %q", out)
	}
	// no match: said so, and the rows are still listed by `skill list`
	none := (&skillSearchTool{rows: func() []registry.SkillEntry {
		return []registry.SkillEntry{{Name: "alpha", Description: "d", Location: "/s"}}
	}}).Exec(context.Background(), `{"query":"quantum"}`)
	if !strings.Contains(none.Output, "No skill matches") {
		t.Fatalf("no match = %q", none.Output)
	}
	if hlp := helpForVerb([]domain.Tool{&skillListTool{}, &skillSearchTool{}}, "skill"); !strings.Contains(hlp.output, "karta skill search") || !strings.Contains(hlp.output, "karta skill list") {
		t.Fatalf("karta help skill = %q", hlp.output)
	}
	if hlp := helpForVerb([]domain.Tool{&skillSearchTool{}}, "skill search"); !strings.Contains(hlp.output, "QUERY") {
		t.Fatalf("karta help skill search = %q", hlp.output)
	}
}
