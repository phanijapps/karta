package chat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"zbot/shard/engine/compaction"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

// TestChatClearsOldToolResults (39): Quick Chat applies the same context
// policy as the engine — when the request's estimate reaches half the
// model's input limit, the OLDEST tool results are cleared in the request
// (stubs), the newest kept, an event on the Timeline; the stored rows
// keep their text. Tests first — failed on alpha-hand 36d467c with the
// seams undefined.
func TestChatClearsOldToolResults(t *testing.T) {
	fc := &fakeCompleter{responses: []providers.ChatResponse{plainResp("ok")}}
	svc, st := newService(t, fc)
	svc.SetPromptComposer(func(context.Context, string) (string, error) { return "<role>Karta.</role>", nil })
	svc.SetContextPolicy(ClearingPolicy())
	svc.SetInputBudget(func(_, _ string) int { return 10000 })
	sid := DefaultSessionID
	if _, err := st.EnsureSession(sid, "chat"); err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("x", 3000) // ≈ 1000 tokens a result
	for i := 1; i <= 6; i++ {
		call := fmt.Sprintf(`[{"id":"c%d","type":"function","function":{"name":"bash","arguments":"{}"}}]`, i)
		for _, m := range []store.Message{
			{ID: fmt.Sprintf("a%d", i), SessionID: sid, ExecutionID: "exec-root-" + sid, Role: "assistant", Content: "", ToolCalls: call},
			{ID: fmt.Sprintf("t%d", i), SessionID: sid, ExecutionID: "exec-root-" + sid, Role: "tool", ToolCallID: fmt.Sprintf("c%d", i), ToolName: "bash", Content: big},
		} {
			if _, err := st.Append(m); err != nil {
				t.Fatal(err)
			}
		}
	}
	if out := svc.SendIn(context.Background(), sid, "hi", "p", "m"); out.Err != nil {
		t.Fatalf("send: %v", out.Err)
	}
	cleared, kept := 0, 0
	for _, m := range fc.lastMessages {
		if m.Role != "tool" {
			continue
		}
		switch {
		case strings.HasPrefix(m.Content, compaction.ClearedPrefix):
			cleared++
		case m.Content == big:
			kept++
		default:
			t.Fatalf("a tool message is neither stub nor intact: %.60q", m.Content)
		}
	}
	if cleared == 0 || kept < 2 || cleared+kept != 6 {
		t.Fatalf("the request: cleared=%d kept=%d", cleared, kept)
	}
	// oldest cleared, newest intact
	var order []bool // true = cleared
	for _, m := range fc.lastMessages {
		if m.Role == "tool" {
			order = append(order, strings.HasPrefix(m.Content, compaction.ClearedPrefix))
		}
	}
	for k := 0; k < len(order)-1; k++ {
		if !order[k] && order[k+1] {
			t.Fatalf("a newer result was cleared before an older one: %v", order)
		}
	}
	// the Timeline carries the event with the structured payload
	var found bool
	events, _ := st.Events(sid, "", 100)
	for _, ev := range events {
		if ev.Kind == string(domain.EventCompactionTriggered) && strings.Contains(ev.Payload, `"strategy":"clear"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("no clearing event: %+v", events)
	}
	// the stored rows keep every byte
	rows, _ := st.Replay(sid, 0, 100)
	for _, r := range rows {
		if r.Role == "tool" && r.Content != big {
			t.Fatalf("a stored row was cleared: %.60q", r.Content)
		}
	}
}
