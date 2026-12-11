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

// TestWrapperRendersMCPServers (36): the research kind's <mcp> section
// lists the configured MCP servers — one line each — from the seam the
// composition root supplies; with none the section is skipped, as every
// empty input is.
func TestWrapperRendersMCPServers(t *testing.T) {
	dir := t.TempDir()
	kind := "- role!: role\n- context: $recall\n- skills: $skills\n- mcp: $mcp\n"
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte(kind), 0o644); err != nil {
		t.Fatal(err)
	}
	withRole := func() registry.Snapshot {
		s := wrapSnap()
		s.Prompts = map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}}
		return s
	}
	r := sysprompt.NewRenderer(dir, withRole, nil)
	for _, tc := range []struct {
		name    string
		servers []sysprompt.MCPServer
		want    string
	}{
		{"listed", []sysprompt.MCPServer{{Name: "brave-mcp", Purpose: "Web search"}}, "- brave-mcp — Web search"},
		{"none", nil, ""},
	} {
		fc := &fakeCompleter{responses: []string{wrapperContract}}
		w := newWrapper(fc, wrapSnap(), nil)
		w.Cfg.RenderResearch = func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
			return r.Render("research", inputs, dynamicOnly)
		}
		if tc.servers != nil {
			servers := tc.servers
			w.MCPServers = func() []sysprompt.MCPServer { return servers }
		}
		if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-" + tc.name, Goal: "research the weather"}); err != nil {
			t.Fatalf("%s: RunGoal: %v", tc.name, err)
		}
		eng := w.Engine.(*fakeEngine)
		eng.mu.Lock()
		sp := eng.lastReq.SystemPrompt
		eng.mu.Unlock()
		if !strings.Contains(sp, tc.want) || strings.Contains(sp, "<mcp>") != (tc.servers != nil) {
			t.Fatalf("%s: prompt lacks %q:\n%s", tc.name, tc.want, sp)
		}
	}
}

// TestWrapperReadsMCPServersOnlyForTheSection (36, round 1): the roster
// seam is a reconcile, not a free read — a kind without the `mcp` line
// never asks for it.
func TestWrapperReadsMCPServersOnlyForTheSection(t *testing.T) {
	fc := &fakeCompleter{responses: []string{wrapperContract}}
	w := newWrapper(fc, wrapSnap(), nil) // the test kind lists no mcp section
	calls := 0
	w.MCPServers = func() []sysprompt.MCPServer { calls++; return nil }
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-lazy", Goal: "research the weather"}); err != nil {
		t.Fatalf("RunGoal: %v", err)
	}
	if calls != 0 {
		t.Fatalf("the roster seam was read %d time(s) for a kind without the section", calls)
	}
}
