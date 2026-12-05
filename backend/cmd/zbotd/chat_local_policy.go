package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"zbot/backend/internal/modelrouting"
	"zbot/backend/internal/providers"
	"zbot/backend/internal/store"
	"zbot/backend/internal/tools"
	"zbot/backend/internal/wards"
	"zbot/backend/internal/wardtools"
)

func chatLocalModelPolicy(host *wardtools.Host, db *store.Store, catalog *providers.Catalog) func(string, providers.Provider, string) error {
	return func(sessionID string, provider providers.Provider, model string) error {
		local, err := db.SessionLocalOnly(sessionID)
		if err != nil {
			return err
		}
		if active := host.Active(); active != nil {
			wardLocal, err := wards.ReadLocalOnly(filepath.Join(host.Vault().Root(), active.Name))
			if err != nil {
				return err
			}
			if wardLocal {
				if err := db.MarkSessionLocalOnly(sessionID); err != nil {
					return err
				}
				local = true
			}
		}
		if local && !modelrouting.ResolvedLocalModel(catalog)(provider, model) {
			return fmt.Errorf("local-only session requires a known local model; clear the session before using a cloud model")
		}
		return nil
	}
}

type chatWardGuard struct {
	inner         tools.Tool
	host          *wardtools.Host
	db            *store.Store
	sessionID     string
	local, create bool
}

type chatMemoryGuard struct {
	inner     tools.Tool
	db        *store.Store
	sessionID string
}

func (g chatMemoryGuard) Def() tools.Def { return g.inner.Def() }

func (g chatMemoryGuard) Exec(ctx context.Context, args string) tools.Result {
	local, err := g.db.SessionLocalOnly(g.sessionID)
	if err != nil {
		return tools.Result{Err: err}
	}
	if local {
		return tools.Result{Err: fmt.Errorf("local-only sessions cannot write shared memory")}
	}
	return g.inner.Exec(ctx, args)
}

func (g chatWardGuard) Def() tools.Def { return g.inner.Def() }

func (g chatWardGuard) Exec(ctx context.Context, args string) tools.Result {
	var input struct {
		Name      string `json:"name"`
		Archetype string `json:"archetype"`
	}
	if json.Unmarshal([]byte(args), &input) != nil {
		return g.inner.Exec(ctx, args)
	}
	root := g.host.Vault().Root()
	var dir string
	if g.create {
		arch := strings.TrimSpace(input.Archetype)
		if arch == "" {
			arch = "generic"
		}
		if arch != "generic" && arch != "research" {
			return g.inner.Exec(ctx, args)
		}
		dir = filepath.Join(root, ".templates", arch)
	} else {
		name := strings.TrimSpace(input.Name)
		if name == "" || name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, `/\\`) {
			return g.inner.Exec(ctx, args)
		}
		dir = filepath.Join(root, name)
	}
	restricted, err := wards.ReadLocalOnly(dir)
	if err != nil {
		return tools.Result{Err: err}
	}
	if restricted {
		if !g.local {
			return tools.Result{Err: fmt.Errorf("local-only ward requires a known local chat model")}
		}
		if err := g.db.MarkSessionLocalOnly(g.sessionID); err != nil {
			return tools.Result{Err: err}
		}
	}
	return g.inner.Exec(ctx, args)
}
