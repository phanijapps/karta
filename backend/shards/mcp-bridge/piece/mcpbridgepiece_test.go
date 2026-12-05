package mcpbridgepiece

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

	"zbot/backend/shards/mcp-bridge/mcpclient"
	"zbot/backend/zh/compose"
	"zbot/backend/zh/registry"
)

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

// echoBin builds the real stdio MCP test server once for the package.
var (
	echoOnce sync.Once
	echoPath string
	echoErr  error
)

func echoBin(t *testing.T) string {
	t.Helper()
	echoOnce.Do(func() {
		dir, err := os.MkdirTemp("", "mcp-piece-echo-")
		if err != nil {
			echoErr = err
			return
		}
		bin := filepath.Join(dir, "echo-mcp-server")
		cmd := exec.Command("go", "build", "-o", bin, "./testdata/echoServer")
		cmd.Dir = filepath.Join(repoRoot(), "shards", "mcp-bridge", "mcpclient") // the real stdio test server, found from go.mod
		if out, err := cmd.CombinedOutput(); err != nil {
			echoErr = fmt.Errorf("build echo server: %w: %s", err, out)
			_ = os.RemoveAll(dir)
			return
		}
		echoPath = bin
	})
	if echoErr != nil {
		t.Fatal(echoErr)
	}
	return echoPath
}

// procsRunning reports how many live processes have bin in their cmdline —
// the honest observation that a stdio server's child process exists.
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

func TestOnConnectsServersAndOffKillsThem(t *testing.T) {
	bin := echoBin(t)

	p := compose.New()
	regSlot := compose.NewSlot[*registry.Registry](p, "registry")
	out := compose.NewSlot[*mcpclient.Executor](p, "mcp")
	var mu sync.Mutex
	var lines []string
	log := func(format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		lines = append(lines, format)
	}
	ps := p.Mount(&Piece{Slots: Slots{Registry: regSlot}, Slot: out, Log: log})
	t.Cleanup(func() { _ = p.Unmount(context.Background(), "mcp") })

	// A real registry with one stdio manifest on disk — the daemon's path.
	mcpDir := t.TempDir()
	manifest := fmt.Sprintf("command: %s\nargs: [\"2\"]\n", bin)
	if err := os.WriteFile(filepath.Join(mcpDir, "echo.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	reg := registry.New()
	reg.LoadAll(registry.Dirs{MCPs: mcpDir})
	if _, ok := reg.Snapshot().MCPs["echo"]; !ok {
		t.Fatalf("manifest not loaded: %+v", reg.Snapshot().MCPs)
	}
	d, err := regSlot.Provide(p.Root(), reg)
	if err != nil {
		t.Fatal(err)
	}
	waitState(t, ps, compose.Active)

	exec, _, ok := out.Get()
	if !ok || exec == nil {
		t.Fatal("executor not published")
	}
	// The server is a live child process serving its tools.
	if n := len(exec.Tools()); n != 2 {
		t.Fatalf("tools = %d, want 2 (the echo server did not start)", n)
	}
	if procsRunning(bin) == 0 {
		t.Fatal("no echo server process found while the plane is mounted")
	}

	// Off: every session closes and every child process exits.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Unmount(ctx, "mcp"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	if _, _, ok := out.Get(); ok {
		t.Fatal("slot still bound after unmount")
	}
	deadline := time.Now().Add(3 * time.Second)
	for procsRunning(bin) > 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := procsRunning(bin); n != 0 {
		t.Fatalf("%d echo server process(es) survived unmount — the tool plane leaked its children", n)
	}
	d()
}

func TestSleepsUntilRegistryIsLive(t *testing.T) {
	p := compose.New()
	regSlot := compose.NewSlot[*registry.Registry](p, "registry")
	out := compose.NewSlot[*mcpclient.Executor](p, "mcp")
	ps := p.Mount(&Piece{Slots: Slots{Registry: regSlot}, Slot: out, Log: func(string, ...any) {}})
	t.Cleanup(func() { _ = p.Unmount(context.Background(), "mcp") })
	time.Sleep(20 * time.Millisecond)
	if ps.State() != compose.Sleeping {
		t.Fatalf("state %s without a registry, want sleeping", ps.State())
	}
	d, _ := regSlot.Provide(p.Root(), registry.New())
	defer d()
	waitState(t, ps, compose.Active)
	if _, _, ok := out.Get(); !ok {
		t.Fatal("executor not published once the registry is live")
	}
}

// repoRoot walks up to the directory holding go.mod, so the test server is
// found wherever this package lives in the tree.
func repoRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}
