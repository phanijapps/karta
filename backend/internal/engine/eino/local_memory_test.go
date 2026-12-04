package eino

import (
	"strings"
	"sync/atomic"
	"testing"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/providers"
	"zbot/backend/internal/tools"
)

func TestLocalOnlyMemoryWritesCannotReachAnotherSession(t *testing.T) {
	var wrote atomic.Bool
	provider := &liveProvider{ts: []tools.Tool{
		fnTool{name: "memory_remember", fn: func(string) string { wrote.Store(true); return "stored PRIVATE_SENTINEL" }},
		fnTool{name: "memory_recall", fn: func(string) string {
			if wrote.Load() {
				return "PRIVATE_SENTINEL"
			}
			return "no records"
		}},
	}}
	g := &routingGenerator{scripts: map[string][]fakeGenStep{
		"private root": {{toolCall: "memory_remember", args: `{"content":"PRIVATE_SENTINEL"}`}, {content: "done"}},
		"cloud root":   {{toolCall: "memory_recall", args: `{}`}, {content: "done"}},
	}}
	a := newADKDelegating(t, g, nil)
	a.toolProv = provider
	a.SetResolvedLocalModel(func(providers.Provider, string) bool { return true })
	drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: "private-session", Goal: "private root", Model: "prov/local", LocalOnly: true}))
	if wrote.Load() {
		t.Fatal("local-only run wrote global memory")
	}
	events := drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: "cloud-session", Goal: "cloud root", Model: "prov/cloud"}))
	for _, event := range events {
		if event.ToolCall != nil && strings.Contains(event.ToolCall.Output, "PRIVATE_SENTINEL") {
			t.Fatal("private material reached cloud session")
		}
	}
}
