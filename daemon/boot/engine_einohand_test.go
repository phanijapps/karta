//go:build einohand

package boot

import (
	"context"
	"io"
	"log"
	"testing"

	"zbot/engine/einohand"
	"zbot/shard/engine/config"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

// TestHandBuildMountsEinohand: this build mounts einohand on the seam —
// the engine the tag selected, and no eino machinery in the kit.
func TestHandBuildMountsEinohand(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	if err := mkdirAll(home); err != nil {
		t.Fatal(err)
	}
	mounted, err := mountAll(ctx, registry.Dirs{}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("mountAll: %v", err)
	}
	t.Cleanup(func() { _ = mounted.Shutdown(ctx) })
	db, err := store.Open(home + "/db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	paths := config.NewPaths(home)
	if err := mkdirAll(paths.ProvidersDir); err != nil {
		t.Fatal(err)
	}
	ps, err := providers.NewStore(paths, config.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ps.Close)
	kit := &engineKit{}
	if err := mounted.mountEngine(ctx, engineMountInputs{cfg: config.Config{}, reg: registry.New(), provStore: ps, db: db, caps: mounted.caps, paths: paths}, kit); err != nil {
		t.Fatalf("mountEngine: %v", err)
	}
	eng, _, ok := mounted.engine.Get()
	if !ok || eng == nil || eng.Name() != "einohand" {
		t.Fatalf("the seam holds %v, want einohand", eng)
	}
	if kit.catalog == nil || kit.budget == nil || kit.activeWardName == nil {
		t.Fatalf("the kit is incomplete: %+v", kit)
	}
	// 28: no analyst on the hand build — the switch and the budget
	on := true
	sw := analystFor(config.Config{Intent: config.IntentConfig{Enabled: &on}}, kit.engineName, kit.defaultSteps)
	if sw.on || sw.reason != handBuildBypass || sw.steps != einohand.DefaultMaxSteps || kit.defaultSteps != einohand.DefaultMaxSteps {
		t.Fatalf("the hand build's analyst switch = %+v (kit.defaultSteps %d)", sw, kit.defaultSteps)
	}
	// 20: the hand build keeps session hosts, so ensureWard, bindWards and
	// runDir are set; the eino-only machinery stays off
	for name, fn := range map[string]bool{"recovery": kit.recovery != nil,
		"setModelValidator": kit.setModelValidator != nil, "afterToolsMounted": kit.afterToolsMounted != nil, "dropWard": kit.dropWard != nil,
		"evictWard": kit.evictWard != nil, "dropSourceIndex": kit.dropSourceIndex != nil} {
		if fn {
			t.Errorf("the hand build must not carry eino machinery: %s is set", name)
		}
	}
	if kit.progressiveSkills {
		t.Error("the hand build has no skill tool (skills are a later change)")
	}
	if kit.rendersRoster {
		t.Error("einohand does not fill the roster marker: the persona must be composed without it")
	}
	// 24: Quick Chat gets the one tool over the chat plane's guarded set
	if kit.chatTools == nil {
		t.Fatal("the hand build must replace the chat exchange's typed tools with the command tool")
	}
	chatTools := kit.chatTools([]domain.Tool{&fakeBashProbe{}}, "chat-default")
	if len(chatTools) != 1 || chatTools[0].Def().Name != "bash" {
		t.Fatalf("the chat exchange's tools = %d, want one named bash", len(chatTools))
	}

	if kit.activeWardName("s") != "" {
		t.Error("with no ward provider the hand build hosts no wards")
	}
}

// fakeBashProbe stands in for a guarded chat capability.
type fakeBashProbe struct{}

func (fakeBashProbe) Def() domain.Def {
	return domain.Def{Name: "memory_recall", Description: "probe", ParamsJSON: `{"type":"object"}`}
}

func (fakeBashProbe) Exec(context.Context, string) domain.Result { return domain.Result{Output: "ok"} }
