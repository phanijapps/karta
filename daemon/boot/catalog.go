package boot

// The model catalog's persistence wiring: restore persisted entries on
// boot (no provider requests), then persist every future refresh so
// restarts keep the catalog warm. Extracted from main.go (LOC budget).

import (
	"fmt"

	einoengine "zbot/shard/engine/eino"
	"zbot/shard/engine/modelrouting"
	"zbot/shard/engine/modelsdev"
	"zbot/shard/engine/providers"
	zbotstore "zbot/shard/engine/store"
)

func restoreCatalogAndRouting(db *zbotstore.Store, engine *einoengine.Adapter, store *providers.Store) *providers.Catalog {
	catalog := modelrouting.RestoreCatalog(db)
	wireCatalogFacts(catalog, store)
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

// wireCatalogFacts lends every catalogued model the facts the active
// model-metadata snapshot declares for it, derived at every read through
// the configured provider's binding. Nothing routes on them.
func wireCatalogFacts(catalog *providers.Catalog, store *providers.Store) {
	catalog.SetEnrich(store.Enrich())
}

// reportCatalogBindings logs, for the active snapshot, every configured
// provider whose `catalog:` names no vendor — at mount and again whenever
// the active snapshot changes (a refresh may bring the vendor).
func reportCatalogBindings(store *providers.Store, logf func(string, ...any)) func() {
	return func() {
		ix := store.Metadata()
		for _, w := range catalogBindingWarnings(store.List(), ix) {
			logf("%s", w)
		}
	}
}

// catalogBindingWarnings reports every configured provider whose
// `catalog:` declaration names no vendor in the snapshot — a warning,
// never an error: the provider loads and its models qualify by address
// as if the declaration were absent. A snapshot's contents never decide
// whether configuration is valid.
func catalogBindingWarnings(list []providers.Provider, ix *modelsdev.Index) []string {
	var out []string
	for _, p := range list {
		if p.Catalog == "" {
			continue
		}
		if _, ok := ix.Vendor(p.Catalog); !ok {
			out = append(out, fmt.Sprintf("provider %s: catalog: %q is not a catalog vendor; its models qualify by address", p.Name, p.Catalog))
		}
	}
	return out
}
