package einohand

import (
	"strings"
	"testing"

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
	h.engine.deps.InputBudget = func(_, _ string) int { return 10000 } // tokens: the sixth request (≈10.2k) would fail the guard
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
	if cleared == 0 || kept < 2 || cleared+kept != 6 {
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
	// the Timeline carries the event, with the structured payload
	var ev *store.Event
	rows, _ := h.st.Replay("s-"+t.Name(), 0, 200)
	_ = rows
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
