package intent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// TestResearchKindThroughTheWrapper (27): a root run's system prompt is
// the research kind — the role section first, then the dynamic inputs in
// the kind's order, each as a tag — and a broken kind fails the run
// before the analysis spends a model call.
func TestResearchKindThroughTheWrapper(t *testing.T) {
	t.Run("the kind, in order", func(t *testing.T) {
		w := newWrapper(wrapSnap())
		w.SkillRows = skillRows
		evs, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"})
		if err != nil {
			t.Fatalf("RunGoal: %v", err)
		}
		for range evs {
		}
		eng := w.Engine.(*fakeEngine)
		eng.mu.Lock()
		sp := eng.lastReq.SystemPrompt
		eng.mu.Unlock()
		tags := []string{"<role>\nI am Karta.\n</role>", "<context>", "</context>", "<skills>", "</skills>"}
		last := -1
		for _, tag := range tags {
			i := strings.Index(sp, tag)
			if i < 0 || i < last {
				t.Fatalf("%q missing or out of order in:\n%s", tag, sp)
			}
			last = i
		}
		for _, line := range strings.Split(sp, "\n") {
			if strings.HasPrefix(line, "## ") {
				t.Fatalf("no section heading rides the kind (tags are the headings): %q", line)
			}
		}
	})
	t.Run("a broken kind fails the run", func(t *testing.T) {
		w := newWrapper(wrapSnap())
		w.Cfg.RenderResearch = func(sysprompt.Inputs, bool) (string, error) {
			return "", errors.New("kind research: required file config/prompts/role.md is missing")
		}
		if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"}); err == nil {
			t.Fatal("a broken kind must fail the run")
		}
	})
}

// TestAllDynamicResearchKindServesAgentRuns (27, review P2-5): a research
// kind with no static section is valid for agent-named runs (dynamic
// only) — the pre-analysis check must not fail it.
func TestAllDynamicResearchKindServesAgentRuns(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte("- context: $recall\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := newWrapper(wrapSnap())
	r := sysprompt.NewRenderer(dir, snapFn(wrapSnap()), nil)
	w.Cfg.RenderResearch = func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
		return r.Render("research", inputs, dynamicOnly)
	}
	evs, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel", Agent: "research-agent"})
	if err != nil {
		t.Fatalf("an all-dynamic kind must serve an agent run: %v", err)
	}
	for range evs {
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"}); err == nil {
		t.Fatal("a root run on an all-dynamic kind renders nothing and must fail")
	}
}

// TestAgentRunGetsDynamicSectionsOnly (27): an agent-named run receives
// the research kind's dynamic sections alone — the engine appends them to
// the agent's own body, the agent's identity is never replaced.
func TestAgentRunGetsDynamicSectionsOnly(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.SkillRows = skillRows
	evs, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel", Agent: "research-agent"})
	if err != nil {
		t.Fatalf("RunGoal: %v", err)
	}
	for range evs {
	}
	eng := w.Engine.(*fakeEngine)
	eng.mu.Lock()
	sp := eng.lastReq.SystemPrompt
	eng.mu.Unlock()
	if strings.Contains(sp, "<role>") || strings.Contains(sp, "I am Karta.") {
		t.Fatalf("an agent run must not carry the root persona:\n%s", sp)
	}
	for _, want := range []string{"<context>", "<skills>"} {
		if !strings.Contains(sp, want) {
			t.Fatalf("agent run missing %q:\n%s", want, sp)
		}
	}
	if !strings.HasPrefix(sp, "<context>") {
		t.Fatalf("the dynamic-only prompt starts with the first dynamic tag:\n%s", sp)
	}
}

// skillRows is the index as the tests' wrapper sees it: one skill.
func skillRows(string) []registry.SkillEntry {
	return []registry.SkillEntry{{Name: "clean-code", Description: "Pragmatic coding standards.", Location: "/skills/clean-code/SKILL.md"}}
}
