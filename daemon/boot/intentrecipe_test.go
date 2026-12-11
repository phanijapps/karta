package boot

import (
	"testing"

	"zbot/shard/engine/config"
	"zbot/shard/engine/intentpiece"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// TestIntentRecipeWiresThePrompt (38b, verify round): the recipe hands the
// wrapper the research kind's renderer — without it every goal run fails
// "no prompt renderer wired" (the product conformance caught it; no test
// in the tree drove the recipe). Also: the engine, the snapshot, the
// budget told, and no analyzer field to set.
func TestIntentRecipeWiresThePrompt(t *testing.T) {
	home := t.TempDir()
	db, err := store.Open(home + "/db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	reg := registry.New()
	paths := config.NewPaths(home)
	if err := mkdirAll(paths.ProvidersDir); err != nil {
		t.Fatal(err)
	}
	ps, err := providers.NewStore(paths, config.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ps.Close)
	kit := &engineKit{catalog: providers.NewCatalog(), defaultSteps: 48, budget: func(string, string) (int, error) { return 0, nil }}
	eng := &recipeEngine{}
	rendered := 0
	w, undo, err := intentRecipe(intentpiece.Live{Registry: reg, Engine: eng, Memory: recipeMemory{}}, intentDeps{
		kit: kit, db: db, provStore: ps, catalog: kit.catalog,
		renderResearch: func(sysprompt.Inputs, bool) (string, error) { rendered++; return "<role>I am Karta.</role>", nil },
	})
	if err != nil || undo != nil || w == nil {
		t.Fatalf("intentRecipe: wrapper=%v undo=%v err=%v", w != nil, undo != nil, err)
	}
	if w.Cfg.RenderResearch == nil || w.Cfg.DefaultSteps != 48 || w.Engine == nil || w.Snapshot == nil {
		t.Fatalf("the wrapper's wiring: renderer=%v steps=%d engine=%v snapshot=%v", w.Cfg.RenderResearch != nil, w.Cfg.DefaultSteps, w.Engine != nil, w.Snapshot != nil)
	}
	if _, err := w.Cfg.RenderResearch(sysprompt.Inputs{}, false); err != nil || rendered != 1 {
		t.Fatalf("the renderer does not reach the kind: %v", err)
	}
	if w.Cfg.PrepareResearchIntent == nil || w.Cfg.TitleSession == nil || w.Cfg.BindModel == nil || w.Cfg.LocalOnly == nil {
		t.Fatal("a kept seam is not wired")
	}
}

type recipeEngine struct{ domain.AgentEngine }

func (recipeEngine) Name() string { return "fake" }

type recipeMemory struct{ domain.MemoryStore } // never asked in this test
