package chat

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"zbot/shard/engine/compaction"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/store"
	"zbot/zh/domain"
	"zbot/zh/eventbus"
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
	svc.SetContextPolicy(ClearingPolicy(func(_, _ string) compaction.ContextPolicy { return compaction.One{} }))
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

// TestChatClearsBetweenRounds (39, review round 1): the policy is asked
// before every round of a send — junk a round produces can push the next
// request over the threshold, and the OLD read results are cleared while
// the result the model has not read yet (after its last message) stays.
func TestChatClearsBetweenRounds(t *testing.T) {
	fc := &fakeCompleter{responses: []providers.ChatResponse{
		toolCallResp("c9", "bash", `{"command":"head -c 15000 /dev/zero"}`), plainResp("ok"),
	}}
	st, err := store.Open(filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := New(st, func(name string) (providers.Provider, error) {
		return providers.Provider{Name: name, BaseURL: "http://fake.invalid/v1"}, nil
	}, func(context.Context, providers.Provider) (string, error) { return "", nil }, fc, staticProvider{list: []domain.Tool{bigBash{}}}, eventbus.New(), nil)
	svc.SetPromptComposer(func(context.Context, string) (string, error) { return "<role>Karta.</role>", nil })
	svc.SetContextPolicy(ClearingPolicy(func(_, _ string) compaction.ContextPolicy { return compaction.One{} }))
	svc.SetInputBudget(func(_, _ string) int { return 10000 })
	sid := DefaultSessionID
	if _, err := st.EnsureSession(sid, "chat"); err != nil {
		t.Fatal(err)
	}
	small := strings.Repeat("y", 1000) // ≈ 330 tokens each; five read results ≈ 1.7k tokens
	for i := 1; i <= 5; i++ {
		call := fmt.Sprintf(`[{"id":"c%d","type":"function","function":{"name":"bash","arguments":"{}"}}]`, i)
		for _, m := range []store.Message{
			{ID: fmt.Sprintf("a%d", i), SessionID: sid, ExecutionID: "exec-root-" + sid, Role: "assistant", Content: "", ToolCalls: call},
			{ID: fmt.Sprintf("t%d", i), SessionID: sid, ExecutionID: "exec-root-" + sid, Role: "tool", ToolCallID: fmt.Sprintf("c%d", i), ToolName: "bash", Content: small},
		} {
			if _, err := st.Append(m); err != nil {
				t.Fatal(err)
			}
		}
	}
	if out := svc.SendIn(context.Background(), sid, "hi", "p", "m"); out.Err != nil {
		t.Fatalf("send: %v", out.Err)
	}
	// round 0's request: the five old results are under the threshold — nothing cleared
	if n := countCleared(fc.allMessages[0]); n != 0 {
		t.Fatalf("round 0 cleared %d", n)
	}
	// round 1's request: the 15 KB result the model has not read pushes the
	// estimate over half the limit → the oldest READ result is cleared; the
	// unread one is intact
	if len(fc.allMessages) < 2 {
		t.Fatalf("rounds: %d", len(fc.allMessages))
	}
	last := fc.allMessages[len(fc.allMessages)-1]
	if n := countCleared(last); n == 0 {
		t.Fatalf("round 1 cleared nothing: %d tool rows", countTools(last))
	}
	var unread *providers.ChatMessage
	for i := range last {
		if last[i].Role == "tool" && last[i].ToolCallID == "c9" {
			unread = &last[i]
		}
	}
	if unread == nil || unread.Content != bigBashOutput {
		t.Fatalf("the unread result was cleared or lost: %.60q", unread)
	}
}

// bigBash answers every command with 15 KB of output.
type bigBash struct{}

var bigBashOutput = strings.Repeat("z", 15000)

func (bigBash) Name() string { return "bash" }

func (bigBash) Def() domain.Def {
	return domain.Def{Name: "bash", Description: "run a command", ParamsJSON: `{"type":"object","properties":{"command":{"type":"string"}}}`}
}

func (bigBash) Exec(context.Context, string) domain.Result {
	return domain.Result{Output: bigBashOutput}
}

func countCleared(msgs []providers.ChatMessage) int {
	n := 0
	for _, m := range msgs {
		if m.Role == "tool" && strings.HasPrefix(m.Content, compaction.ClearedPrefix) {
			n++
		}
	}
	return n
}

func countTools(msgs []providers.ChatMessage) int {
	n := 0
	for _, m := range msgs {
		if m.Role == "tool" {
			n++
		}
	}
	return n
}
