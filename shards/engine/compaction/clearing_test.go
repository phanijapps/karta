package compaction

import (
	"reflect"
	"testing"
)

// The clearing policy (39): one context policy for both planes — when the
// estimate reaches Threshold of the model's input limit, the OLDEST tool
// results are cleared (their bodies replaced by a stub) until it is under
// Target; the newest Keep stay; the persona, the person's words and the
// model's own are never touched. Tests first — failed on alpha-hand
// 36d467c with the symbols undefined.

func roles(msgs []Message) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		out[i] = m.Role
	}
	return out
}

func TestClearingPlan(t *testing.T) {
	c := Clearing{Threshold: 0.5, Target: 0.3, Keep: 2}
	kb := 3000 // bytes ≈ 1000 tokens
	// system, user, then six tool results of ~1000 tokens each
	var msgs []Message
	msgs = append(msgs, Message{Role: "system", Bytes: kb}, Message{Role: "user", Bytes: kb})
	for i := 0; i < 6; i++ {
		msgs = append(msgs, Message{Role: "assistant", Bytes: 300}, Message{Role: "tool", Bytes: kb})
	}
	// under the threshold: nothing
	if p := c.Plan(100000, msgs); len(p.Clear) != 0 || p.Before != p.After {
		t.Fatalf("under the threshold: %+v", p)
	}
	// limit 12000 tokens: the estimate (≈ 8.2k) is over the 6k threshold →
	// the oldest tool results clear until under 3.6k, keeping the newest two
	p := c.Plan(12000, msgs)
	// 8.2k → clear tool #1 → 7.2k → #2 → 6.2k → #3 → 5.2k → #4 → 4.2k (> 3.6k) but only Keep=2 left → stop
	if !reflect.DeepEqual(p.Clear, []int{3, 5, 7, 9}) {
		t.Fatalf("clear = %v (roles %v)", p.Clear, roles(msgs))
	}
	if p.Before <= p.After || p.After >= p.Before {
		t.Fatalf("before=%d after=%d", p.Before, p.After)
	}
	// no limit (unknown): nothing is cleared — the guard refuses nothing either
	if p := c.Plan(0, msgs); len(p.Clear) != 0 {
		t.Fatalf("no limit, cleared %v", p.Clear)
	}
	// junk alone is never enough when the whole is under the threshold
	small := []Message{{Role: "system", Bytes: kb}, {Role: "tool", Bytes: kb}}
	if p := c.Plan(60000, small); len(p.Clear) != 0 {
		t.Fatalf("cleared under the threshold: %v", p.Clear)
	}
	// only tool results are candidates: a context of assistant words over the threshold clears nothing
	words := []Message{{Role: "user", Bytes: kb * 20}}
	if p := c.Plan(10000, words); len(p.Clear) != 0 || p.Before <= 0 {
		t.Fatalf("words: %+v", p)
	}
}
