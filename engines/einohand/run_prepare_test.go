package einohand

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"

	"zbot/engine/einohand/lib/providers"
	"zbot/engine/einohand/lib/registry"
	"zbot/engine/einohand/lib/store"
	"zbot/engine/einohand/lib/sysprompt"
	"zbot/zh/domain"
)

func TestRootPrepWardOrderLocalPolicyAndPromptFiltering(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "prep.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	var enteredWard string
	var titled string
	var recallLimit int
	var seenPrompt string
	mcpReads := 0
	noSkills := false

	snap := registry.Snapshot{Agents: map[string]registry.AgentSpec{
		"markets": {
			Name:              "markets",
			Ward:              "equities",
			MaxSteps:          12,
			MemoryRecallLimit: 5,
			Skills:            &noSkills,
			MCPs:              []string{"alpha"},
			SystemPrompt:      "Markets specialist.",
		},
	}}
	fm := &fakeModel{script: []scriptStep{{text: "done"}}}
	eng := New(Deps{
		Providers: fakeProviders{},
		Store:     st,
		Snapshot:  func() registry.Snapshot { return snap },
		NewModel: func(context.Context, providers.Provider, string, string) (model.ToolCallingChatModel, error) {
			return fm, nil
		},
		RunPrep: &RootPrep{
			WardLocalOnly: func(w string) (bool, error) { return w == "equities", nil },
			ModelIsLocal:  func(m string) bool { return m == "local/m" },
			EnsureWard: func(_ context.Context, _, ward string) error {
				enteredWard = ward
				return nil
			},
			TitleSession: func(_, title string) { titled = title },
			Recall: func(_ context.Context, _ string, limit int) ([]string, []string) {
				recallLimit = limit
				return []string{"shared memory hit"}, nil
			},
			MCPServers: func() []sysprompt.MCPServer {
				mcpReads++
				return []sysprompt.MCPServer{{Name: "alpha"}, {Name: "beta"}}
			},
			RenderKind: func(_ string, inputs sysprompt.Inputs, _ bool) (string, error) {
				r, _ := inputs["recall"]()
				m, _ := inputs["mcp"]()
				b, _ := inputs["budget"]()
				seenPrompt = strings.Join([]string{r, m, b}, "\n")
				return seenPrompt, nil
			},
		},
	})

	// Cloud model against local-only ward must fail BEFORE EnsureWard mutates state.
	if _, err := eng.RunGoal(t.Context(), domain.GoalRequest{
		SessionID: "s-cloud",
		Goal:      "$markets analyze Q3",
		Model:     "cloud/gpt",
	}); err == nil || enteredWard != "" {
		t.Fatalf("cloud model must fail before EnsureWard: err=%v enteredWard=%q", err, enteredWard)
	}

	// Local model succeeds, enters ward, honors recall limit, filters MCP section, and auto-titles.
	ch, err := eng.RunGoal(t.Context(), domain.GoalRequest{
		SessionID: "s-local",
		Goal:      "$markets Analyze Q3 Earnings!",
		Model:     "local/m",
	})
	if err != nil {
		t.Fatalf("RunGoal($markets): %v", err)
	}
	for range ch {
	}
	if enteredWard != "equities" {
		t.Fatalf("expected ward equities, got %q", enteredWard)
	}
	if recallLimit != 5 {
		t.Fatalf("expected recall limit 5, got %d", recallLimit)
	}
	if titled != "analyze q3 earnings" {
		t.Fatalf("expected auto-title 'analyze q3 earnings', got %q", titled)
	}
	if !strings.Contains(seenPrompt, "alpha") || strings.Contains(seenPrompt, "beta") || !strings.Contains(seenPrompt, "Step budget: 12") {
		t.Fatalf("prompt filtering mismatch:\n%s", seenPrompt)
	}
	if mcpReads != 1 {
		t.Fatalf("expected MCPServers called once (lazily), got %d", mcpReads)
	}
}
