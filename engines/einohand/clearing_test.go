package einohand

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"

	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

// TestJunkIsClearedBeforeTheBound (39): a run whose tool results fill the
// context clears the OLDEST of them — in the request only — and goes on,
// where the base failed on the input guard ("model input budget
// exceeded"); the newest results stay; the event is on the Timeline.
func TestJunkIsClearedBeforeTheBound(t *testing.T) {
	// every shell result is ~3000 bytes (≈ 1000 tokens) — the junk
	big := "head -c 3000 /dev/zero | tr '\\0' x"
	h := meteredHarness(t, 32,
		toolStep("c1", big), toolStep("c2", big), toolStep("c3", big),
		toolStep("c4", big), toolStep("c5", big), toolStep("c6", big),
		scriptStep{text: "all done"},
	)
	h.engine.deps.InputBudget = func(_, _ string) int { return 6000 } // tokens: the sixth request (≈17 KB ≈ 5.8k + the tool definition) fits; the seventh (≈21 KB ≈ 7k) fails the guard
	terminal, _ := runToEnd(t, h)
	if terminal != "run completed" {
		t.Fatalf("terminal = %q (the run died on the bound instead of clearing)", terminal)
	}
	reqs := h.model.requestsOf()
	last := reqs[len(reqs)-1]
	cleared, kept := 0, 0
	for _, m := range last {
		if m.Role != "tool" {
			continue
		}
		if strings.HasPrefix(m.Content, clearedPrefix) {
			cleared++
		} else if strings.Contains(m.Content, strings.Repeat("x", 100)) {
			kept++
		}
	}
	// six results: the newest four stay, the two oldest are stubs
	if cleared != 2 || kept != 4 {
		t.Fatalf("the last request: cleared=%d kept=%d", cleared, kept)
	}
	// the newest result is intact; an old one is a stub
	var toolMsgs []string
	for _, m := range last {
		if m.Role == "tool" {
			toolMsgs = append(toolMsgs, m.Content)
		}
	}
	if !strings.Contains(toolMsgs[len(toolMsgs)-1], strings.Repeat("x", 100)) || !strings.HasPrefix(toolMsgs[0], clearedPrefix) {
		t.Fatalf("oldest = %.60q newest = %.60q", toolMsgs[0], toolMsgs[len(toolMsgs)-1])
	}
	// the oldest stub names the size that was there — not re-cleared as a 150-byte row
	if !strings.Contains(toolMsgs[0], "3014 bytes") {
		t.Fatalf("the oldest stub: %q", toolMsgs[0])
	}
	// the tool-free requests of the bound clear too: none here (the run answered inside the budget)
	// the Timeline carries the event, with the structured payload
	var ev *store.Event
	rows, _ := h.st.Replay("s-"+t.Name(), 0, 200)
	events, _ := h.st.Events("s-"+t.Name(), "", 200)
	for i := range events {
		if events[i].Kind == string(domain.EventCompactionTriggered) {
			ev = &events[i]
		}
	}
	if ev == nil || !strings.Contains(ev.Payload, `"strategy":"clear"`) {
		t.Fatalf("no clearing event on the Timeline: %+v", ev)
	}
	// the stored rows keep their full text — the clearing is the model's, not the person's
	for _, r := range rows {
		if r.Role == "tool" && strings.HasPrefix(r.Content, clearedPrefix) {
			t.Fatalf("a stored row was cleared: %.60q", r.Content)
		}
	}
}

// TestJunkIsClearedAtTheCheckpoint (39): the tool-free requests at the step
// bound — the checkpoint and the final answer — are cleared the same way,
// so a run that filled its context answers instead of dying on the guard.
func TestJunkIsClearedAtTheCheckpoint(t *testing.T) {
	big := "head -c 3000 /dev/zero | tr '\\0' x"
	h := meteredHarness(t, 5, // the bound: five tool steps, then the checkpoint
		toolStep("c1", big), toolStep("c2", big), toolStep("c3", big), toolStep("c4", big), toolStep("c5", big),
		scriptStep{text: `{"decision":"finish"}`},
		scriptStep{text: "the answer"},
	)
	h.engine.deps.InputBudget = func(_, _ string) int { return 5500 } // tokens: the fifth step's request (≈5.1k with the definition) fits; the checkpoint's (≈5.8k, no definition) fails the guard
	ch, err := h.engine.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-" + t.Name(), Goal: "do it", Model: "fake/m"})
	if err != nil {
		t.Fatal(err)
	}
	events := drain(t, ch)
	if last := events[len(events)-1]; last.Kind != domain.EventSession || last.Text != "run completed" {
		t.Fatalf("terminal = %s %q", last.Kind, last.Text)
	}
	rows, _ := h.st.Replay("s-"+t.Name(), 0, 100)
	last := rows[len(rows)-1]
	if last.Role != "assistant" || last.Content != "the answer" {
		t.Fatalf("the run did not answer at the bound: %+v", last)
	}
	reqs := h.model.requestsOf()
	cleared := func(r []*schema.Message) int {
		n := 0
		for _, m := range r {
			if m.Role == "tool" && strings.HasPrefix(m.Content, clearedPrefix) {
				n++
			}
		}
		return n
	}
	// the checkpoint request (tools offered: none) and the final answer's
	// both carry the stub — the same policy as the loop
	if n := len(reqs); n < 2 || cleared(reqs[n-1]) != 1 || cleared(reqs[n-2]) != 1 {
		t.Fatalf("requests=%d last cleared=%d previous cleared=%d", n, cleared(reqs[n-1]), cleared(reqs[n-2]))
	}
}
