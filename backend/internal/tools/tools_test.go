package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestClockNow(t *testing.T) {
	r := ClockNow{}.Exec(context.Background(), "")
	if r.Err != nil || len(r.Output) < 20 || !strings.Contains(r.Output, "T") {
		t.Fatalf("clock.now: %+v", r)
	}
	if _, err := time.Parse(time.RFC3339, r.Output); err != nil {
		t.Fatalf("clock.now format: %v", err)
	}
}

func TestEcho(t *testing.T) {
	r := Echo{}.Exec(context.Background(), `{"text":"hello"}`)
	if r.Err != nil || r.Output != "hello" {
		t.Fatalf("echo: %+v", r)
	}
	if r := (Echo{}.Exec(context.Background(), `{`)); r.Err == nil {
		t.Fatal("invalid JSON must error")
	}
	if r := (Echo{}.Exec(context.Background(), `{}`)); r.Err == nil {
		t.Fatal("missing text must error")
	}
	long := strings.Repeat("x", 5000)
	r = Echo{}.Exec(context.Background(), `{"text":"`+long+`"}`)
	if r.Err != nil || len(r.Output) != 4096 {
		t.Fatalf("bounded echo: err=%v len=%d", r.Err, len(r.Output))
	}
}

func TestProviderExecuteUnknown(t *testing.T) {
	p := BuiltinProvider{}
	if len(p.Tools()) != 2 {
		t.Fatalf("builtins: %+v", p.Tools())
	}
	r := Execute(context.Background(), p, "nope", "{}")
	if r.Err == nil || !strings.Contains(r.Err.Error(), "unknown tool") {
		t.Fatalf("unknown: %+v", r)
	}
	if d := Lookup(p, "clock.now"); d == nil || d.Name != "clock.now" {
		t.Fatalf("lookup: %+v", d)
	}
	if d := Lookup(p, "nope"); d != nil {
		t.Fatalf("lookup miss: %+v", d)
	}
}

func TestMultiMergesAndGuards(t *testing.T) {
	a := BuiltinProvider{}
	all := Multi(a).Tools()
	names := map[string]bool{}
	for _, tl := range all {
		names[tl.Def().Name] = true
	}
	if !names["clock.now"] || !names["echo"] {
		t.Fatalf("builtin tools missing: %v", names)
	}
	// Duplicate names panic at composition.
	collide := stubProvider{stubTool{name: "clock.now"}}
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate tool name must panic")
		}
	}()
	_ = Multi(a, collide).Tools()
}

type stubProvider struct{ t Tool }

func (s stubProvider) Tools() []Tool { return []Tool{s.t} }

type stubTool struct{ name string }

func (s stubTool) Def() Def { return Def{Name: s.name} }
func (s stubTool) Exec(ctx context.Context, args string) Result {
	return Result{Output: "stub"}
}

func TestMCPOriginIsNotSerialized(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(Result{Output: "visible", MCPOrigin: &MCPOrigin{Generation: "private-generation"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "private-generation") || strings.Contains(string(raw), "MCPOrigin") {
		t.Fatalf("host identity serialized: %s", raw)
	}
}
