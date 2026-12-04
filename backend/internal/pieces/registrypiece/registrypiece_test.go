package registrypiece

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"zbot/backend/internal/compose"
	"zbot/backend/internal/registry"
)

// fixture writes a minimal config tree: one prompt, one agent.
func fixture(t *testing.T) registry.Dirs {
	t.Helper()
	root := t.TempDir()
	mk := func(rel, body string) string {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	mk("config/prompts/reviewer.md", "You review code.")
	mk("agents/scout.yaml", "name: scout\ndescription: looks around\n")
	cfg := mk("config.yaml", "system_prompt:\n  role: role\n")
	return registry.Dirs{
		Prompts:    filepath.Join(root, "config", "prompts"),
		Agents:     filepath.Join(root, "agents"),
		Skills:     filepath.Join(root, "skills"),
		Hooks:      filepath.Join(root, "hooks"),
		MCPs:       filepath.Join(root, "config", "mcps"),
		Schedules:  filepath.Join(root, "config", "schedules"),
		ConfigFile: cfg,
	}
}

// mount builds a plate with the registry piece and the slot it publishes on.
func mount(t *testing.T, dirs registry.Dirs) (*compose.Plate, *compose.Slot[*registry.Registry], *compose.PieceState) {
	t.Helper()
	p, slot, ps := mountNoCleanup(t, dirs)
	// Release the watcher's inotify instance when the test ends; the
	// kernel allows few per user and leaked ones fail later tests.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = p.Unmount(ctx, "registry")
	})
	return p, slot, ps
}

func mountNoCleanup(t *testing.T, dirs registry.Dirs) (*compose.Plate, *compose.Slot[*registry.Registry], *compose.PieceState) {
	t.Helper()
	p := compose.New()
	slot := compose.NewSlot[*registry.Registry](p, "registry")
	ps := p.Mount(&Registry{Dirs: dirs, Slot: slot})
	return p, slot, ps
}

