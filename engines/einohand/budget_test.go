package einohand

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"zbot/shard/engine/providers"
	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

func toolStep(id, cmd string) scriptStep {
	return scriptStep{calls: []schema.ToolCall{{ID: id, Function: schema.FunctionCall{Name: ToolName, Arguments: toolArgs(cmd)}}}}
}

func meteredHarness(t *testing.T, maxSteps int, script ...scriptStep) *harness {
	t.Helper()
	sh := &scriptShell{}
	h := newHarness(t, script...)
	h.tools = []domain.Tool{sh}
	h.hooks = &fakeHooks{}
	base, err := os.MkdirTemp("", "kb-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	h.runDir = func(sessionID string) string { return filepath.Join(base, "runs", sessionID) }
	h.engine = New(Deps{Providers: fakeProviders{}, Store: h.st, MaxSteps: maxSteps, Tools: fakeProvider{tools: h.tools}, RunDir: h.runDir,
		NewModel: func(context.Context, providers.Provider, string, string) (model.ToolCallingChatModel, error) {
			return h.model, nil
		}})
	return h
}

// runToEnd drives the goal and returns the events by kind text.
func runToEnd(t *testing.T, h *harness) (terminal string, steps []string) {
	t.Helper()
	ch, err := h.run(context.Background(), "do it")
	if err != nil {
		t.Fatal(err)
	}
	for ev := range ch {
		if ev.Kind == domain.EventSession {
			terminal = ev.Text
		}
		if ev.Kind == domain.EventAgentStep {
			steps = append(steps, ev.Text)
		}
	}
	return terminal, steps
}

// TestTheModelDecidesToContinue (33): at the step bound the engine asks
// the model — a tool-free checkpoint — and a structured "continue"
// extends the run by the steps it asked for; "finish" ends it with a
// tool-free answer. Every request is told; every decision is on the
// Timeline.
func TestTheModelDecidesToContinue(t *testing.T) {
	h := meteredHarness(t, 2,
		toolStep("c1", "echo one"),
		toolStep("c2", "echo two"),
		scriptStep{text: `{"decision":"continue","additional_iterations":2,"reason":"synthesis left"}`},
		toolStep("c3", "echo three"),
		toolStep("c4", "echo four"),
		scriptStep{text: `{"decision":"finish"}`},
		scriptStep{text: "the answer"})
	terminal, steps := runToEnd(t, h)
	if terminal != "run completed" {
		t.Fatalf("terminal = %q, steps %q", terminal, steps)
	}
	joined := strings.Join(steps, "\n")
	if !strings.Contains(joined, "asked for 2 more steps: synthesis left") || !strings.Contains(joined, "4 of 96") {
		t.Fatalf("the Timeline does not record the grant:\n%s", joined)
	}
	rows, _ := h.st.Replay("s-"+t.Name(), 0, 50)
	last := rows[len(rows)-1]
	if last.Role != "assistant" || last.Content != "the answer" || last.ToolCalls != "" {
		t.Fatalf("the run did not end with the model's answer: %+v", last)
	}
	reqs := h.model.requestsOf()
	if len(reqs) != 7 {
		t.Fatalf("requests = %d, want 7 (4 tools, 2 checkpoints, 1 answer)", len(reqs))
	}
	for _, i := range []int{2, 5, 6} { // the checkpoints and the answer: tool-free, metered
		if len(h.model.toolsOf()[i]) != 0 {
			t.Fatalf("request %d offered %d tools; a checkpoint and the final answer offer none", i+1, len(h.model.toolsOf()[i]))
		}
		last := reqs[i][len(reqs[i])-1].Content
		if !strings.Contains(last, "[step ") {
			t.Fatalf("request %d lacks the meter:\n%s", i+1, last)
		}
	}
	for _, i := range []int{2, 5} {
		if last := reqs[i][len(reqs[i])-1].Content; !strings.Contains(last, checkpointInstruction) {
			t.Fatalf("request %d lacks the checkpoint instruction:\n%s", i+1, last)
		}
	}
	if !strings.Contains(reqs[6][len(reqs[6])-1].Content, finishInstruction) {
		t.Fatalf("the final step's request lacks the finish instruction:\n%s", reqs[6][len(reqs[6])-1].Content)
	}
}

// TestAMalformedCheckpointFinishes (33): a reply that is not the JSON
// decision counts as finish — the run ends with words, never a stop.
func TestAMalformedCheckpointFinishes(t *testing.T) {
	h := meteredHarness(t, 1,
		toolStep("c1", "echo one"),
		scriptStep{text: "sure, let me keep going"},
		scriptStep{text: "what I have so far"})
	terminal, steps := runToEnd(t, h)
	if terminal != "run completed" {
		t.Fatalf("terminal = %q, steps %q", terminal, steps)
	}
	rows, _ := h.st.Replay("s-"+t.Name(), 0, 50)
	if last := rows[len(rows)-1]; last.Role != "assistant" || last.Content != "what I have so far" {
		t.Fatalf("the run did not end with the model's answer: %+v", last)
	}
	if joined := strings.Join(steps, "\n"); !strings.Contains(joined, "did not ask") {
		t.Fatalf("the Timeline does not record the decision:\n%s", joined)
	}
}

// TestAnOutOfRangeRequestFinishes (33): a "continue" with no sane number
// of steps counts as finish.
func TestAnOutOfRangeRequestFinishes(t *testing.T) {
	h := meteredHarness(t, 1,
		toolStep("c1", "echo one"),
		scriptStep{text: `{"decision":"continue","additional_iterations":100,"reason":"greedy"}`},
		scriptStep{text: "what I have"})
	terminal, steps := runToEnd(t, h)
	if terminal != "run completed" || !strings.Contains(strings.Join(steps, "\n"), "did not ask for more steps") {
		t.Fatalf("terminal = %q, steps %q", terminal, steps)
	}
	if last := func() store.Message { rows, _ := h.st.Replay("s-"+t.Name(), 0, 50); return rows[len(rows)-1] }(); last.Content != "what I have" {
		t.Fatalf("the run did not end with the model's answer: %+v", last)
	}
}

// TestTheCeilingCapsTheGrant (33): a request beyond the ceiling is cut
// to it, and at the ceiling the model is not asked again — the final
// answer comes at once.
func TestTheCeilingCapsTheGrant(t *testing.T) {
	old := budgetCeiling
	budgetCeiling = 4
	t.Cleanup(func() { budgetCeiling = old })
	h := meteredHarness(t, 2,
		toolStep("c1", "echo one"),
		toolStep("c2", "echo two"),
		scriptStep{text: `{"decision":"continue","additional_iterations":16,"reason":"plenty left"}`},
		toolStep("c3", "echo three"),
		toolStep("c4", "echo four"),
		scriptStep{text: "at the ceiling"})
	terminal, steps := runToEnd(t, h)
	if terminal != "run completed" {
		t.Fatalf("terminal = %q, steps %q", terminal, steps)
	}
	joined := strings.Join(steps, "\n")
	if !strings.Contains(joined, "asked for 16 more steps: plenty left — granted 2 (4 of 4)") || strings.Count(joined, "asked for") != 1 {
		t.Fatalf("the grant was not cut to the ceiling, or the model was asked twice:\n%s", joined)
	}
	rows, _ := h.st.Replay("s-"+t.Name(), 0, 50)
	if last := rows[len(rows)-1]; last.Content != "at the ceiling" {
		t.Fatalf("the run did not end with the model's answer: %+v", last)
	}
}

// TestThePersonsGrantIsConsumed (33): a grant through the Continue
// endpoint's seam extends the run with no checkpoint; with no live run
// it is the seam's error.
func TestThePersonsGrantIsConsumed(t *testing.T) {
	release := make(chan struct{})
	h := meteredHarness(t, 2,
		toolStep("c1", "echo one"),
		scriptStep{calls: []schema.ToolCall{{ID: "c2", Function: schema.FunctionCall{Name: ToolName, Arguments: toolArgs("echo two")}}}, block: true, release: release},
		toolStep("c3", "echo three"),
		scriptStep{text: "done with the grant"})
	h.engine.deps.MaxSteps = 2
	ch, err := h.run(context.Background(), "do it")
	if err != nil {
		t.Fatal(err)
	}
	// the run is blocked inside step 2: grant three steps through the seam
	granted := make(chan int)
	go func() {
		for {
			n, err := h.engine.ExtendSteps(context.Background(), "s-"+t.Name(), 3)
			if err == nil {
				granted <- n
				return
			}
		}
	}()
	n := <-granted
	close(release)
	var steps []string
	for ev := range ch {
		if ev.Kind == domain.EventAgentStep {
			steps = append(steps, ev.Text)
		}
	}
	if n != 5 {
		t.Fatalf("granted bound = %d, want 5", n)
	}
	if joined := strings.Join(steps, "\n"); !strings.Contains(joined, "granted 3 more steps") {
		t.Fatalf("the Timeline does not record the grant:\n%s", joined)
	}
	for i, req := range h.model.requestsOf() {
		if i > 0 && strings.Contains(req[len(req)-1].Content, checkpointInstruction) {
			t.Fatalf("request %d asked the model although the person granted steps", i+1)
		}
	}
	if _, err := h.engine.ExtendSteps(context.Background(), "no-such-session", 3); err == nil {
		t.Fatal("a grant with no live run must fail")
	}
}

var _ = json.Marshal
