package mcp_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"zbot/zh/compose"
	"zbot/zh/domain"

	"zbot/shard/tools/mcp"
)

var (
	echoOnce sync.Once
	echoPath string
	echoErr  error
)

// echoBin builds the real stdio MCP test server once for the package.
func echoBin(t *testing.T) string {
	t.Helper()
	echoOnce.Do(func() {
		dir, err := os.MkdirTemp("", "tools-mcp-echo-")
		if err != nil {
			echoErr = err
			return
		}
		bin := filepath.Join(dir, "echo-mcp-server")
		cmd := exec.Command("go", "build", "-o", bin, "./testdata/echoServer")
		if out, err := cmd.CombinedOutput(); err != nil {
			echoErr = fmt.Errorf("build echo server: %w: %s", err, out)
			return
		}
		echoPath = bin
	})
	if echoErr != nil {
		t.Fatal(echoErr)
	}
	return echoPath
}

// procsRunning counts live processes with bin in their cmdline — the
// honest observation that a stdio server's child process exists.
func procsRunning(bin string) int {
	entries, _ := os.ReadDir("/proc")
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		cl, err := os.ReadFile(filepath.Join("/proc", e.Name(), "cmdline"))
		if err == nil && strings.Contains(string(cl), bin) {
			n++
		}
	}
	return n
}

func waitState(t *testing.T, ps *compose.PieceState, want compose.State) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for ps.State() != want {
		if time.Now().After(deadline) {
			t.Fatalf("mcp piece: state %s, want %s (err %v)", ps.State(), want, ps.Err())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestOnConnectsServersAndOffKillsThem: the plate's most concrete
// lifecycle proof — a real child process, observed through /proc, gone
// after unmount.
func TestOnConnectsServersAndOffKillsThem(t *testing.T) {
	bin := echoBin(t)
	p := compose.New()
	reg := compose.NewSlot[map[string]domain.MCPSpec](p)
	var mu sync.Mutex
	var got *mcp.Executor
	mu.Lock()
	ps := p.Mount(&mcp.Piece{Registry: reg, Out: func(e *mcp.Executor) { got = e }, Log: func(string, ...any) {}})
	mu.Unlock()
	t.Cleanup(func() { _ = p.Unmount(context.Background(), "mcp") })

	if ps.State() != compose.Sleeping {
		t.Fatalf("state %s before a registry, want sleeping (dormant by design)", ps.State())
	}
	d, err := reg.Provide(p.Root(), map[string]domain.MCPSpec{"echo": {Command: bin, Args: []string{"2"}}})
	if err != nil {
		t.Fatal(err)
	}
	waitState(t, ps, compose.Active)
	mu.Lock()
	exec := got
	mu.Unlock()
	if exec == nil || len(exec.Tools()) != 2 {
		t.Fatalf("tools = %v, want 2 (the echo server did not start)", exec)
	}
	if procsRunning(bin) == 0 {
		t.Fatal("no echo server process found while the piece is mounted")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Unmount(ctx, "mcp"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for procsRunning(bin) > 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := procsRunning(bin); n != 0 {
		t.Fatalf("%d echo server process(es) survived unmount — the piece leaked its children", n)
	}
	d()
}

// TestDormantWithoutRegistry: the spec's "unconfigured sub-provider
// contributes nothing". The tools shard does not mount an MCP piece with
// no registry slot at all (its composed provider simply omits MCP); if
// something does, the piece fails loudly rather than activating against
// nothing. And a mounted piece whose registry slot is simply UNPROVIDED
// stays dormant — that is the reactive path.
func TestDormantWithoutRegistry(t *testing.T) {
	// No slot at all: misconfiguration, reported.
	p := compose.New()
	ps := p.Mount(&mcp.Piece{Registry: nil, Out: func(*mcp.Executor) {}, Log: func(string, ...any) {}})
	t.Cleanup(func() { _ = p.Unmount(context.Background(), "mcp") })
	deadline := time.Now().Add(3 * time.Second)
	for ps.State() != compose.Failed && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if ps.State() != compose.Failed {
		t.Fatalf("state %s with no registry slot, want failed (misconfiguration)", ps.State())
	}
	// A slot declared but nothing provided: dormant, no error.
	p2 := compose.New()
	reg := compose.NewSlot[map[string]domain.MCPSpec](p2)
	ps2 := p2.Mount(&mcp.Piece{Registry: reg, Out: func(*mcp.Executor) {}, Log: func(string, ...any) {}})
	t.Cleanup(func() { _ = p2.Unmount(context.Background(), "mcp") })
	time.Sleep(20 * time.Millisecond)
	if ps2.State() != compose.Sleeping {
		t.Fatalf("state %s with an unprovided registry slot, want sleeping", ps2.State())
	}
}

// TestReformsWhenRegistryIsReplaced: a replaced registry re-runs the
// executor against the new manifests.
func TestReformsWhenRegistryIsReplaced(t *testing.T) {
	bin := echoBin(t)
	p := compose.New()
	reg := compose.NewSlot[map[string]domain.MCPSpec](p)
	var mu sync.Mutex
	n := 0
	p.Mount(&mcp.Piece{Registry: reg, Out: func(*mcp.Executor) { mu.Lock(); n++; mu.Unlock() }, Log: func(string, ...any) {}})
	t.Cleanup(func() { _ = p.Unmount(context.Background(), "mcp") })
	d1, _ := reg.Provide(p.Root(), map[string]domain.MCPSpec{"echo": {Command: bin, Args: []string{"2"}}})
	waitState(t, pieceByName(p, "mcp"), compose.Active)
	d1()
	waitState(t, pieceByName(p, "mcp"), compose.Sleeping)
	if procsRunning(bin) != 0 {
		t.Fatal("child survived the registry's withdrawal")
	}
	d2, _ := reg.Provide(p.Root(), map[string]domain.MCPSpec{"echo": {Command: bin, Args: []string{"3"}}})
	defer d2()
	waitState(t, pieceByName(p, "mcp"), compose.Active)
	mu.Lock()
	defer mu.Unlock()
	if n != 2 {
		t.Fatalf("Out called %d times, want 2 (re-formed)", n)
	}
}

func pieceByName(p *compose.Plate, n string) *compose.PieceState {
	for _, ps := range p.LivePieces() {
		if ps.Name() == n {
			return ps
		}
	}
	return nil
}
