package main

// The model catalog's persistence wiring: restore persisted entries on
// boot (no provider requests), then persist every future refresh so
// restarts keep the catalog warm. Extracted from main.go (LOC budget).

import (
	einoengine "zbot/backend/shards/engine/eino"
	"zbot/backend/shards/engine/modelrouting"
	"zbot/backend/zh/providers"
	zbotstore "zbot/backend/zh/store"
)

func restoreCatalogAndRouting(db *zbotstore.Store, engine *einoengine.Adapter, store *providers.Store) *providers.Catalog {
	catalog := modelrouting.RestoreCatalog(db)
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
