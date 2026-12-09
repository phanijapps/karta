//go:build einohand

package boot

// The HAND build's engine wiring (23): einohand, mounted on the seam with
// the inputs it can take; the eino-only machinery (evidence review,
// history admission, local-model fallback, restricted admission, the
// compactor) is not run, and the routes that depend on it answer
// unavailable; ward hosting is the hand build's own (session hosts, 20).
// The eino engine is not compiled into this build.

import (
	"context"
	"fmt"
	"log"
	"sync"

	"zbot/engine/einohand"
	"zbot/shard/engine/hooks"
	"zbot/shard/engine/modelrouting"
	zbotstore "zbot/shard/engine/store"
	"zbot/zh/domain"
)

// mountEngine constructs einohand, publishes it on the seam slot from the
// root scope (it has no piece of its own: nothing to withdraw at
// shutdown), and fills the kit with what this build has.
func (m *mounts) mountEngine(ctx context.Context, in engineMountInputs, kit *engineKit) error {
	if in.cfg.EngineLoop != "" && in.cfg.EngineLoop != "adk" {
		log.Printf("einohand: engine_loop %q is not read by this build; einohand has one run path", in.cfg.EngineLoop)
	}
	kit.catalog = restoreCatalog(in.db, in.provStore)
	kit.budget = modelrouting.ModelInputBudget(in.provStore, kit.catalog)
	// Session hosts (20): the shell is the default path — a plain command
	// runs in the session's run directory, a ward is a place entered with
	// `karta ward use`; each run's capabilities are the research plane's
	// plus the session host's (the ward tools and the shell). The hosts
	// bind the session on every enter, so the shared binder has nothing to add.
	hosts := newWardHosts(in.wardProvider, in.db, in.bus, in.paths.Home)
	kit.bindWards = func(*zbotstore.Store) {}
	kit.ensureWard = hosts.ensure
	kit.activeWardName = hosts.active
	kit.runDir = hosts.runDir
	// A budget the router cannot resolve must not become "no guard" (the
	// router's own rule: never a silent clamp): einohand gets a ceiling no
	// request fits, so the run fails before the model is called — said once.
	var budgetOnce sync.Map
	unresolvable := func(providerName, modelID string) {
		if _, seen := budgetOnce.LoadOrStore(providerName+"/"+modelID, true); !seen {
			log.Printf("einohand: no input budget for %s/%s: runs on it will be refused", providerName, modelID)
		}
	}
	eng := einohand.New(einohand.Deps{
		Providers: in.provStore,
		Store:     in.db,
		Bus:       in.bus,
		// the research plane, read per run: builtins never (einohand's
		// rule), memory and knowledge through it, the live MCP executor's
		// tools once the tool plane has mounted
		Tools:           in.caps.ProviderFor(domain.PlaneResearch),
		ToolsForSession: hosts.toolsFor(in.caps),
		RunDir:          hosts.runDir,
		WardHost:        hosts.host,
		Snapshot:        in.reg.Snapshot,
		Hooks:           &hooks.Runner{Snapshot: in.reg.Snapshot},
		InputBudget: func(providerName, modelID string) int {
			n, err := kit.budget(providerName, modelID)
			if err != nil {
				unresolvable(providerName, modelID)
				return 1 // fail closed: every request exceeds a one-byte ceiling
			}
			return n
		},
	})
	if err := m.publishEngine(eng); err != nil {
		return err
	}
	// ward hosting is the session hosts' (20, above); with no ward
	// provider (the bare daemon) a session's ward stays bound in the store
	// and its runs proceed unhosted — a valid state (05)
	// 24: Quick Chat gets the one tool too — the same parser, verb table and
	// hooks as research, over the chat plane's guarded capabilities.
	kit.engineName = "einohand"
	kit.defaultSteps = einohand.DefaultMaxSteps
	kit.chatTools = func(typed []domain.Tool, sessionID string) []domain.Tool {
		return []domain.Tool{einohand.NewCommandTool(einohand.CommandToolOptions{
			Tools: staticProvider{typed}, Hooks: &hooks.Runner{Snapshot: in.reg.Snapshot},
			Store: in.db, Bus: in.bus, SessionID: sessionID, RunDir: hosts.runDir,
			Description: "Run a bash command (bash -lc) in this chat's working directory (its ward's, or the chat's run " +
				"directory when no ward is entered — `karta ward list` / `karta ward use NAME`); output is bounded and the " +
				"full text is kept: print what you need. Karta's own capabilities are commands whose FIRST word is karta: " +
				"`karta help` lists what this chat may use and `karta help VERB` a verb's arguments — for example " +
				"`karta memory recall \"the auth decision\"` or `karta memory remember --json {\"observations\":[{\"kind\":\"fact\",\"content\":\"…\"}]}`. " +
				"(Inside a script, `karta` is not reachable from this chat yet.)",
		})}
	}
	return nil
}

// publishEngine puts an engine on the seam slot from the root scope — the
// plate's engine piece is eino's; an engine without a piece publishes
// itself here, once, for the daemon's lifetime.
func (m *mounts) publishEngine(eng domain.AgentEngine) error {
	if _, err := m.engine.Provide(m.plate.Root(), eng); err != nil {
		return fmt.Errorf("publish engine on the seam: %w", err)
	}
	return nil
}

// staticProvider fixes a tool set as a provider.
type staticProvider struct{ tools []domain.Tool }

func (p staticProvider) Tools() []domain.Tool { return p.tools }
