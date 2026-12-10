//go:build !einohand

package boot

import (
	"io"
	"log"
	"testing"

	"zbot/shard/engine/config"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
)

// TestDefaultBuildMountsEino: this build mounts eino on the seam, with the
// full kit — the behaviour 18 left behind, unchanged by 23.
func TestDefaultBuildMountsEino(t *testing.T) {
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
	if err := mounted.mountEngine(ctx, engineMountInputs{cfg: config.Config{EngineLoop: "adk", Skills: config.SkillsConfig{Injection: config.SkillsProgressive}}, reg: registry.New(), provStore: ps, db: db, caps: mounted.caps, paths: paths}, kit); err != nil {
		t.Fatalf("mountEngine: %v", err)
	}
	eng, _, ok := mounted.engine.Get()
	if !ok || eng == nil || eng.Name() != "eino" {
		t.Fatalf("the seam holds %v, want eino", eng)
	}
	// 28: on eino the switch is config.yaml's; no default budget is told
	// (the analysis sets the budget)
	for _, on := range []bool{true, false} {
		if sw := analystFor(config.Config{Intent: config.IntentConfig{Enabled: &on}}, kit.engineName, kit.defaultSteps); sw.on != on || sw.reason != "" || sw.steps != 0 {
			t.Fatalf("eino's analyst switch with enabled=%v = %+v", on, sw)
		}
	}
	if kit.chatTools != nil {
		t.Error("the default build keeps the chat exchange's typed tools")
	}
	for name, set := range map[string]bool{"recovery": kit.recovery != nil, "ensureWard": kit.ensureWard != nil, "bindWards": kit.bindWards != nil,
		"setModelValidator": kit.setModelValidator != nil, "afterToolsMounted": kit.afterToolsMounted != nil, "dropWard": kit.dropWard != nil,
		"evictWard": kit.evictWard != nil, "dropSourceIndex": kit.dropSourceIndex != nil, "activeWardName": kit.activeWardName != nil,
		"catalog": kit.catalog != nil, "budget": kit.budget != nil, "progressiveSkills": kit.progressiveSkills, "rendersRoster": kit.rendersRoster} {
		if !set {
			t.Errorf("the default build's kit lacks %s", name)
		}
	}
}
