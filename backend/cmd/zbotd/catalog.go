package main

// The model catalog's persistence wiring: restore persisted entries on
// boot (no provider requests), then persist every future refresh so
// restarts keep the catalog warm. Extracted from main.go (LOC budget).

import (
	"log"
	"time"

	einoengine "zbot/backend/internal/engine/eino"
	"zbot/backend/internal/modelrouting"
	"zbot/backend/internal/providers"
	zbotstore "zbot/backend/internal/store"
)

func restoreCatalogAndRouting(db *zbotstore.Store, engine *einoengine.Adapter, store *providers.Store) *providers.Catalog {
	catalog := restoreCatalog(db)
	engine.SetModelProposalValidator(modelrouting.ModelProposalValidator(catalog, store))
	engine.SetPinnedModelPolicy(modelrouting.PinnedModelPolicy(catalog, store))
	engine.SetResolvedLocalModel(modelrouting.ResolvedLocalModel(catalog))
	engine.SetResolvedCloudModel(modelrouting.ResolvedCloudModel(catalog))
	engine.SetResolvedModelTier(func(provider providers.Provider, model string) string {
		tier := modelrouting.ResolvedModelTier(catalog, provider, model)
		if tier != "local" && tier != "cloud" {
			return "unknown"
		}
		return tier
	})
	return catalog
}

// restoreCatalog builds the model catalog over the store's persisted
// entries (warm restarts; zero provider traffic). Windows persist with
// the entries, so a restarted daemon resolves limits before any refresh.
func restoreCatalog(db *zbotstore.Store) *providers.Catalog {
	catalog := providers.NewCatalog()
	if entries, err := db.LoadCatalog(); err == nil {
		for _, e := range entries {
			models := make([]providers.Model, 0, len(e.Models))
			for _, m := range e.Models {
				models = append(models, providers.Model{ID: m.ID, ContextWindow: m.ContextWindow, ToolsKnown: m.ToolsKnown, SupportsTools: m.SupportsTools, Tier: m.Tier, ProviderFingerprint: m.ProviderFingerprint})
			}
			catalog.LoadEntry(e.Provider, models, e.RefreshedAt)
		}
		log.Printf("zbotd: model catalog restored (%d provider(s) from last refresh)", len(entries))
	}
	catalog.OnSet(func(provider string, models []providers.Model, refreshedAt time.Time) {
		entries := make([]zbotstore.CatalogModel, 0, len(models))
		for _, m := range models {
			entries = append(entries, zbotstore.CatalogModel{ID: m.ID, ContextWindow: m.ContextWindow, ToolsKnown: m.ToolsKnown, SupportsTools: m.SupportsTools, Tier: m.Tier, ProviderFingerprint: m.ProviderFingerprint})
		}
		if err := db.SaveCatalogEntry(provider, entries, refreshedAt); err != nil {
			log.Printf("zbotd: catalog persist for %q failed: %v", provider, err)
		}
	})
	return catalog
}
