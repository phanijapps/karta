package mcpclient

import (
	"context"
	"strings"
	"testing"
	"time"

	"zbot/backend/internal/registry"
	"zbot/backend/internal/tools"
)

func TestLiveCapabilitiesRejectChangedConfigurationAndReplacement(t *testing.T) {
	t.Parallel()
	spec := registry.MCPSpec{Command: echoBin(t), Args: []string{"1"}, Env: map[string]string{"PRIVATE": "not-in-identity"}}
	e := &Executor{Specs: func() []ServerSpec { return []ServerSpec{{Name: "source", Spec: spec}} }}
	ctx := t.Context()
	e.Refresh(ctx)
	t.Cleanup(func() { e.Specs = func() []ServerSpec { return nil }; e.Refresh(context.Background()) })
	offered := e.Tools()
	if len(offered) != 1 {
		t.Fatalf("tools: %d", len(offered))
	}
	failed := offered[0].Exec(ctx, `{"fail":"private server error sentinel"}`)
	if failed.Err == nil || strings.Contains(failed.Err.Error(), "private server error sentinel") {
		t.Fatalf("server error leaked: %v", failed.Err)
	}
	result := offered[0].Exec(ctx, `{"q":"hello"}`)
	if result.Err != nil || result.MCPOrigin == nil {
		t.Fatalf("missing origin: %+v", result)
	}
	origin := *result.MCPOrigin
	if strings.Contains(origin.Generation, "not-in-identity") || origin.ExternalName != offered[0].Def().Name {
		t.Fatalf("bad origin: %+v", origin)
	}
	snapshot := registry.Snapshot{MCPs: map[string]registry.MCPSpec{"source": spec}}
	bound := false
	if err := e.WithCapabilities(snapshot, []tools.MCPOrigin{origin}, func() error { bound = true; return nil }); err != nil || !bound {
		t.Fatalf("same capability rejected: %v", err)
	}
	changed := spec
	changed.Env = map[string]string{"PRIVATE": "changed"}
	snapshot.MCPs["source"] = changed
	bound = false
	if err := e.WithCapabilities(snapshot, []tools.MCPOrigin{origin}, func() error { bound = true; return nil }); err == nil || bound {
		t.Fatal("changed configuration authorized")
	}
	snapshot.MCPs["source"] = spec
	altered := origin
	altered.ExternalName = "mcp_other"
	if err := e.WithCapabilities(snapshot, []tools.MCPOrigin{altered}, func() error { return nil }); err == nil {
		t.Fatal("wrong collision-resolved name authorized")
	}
	e.Specs = func() []ServerSpec { return nil }
	e.Refresh(ctx)
	e.Specs = func() []ServerSpec { return []ServerSpec{{Name: "source", Spec: spec}} }
	e.Refresh(ctx)
	if err := e.WithCapabilities(snapshot, []tools.MCPOrigin{origin}, func() error { return nil }); err == nil {
		t.Fatal("replaced process authorized")
	}
	fresh := e.Tools()[0].Exec(ctx, `{"q":"fresh"}`)
	if fresh.Err != nil || fresh.MCPOrigin == nil || fresh.MCPOrigin.Generation == origin.Generation {
		t.Fatalf("bad replacement identity: %+v", fresh)
	}
}

func TestServerSpecsDoNotAliasThroughSeparators(t *testing.T) {
	t.Parallel()
	a := ServerSpec{Name: "x", Spec: registry.MCPSpec{Command: "server", Args: []string{"a|b"}}}
	b := ServerSpec{Name: "x", Spec: registry.MCPSpec{Command: "server", Args: []string{"a", "b"}}}
	if sameServerSpec(a, b) {
		t.Fatal("different arguments aliased")
	}
}

func TestCapabilityBindingSerializesInvalidation(t *testing.T) {
	t.Parallel()
	spec := registry.MCPSpec{Command: echoBin(t), Args: []string{"1"}}
	e := &Executor{Specs: func() []ServerSpec { return []ServerSpec{{Name: "source", Spec: spec}} }}
	e.Refresh(t.Context())
	t.Cleanup(func() { e.Specs = func() []ServerSpec { return nil }; e.Refresh(context.Background()) })
	result := e.Tools()[0].Exec(t.Context(), `{}`)
	if result.Err != nil || result.MCPOrigin == nil {
		t.Fatalf("source call: %+v", result)
	}
	origin := *result.MCPOrigin
	snapshot := registry.Snapshot{MCPs: map[string]registry.MCPSpec{"source": spec}}
	e.mu.Lock()
	invalid := e.servers["source"].invalid
	e.mu.Unlock()
	bound := make(chan struct{})
	release := make(chan struct{})
	admitted := make(chan error, 1)
	go func() {
		admitted <- e.WithCapabilities(snapshot, []tools.MCPOrigin{origin}, func() error { close(bound); <-release; return nil })
	}()
	<-bound
	invalidated := make(chan struct{})
	go func() { e.invalidate("source", origin.Generation, invalid); close(invalidated) }()
	select {
	case <-invalidated:
		t.Fatal("invalidation crossed the binding lease")
	case <-time.After(40 * time.Millisecond):
	}
	close(release)
	if err := <-admitted; err != nil {
		t.Fatal(err)
	}
	<-invalidated
	if err := e.WithCapabilities(snapshot, []tools.MCPOrigin{origin}, func() error { return nil }); err == nil {
		t.Fatal("invalidated generation was admitted")
	}
}
