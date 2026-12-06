package main

import (
	"context"
	"fmt"

	"zbot/agent-jk/wards"
	"zbot/agent-jk/wardtools"
	"zbot/shard/engine/config"
	"zbot/zh/domain"
)

// openWards is the product's ward factory, called by the recipe once the
// home is resolved and the config loaded: resolve the vault root (rule 1:
// user-owned knowledge OUTSIDE ~/.zbot, default ~/Documents/wards), seed
// its archetype templates write-once, run the additive v2 migration, open
// it — under the recipe's context, so a cancelled boot cancels here too.
// The staged-deletion recovery needs the session store and runs in the
// recipe.
func openWards(ctx context.Context, home string, cfg config.Config) (domain.WardProvider, error) {
	root, err := wards.ResolveVaultRoot(cfg.Wards.VaultRoot, home)
	if err != nil {
		return nil, err // names config.yaml: wards.vault_root and the reason
	}
	if err := wards.Bootstrap(ctx, root); err != nil {
		return nil, fmt.Errorf("ward vault bootstrap: %w", err)
	}
	if err := wards.MigrateV2(ctx, root); err != nil {
		return nil, fmt.Errorf("ward vault v2 migration: %w", err)
	}
	vault, err := wards.Open(ctx, root)
	if err != nil {
		return nil, fmt.Errorf("ward vault open: %w", err)
	}
	return wardProvider{vault: vault}, nil
}

// wardProvider is the seam's provider: the vault for the policy surfaces,
// a fresh sticky host per session built over it (the product's host and
// tools — agent-jk/wardtools, which satisfy domain.WardHost).
type wardProvider struct{ vault *wards.Vault }

var _ domain.WardProvider = wardProvider{}

func (p wardProvider) Vault() domain.WardVault  { return p.vault }
func (p wardProvider) NewHost() domain.WardHost { return wardtools.NewHost(p.vault) }
