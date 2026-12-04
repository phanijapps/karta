package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"zbot/backend/internal/config"
	"zbot/backend/internal/domain"
	"zbot/backend/internal/intent"
	"zbot/backend/internal/providers"
)

// intentModelCatalog supplies metadata only; it never resolves credentials.
func intentModelCatalog(catalog *providers.Catalog, store *providers.Store, configs []config.ProviderConfig) []intent.CatalogEntry {
	if catalog == nil || store == nil {
		return nil
	}
	models := catalog.Snapshot().Models
	preferences := make(map[string]string, len(configs))
	for _, cfg := range configs {
		preferences[cfg.Name] = cfg.PreferTier
	}
	type candidate struct {
		model providers.CatalogModel
		tier  string
	}
	providerViews := make(map[string]providers.Provider)
	missing := make(map[string]bool)
	candidates := make([]candidate, 0, len(models))
	for _, model := range models {
		provider, ok := providerViews[model.Provider]
		if !ok && !missing[model.Provider] {
			var err error
			provider, err = store.Lookup(model.Provider)
			if err != nil {
				missing[model.Provider] = true
				continue
			}
			providerViews[model.Provider] = provider
		}
		if missing[model.Provider] || model.ProviderFingerprint == "" || model.ProviderFingerprint != providers.Fingerprint(provider) {
			continue
		}
		tier := model.Tier
		if tier != "local" && tier != "cloud" {
			tier = provider.Locality
		}
		candidates = append(candidates, candidate{model: model, tier: tier})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		rank := func(provider, tier string) int {
			preferred := preferences[provider]
			if preferred == "" {
				preferred = "cloud"
			}
			if tier == preferred {
				return 0
			}
			if tier == "local" || tier == "cloud" {
				return 1
			}
			return 2
		}
		left, right := candidates[i], candidates[j]
		if rank(left.model.Provider, left.tier) != rank(right.model.Provider, right.tier) {
			return rank(left.model.Provider, left.tier) < rank(right.model.Provider, right.tier)
		}
		return left.model.Provider+"/"+left.model.ID < right.model.Provider+"/"+right.model.ID
	})
	out := make([]intent.CatalogEntry, 0, len(candidates))
	for _, candidate := range candidates {
		m := candidate.model
		id := m.Provider + "/" + m.ID
		if len(id) > 384 || !safeModelID(id) {
			continue
		}
		tools := "unknown"
		if m.ToolsKnown {
			if m.SupportsTools {
				tools = "supported"
			} else {
				tools = "unsupported"
			}
		}
		tier := candidate.tier
		if tier == "" {
			tier = "unknown"
		}
		out = append(out, intent.CatalogEntry{ID: id, Description: fmt.Sprintf("tier=%s, tools=%s, context=%d", tier, tools, m.ContextWindow)})
	}
	return out
}

// Model suggestions fail closed if catalog capability or locality is unknown.
// Explicit selections and agent pins continue through their existing path.
func modelProposalValidator(catalog *providers.Catalog, store *providers.Store) func(context.Context, string, domain.IntentModelProposal) error {
	return func(ctx context.Context, selected string, p domain.IntentModelProposal) error {
		provider, id, ok := strings.Cut(p.Model, "/")
		if !ok || provider == "" || id == "" || catalog == nil || store == nil {
			return fmt.Errorf("invalid model")
		}
		model, found := boundModel(catalog, store, provider, id)
		if !found {
			return fmt.Errorf("not in provider catalog")
		}
		if !model.ToolsKnown || !model.SupportsTools {
			return fmt.Errorf("tool capability is unsupported or unknown")
		}
		resolved, _, err := store.ResolvedLookup(ctx, provider)
		if err != nil || model.ProviderFingerprint != providers.Fingerprint(resolved) {
			return fmt.Errorf("provider unavailable")
		}
		tier := resolvedModelTier(catalog, resolved, id)
		if tier != "local" && tier != "cloud" {
			return fmt.Errorf("model locality is unknown")
		}
		if selected != "" && selected != p.Model {
			sp, sm, valid := strings.Cut(selected, "/")
			parent, parentErr := store.Lookup(sp)
			if (!valid || parentErr != nil || resolvedModelTier(catalog, parent, sm) != "cloud") && tier == "cloud" {
				return fmt.Errorf("explicit selection does not permit raising to cloud")
			}
		}
		return nil
	}
}

func pinnedModelPolicy(catalog *providers.Catalog, store *providers.Store) func(string, string) error {
	return func(root, pin string) error {
		if root == pin {
			return nil
		}
		rp, rm, ok := strings.Cut(root, "/")
		if !ok || catalog == nil {
			return fmt.Errorf("cannot establish selected model locality")
		}
		selected, selectedErr := store.Lookup(rp)
		if selectedErr == nil && resolvedModelTier(catalog, selected, rm) == "cloud" {
			return nil
		}
		pp, pm, valid := strings.Cut(pin, "/")
		candidate, candidateErr := store.Lookup(pp)
		if !valid || candidateErr != nil || resolvedModelTier(catalog, candidate, pm) != "local" {
			return fmt.Errorf("agent model pin cannot raise a local or unknown selection to cloud")
		}
		return nil
	}
}

func safeModelID(id string) bool {
	for _, r := range id {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("._:/@-", r) {
			return false
		}
	}
	return true
}

func modelIsLocal(catalog *providers.Catalog, store *providers.Store) func(string) bool {
	return func(qualified string) bool {
		p, m, ok := strings.Cut(qualified, "/")
		if !ok || catalog == nil {
			return false
		}
		provider, err := store.Lookup(p)
		return err == nil && resolvedModelTier(catalog, provider, m) == "local"
	}
}

func bindRoutingModel(catalog *providers.Catalog, store *providers.Store) func(context.Context, string) (string, string, error) {
	return func(ctx context.Context, qualified string) (string, string, error) {
		p, m, ok := strings.Cut(qualified, "/")
		if !ok || p == "" || m == "" {
			return "", "", fmt.Errorf("invalid model")
		}
		provider, _, err := store.ResolvedLookup(ctx, p)
		if err != nil {
			return "", "", err
		}
		tier := resolvedModelTier(catalog, provider, m)
		if tier != "cloud" && tier != "local" {
			tier = "unknown"
		}
		return providers.RoutingFingerprint(provider), tier, nil
	}
}

func boundModel(catalog *providers.Catalog, store *providers.Store, provider, model string) (providers.Model, bool) {
	if catalog == nil || store == nil {
		return providers.Model{}, false
	}
	entry, ok := catalog.Lookup(provider, model)
	current, err := store.Lookup(provider)
	return entry, ok && err == nil && entry.ProviderFingerprint != "" && entry.ProviderFingerprint == providers.Fingerprint(current)
}

func resolvedLocalModel(catalog *providers.Catalog) func(providers.Provider, string) bool {
	return func(provider providers.Provider, model string) bool {
		return resolvedModelTier(catalog, provider, model) == "local"
	}
}

func resolvedCloudModel(catalog *providers.Catalog) func(providers.Provider, string) bool {
	return func(provider providers.Provider, model string) bool {
		return resolvedModelTier(catalog, provider, model) == "cloud"
	}
}

func resolvedModelTier(catalog *providers.Catalog, provider providers.Provider, model string) string {
	if catalog != nil {
		entry, ok := catalog.Lookup(provider.Name, model)
		if ok && entry.ProviderFingerprint != "" && entry.ProviderFingerprint == providers.Fingerprint(provider) && (entry.Tier == "local" || entry.Tier == "cloud") {
			return entry.Tier
		}
	}
	return provider.Locality
}
