package boot

// The goal runs' composition: the wrapped engine every root goal run
// goes through — the run's model bound (the ward's orchestrator, the
// session's local-only rule), the prompt composed from the research
// kind, the session titled from its goal, a research continuation bound
// to its session's purpose. The pre-run analyst left (38b): no decision
// precedes a run and no analysis event is emitted; children, chat and
// Resume pass through. Extracted from main.go (LOC budget).

import (
	"context"
	"log"

	"zbot/shard/engine/config"
	"zbot/shard/engine/intent"
	"zbot/shard/engine/intentpiece"
	"zbot/shard/engine/modelrouting"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	zbotstore "zbot/shard/engine/store"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// intentDeps is what the intent recipe needs from the composition root
// that is not itself a piece. The registry, memory and engine arrive as
// live values read through the plate (intentpiece.Live), not from here.
type intentDeps struct {
	kit       *engineKit
	cfg       config.Config
	db        *zbotstore.Store
	provStore *providers.Store
	catalog   *providers.Catalog
	wardVault domain.WardVault // nil without a provider: no ward orchestrator, no local-only rule
	// skillRows is the session's skills for the research kind's <skills>
	// section (34): the index's rows, read fresh per run.
	skillRows func(sessionID string) []registry.SkillEntry
	// caps is the plate's capability registry: the research plane's MCP
	// roster for the <mcp> section (36).
	caps *domain.CapabilityRegistry
	// renderResearch composes a goal run's prompt from the research kind.
	renderResearch func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error)
	// renderKind composes any named prompt kind declared on an agent definition.
	renderKind func(kind string, inputs sysprompt.Inputs, dynamicOnly bool) (string, error)
}

// intentRecipe is the intent piece's Configure: it builds the engine goal
// runs use — the wrapper over the live engine. The registry, memory and
// engine are the live providers the piece read through its committed
// view. This is wiring, so it lives here in the composition root;
// intentpiece owns the lifecycle.
func intentRecipe(live intentpiece.Live, d intentDeps) (*intent.Wrapper, func(), error) {
	reg, db, eng, alayaSys, provStore, catalog, wardVault := live.Registry, d.db, live.Engine, live.Memory, d.provStore, d.catalog, d.wardVault
	wrapper := &intent.Wrapper{
		Engine:   eng,
		Snapshot: reg.Snapshot,
		// Skills on demand (34): the session's rows — name, description,
		// path — read fresh per run.
		SkillRows: d.skillRows,
		MCPServers: func() []sysprompt.MCPServer { // read per run: the roster and the manifests live
			return mcpServerLines(reg.Snapshot(), d.caps)
		},
		RecallLimitFn: func(ctx context.Context, goal string, limit int) ([]string, []string) {
			if limit <= 0 {
				limit = 8
			}
			// Memory: fused recall minus resource-index records.
			page, err := alayaSys.Recall(ctx, domain.RecallRequest{Query: goal, Limit: limit}, domain.AlayaHostContext{Source: domain.SourceAgent, AgentID: "root"})
			if err != nil {
				return nil, nil
			}
			var memory []string
			for _, h := range page.Items {
				if h.Record.Kind.IsResourceKind() {
					continue
				}
				memory = append(memory, h.Record.Content)
			}
			// Knowledge: the same fused recall's GRAPH-lane hits —
			// both alaya domains in one query, attributed by lane
			// (graph hits are knowledge-graph contributions).
			var knowledge []string
			for _, h := range page.Items {
				if h.Record.Kind.IsResourceKind() {
					continue
				}
				for _, lane := range h.Lanes {
					if lane == domain.LaneGraph {
						knowledge = append(knowledge, h.Record.Content)
						break
					}
				}
			}
			// Graph-lane hits double as memory: drop them there.
			kset := map[string]bool{}
			for _, k := range knowledge {
				kset[k] = true
			}
			memOnly := memory[:0]
			for _, m := range memory {
				if !kset[m] {
					memOnly = append(memOnly, m)
				}
			}
			return memOnly, knowledge
		},
		Cfg: intent.Config{
			RenderResearch:        d.renderResearch, // the research kind (27): a run's prompt
			RenderKind:            d.renderKind,     // agent-declared prompt_kind
			EnsureWard:            ensureWardFor(wardVault, d.kit.ensureWard),
			WardLocalOnly:         wardLocalOnlyFor(wardVault),
			WardOrchestratorModel: wardOrchestratorFor(wardVault),
			DefaultSteps:          d.kit.defaultSteps, // the engine's default, told to the model (28)
			LocalOnly:             modelrouting.WardLocalOnly(wardVault, db, d.kit.activeWardName),
			ModelIsLocal:          modelrouting.ModelIsLocal(catalog, provStore),
			BindModel:             modelrouting.BindRoutingModel(catalog, provStore),
			ExecutionBudget:       modelrouting.ExecutionDefaults(d.cfg.Execution),
			// Per-ward orchestrator: a bound ward's model override runs the
			// hosted session.
			OrchestratorModel: modelrouting.WardOrchestratorModel(wardVault, db),
			TitleSession: func(sessionID, title string) {
				if _, err := db.SetSessionTitleIfUntitled(sessionID, title); err != nil {
					log.Printf("zbotd: session %s auto-title failed: %v", sessionID, err)
				}
			},
			PrepareResearchIntent: func(sessionID, goal string) (bool, bool, string, *domain.IntentAnalysisPayload, error) {
				out, err := db.PrepareResearchIntent(sessionID, goal)
				return out.Research, out.Owner, out.Goal, out.Analysis, err
			},
			AbortResearchStart: func(sessionID, goal string, owner bool) {
				if owner {
					if err := db.DiscardUnstartedResearchClaim(sessionID, goal); err != nil {
						log.Printf("zbotd: discard unstarted research intent: %v", err)
					}
				}
				if err := db.AbandonExecution("exec-root-"+sessionID, "interrupted: the run could not start"); err != nil {
					log.Printf("zbotd: abandon unstarted research: %v", err)
				}
			},
		},
	}
	// Nothing this recipe starts outlives the wrapper: it has no undo.
	return wrapper, nil, nil
}

func ensureWardFor(vault domain.WardVault, fn func(context.Context, string, string) error) func(context.Context, string, string) error {
	if vault == nil {
		return nil
	}
	return fn
}

func wardLocalOnlyFor(vault domain.WardVault) func(string) (bool, error) {
	if vault == nil {
		return nil
	}
	return vault.LocalOnlyWard
}

func wardOrchestratorFor(vault domain.WardVault) func(string) string {
	if vault == nil {
		return nil
	}
	return vault.OrchestratorModel
}