func waitActive(t *testing.T, ps *compose.PieceState) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for ps.State() != compose.Active {
		if ps.State() == compose.Failed {
			t.Fatalf("registry piece failed: %v", ps.Err())
		}
		if time.Now().After(deadline) {
			t.Fatalf("registry piece stuck in %s", ps.State())
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// TestOnLoadsAndPublishes: the piece loads the tree and publishes a live
// registry on the slot.
func TestOnLoadsAndPublishes(t *testing.T) {
	dirs := fixture(t)
	_, slot, ps := mount(t, dirs)
	waitActive(t, ps)
	reg, _, ok := slot.Get()
	if !ok {
		t.Fatal("registry not published on the slot")
	}
	snap := reg.Snapshot()
	if _, ok := snap.Prompts["reviewer"]; !ok {
		t.Fatal("prompt not loaded through the piece")
	}
	if _, ok := snap.Agents["scout"]; !ok {
		t.Fatal("agent not loaded through the piece")
	}
}

// TestHotReloadThroughThePiece: the wrapped watcher still delivers
// entry-level changes while the piece is active.
func TestHotReloadThroughThePiece(t *testing.T) {
	dirs := fixture(t)
	_, slot, ps := mount(t, dirs)
	waitActive(t, ps)
	reg, _, _ := slot.Get()

	got := make(chan struct{}, 1)
	reg.Subscribe(func(c registry.Change) {
		if c.Kind == registry.KindAgent {
			select {
			case got <- struct{}{}:
			default:
			}
		}
	})

	path := filepath.Join(dirs.Agents, "newcomer.yaml")
	if err := os.WriteFile(path, []byte("name: newcomer\ndescription: just arrived\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-got:
	case <-time.After(3 * time.Second):
		t.Fatal("no change notification through the piece's watcher")
	}
	if _, ok := reg.Snapshot().Agents["newcomer"]; !ok {
		t.Fatal("new agent not in snapshot after reload")
	}
}

// TestOffStopsWatcherAndWithdrawsSlot: unmounting the piece stops the
// watcher goroutines and removes the slot binding — nothing left behind.
func TestOffStopsWatcherAndWithdrawsSlot(t *testing.T) {
	dirs := fixture(t)
	p, slot, ps := mount(t, dirs)
	waitActive(t, ps)
	reg, _, _ := slot.Get()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := p.Unmount(ctx, "registry"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	if _, _, ok := slot.Get(); ok {
		t.Fatal("slot still bound after unmount")
	}

	// The watcher is gone: a file change produces no notification.
	got := make(chan struct{}, 1)
	reg.Subscribe(func(registry.Change) {
		select {
		case got <- struct{}{}:
		default:
		}
	})
	if err := os.WriteFile(filepath.Join(dirs.Agents, "late.yaml"), []byte("name: late\ndescription: too late\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-got:
		t.Fatal("watcher fired after the piece was unmounted")
	case <-time.After(400 * time.Millisecond):
	}
}

// TestRemountIsClean: unmount then mount again gives a fresh, working
// registry — the departed one left nothing in the way (recovery exactness).
func TestRemountIsClean(t *testing.T) {
	dirs := fixture(t)
	p, slot, ps := mount(t, dirs)
	waitActive(t, ps)
	first, _, _ := slot.Get()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := p.Unmount(ctx, "registry"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	ps2 := p.Mount(&Registry{Dirs: dirs, Slot: slot})
	waitActive(t, ps2)
	second, _, _ := slot.Get()
	if first == second {
		t.Fatal("remount reused the old registry instance")
	}
	if _, ok := second.Snapshot().Prompts["reviewer"]; !ok {
		t.Fatal("remounted registry did not load the tree")
	}
}

// TestBadFileIsNotAFailure: the registry isolates bad files by design; the
// piece must stay Active and report the error through Log, not fail.
func TestBadFileIsNotAFailure(t *testing.T) {
	dirs := fixture(t)
	if err := os.WriteFile(filepath.Join(dirs.Agents, "broken.yaml"), []byte("name: [unclosed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := compose.New()
	slot := compose.NewSlot[*registry.Registry](p, "registry")
	var logged int
	ps := p.Mount(&Registry{Dirs: dirs, Slot: slot, Log: func(error) { logged++ }})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = p.Unmount(ctx, "registry")
	})
	waitActive(t, ps)
	if logged == 0 {
		t.Fatal("bad file produced no Log call")
	}
	if _, _, ok := slot.Get(); !ok {
		t.Fatal("registry not published despite an isolated bad file")
	}
}

// TestFailedOnLeavesNothing: a piece with no slot fails cleanly. It had
// already loaded the tree and started a watcher before hitting the missing
// slot — both must be released, so a later mount on the SAME directories
// works (a leaked watcher would still fire into the dead registry, and a
// leaked binding would block the slot).
func TestFailedOnLeavesNothing(t *testing.T) {
	dirs := fixture(t)
	p := compose.New()
	slot := compose.NewSlot[*registry.Registry](p, "registry")
	ps := p.Mount(&Registry{Dirs: dirs}) // Slot nil → fails after Watch
	deadline := time.Now().Add(3 * time.Second)
	for ps.State() != compose.Failed {
		if time.Now().After(deadline) {
			t.Fatalf("piece did not fail: state %s", ps.State())
		}
		time.Sleep(2 * time.Millisecond)
	}
	if ps.Err() == nil {
		t.Fatal("no error recorded")
	}
	if _, _, bound := slot.Get(); bound {
		t.Fatal("failed piece left a binding on the slot")
	}
	// Mount is idempotent by name, so the failed piece must be unmounted
	// before a corrected one can take its place — that is the operator's
	// "remove the broken entry, add the fixed one" move.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := p.Unmount(ctx, "registry"); err != nil {
		t.Fatalf("unmount failed piece: %v", err)
	}
	// The directories are watchable again and the slot is free: a correct
	// mount on the same plate succeeds end to end.
	ps2 := p.Mount(&Registry{Dirs: dirs, Slot: slot})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = p.Unmount(ctx, "registry")
	})
	waitActive(t, ps2)
	if _, _, ok := slot.Get(); !ok {
		t.Fatal("recovered mount did not publish")
	}
}
