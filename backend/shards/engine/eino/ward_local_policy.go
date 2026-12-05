package eino

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"zbot/backend/agent-jk/wards"
	"zbot/backend/shards/tools/core"
)

// A run may not enter a local-only ward after its model and compactor were
// resolved. It must start in that ward so the policy applies before analysis.
type guardWardPolicy struct {
	inner  tools.Tool
	in     runInput
	create bool
}

func (g guardWardPolicy) Def() tools.Def { return g.inner.Def() }

func (g guardWardPolicy) Exec(ctx context.Context, args string) tools.Result {
	if g.in.localOnly {
		return g.inner.Exec(ctx, args)
	}
	var input struct {
		Name      string `json:"name"`
		Archetype string `json:"archetype"`
	}
	if json.Unmarshal([]byte(args), &input) != nil {
		return g.inner.Exec(ctx, args)
	}
	root := g.in.wardHost.Vault().Root()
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
	local, err := wards.ReadLocalOnly(dir)
	if err != nil {
		return tools.Result{Err: err}
	}
	if local {
		return tools.Result{Err: fmt.Errorf("local-only ward must be selected before starting the run")}
	}
	return g.inner.Exec(ctx, args)
}
