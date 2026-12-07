# Impact map — 16-models-dev-catalog

Where Karta's model facts come from today, every place that consumes
them, and what the change touches. Read with proposal.md (why) and
design.md (how). Paths are from the repo root; `~/.zbot` is the
operator's home. Measured on `main` @ `b122d92`, 2026-12-07.

## 0. The facts, in one table

| Fact | Where it comes from today | Web-searched by hand? | Under 16 |
|---|---|---|---|
| Which models a credential can use | `GET {base}/models` per provider | no | **kept** — a catalog cannot know a plan (12 discovered vs 21 listed on z.ai) |
| A local model's context window | Ollama `POST /api/show` | no | **kept** — first after the operator's file |
| A cloud model's context window (the "min tokens") | `builtinLimits` in `shards/engine/providers/limits.go` — 28 rows, longest prefix, comments citing vendor pages | **yes** | **replaced** where the snapshot knows the id (20 rows); 8 local rows stay |
| The operator's own override | `~/.zbot/config/providers/model_limits.yaml` | the operator's | **kept** — first word |
| Max output tokens | nowhere — the intent analyst sends the *context window* as `max_tokens` and retries without it on rejection | — | carried and shown; applying it is extension **E2** |
| Output reserve | file's `reserve_output`, else 64,000 | — | unchanged |
| Tool-call support | Ollama's `capabilities` only — unknown for every cloud model | — | **known** for provider-bound matches |
| Locality tier (local/cloud) | Ollama remote metadata + endpoint; the operator's `locality` | the operator's | **unchanged by design** — never from the snapshot |
| The model emits reasoning | read from the stream (`reasoning_content`) | no | unchanged |
| The model accepts a reasoning effort, and which levels | `lowEffortReasoning` hard-codes "z.ai glm-5.3* accepts `low`"; agents declare `reasoning_effort` from a fixed enum | **yes** | not in the proposal as written — extension **E1** |
| Name, family, modalities, cost, release date | nowhere | — | in the snapshot; unused for now |

## 1. Sources

| Path | Role | Under 16 |
|---|---|---|
| `shards/engine/providers/limits.go` — `builtinLimits` | the hand table: 28 rows | → 8 residual rows (`qwen3.5:397b`, `gpt-oss`, `llama3.1`, `llama3.2`, `qwen3:32b`, `bge-large`, `mxbai-embed-large`, `snowflake-arctic-embed`); guard test: a residual id may not exist in the snapshot |
| `shards/engine/providers/limits.go` — `Resolve`, `ResolveWindow`, `WindowSource` | the ONE chain: file → ollama → table → fallback | → file → ollama → **catalog** → table → **catalog-min** → fallback; two enum values |
| `shards/engine/providers/ollama.go` — `DiscoverWindows` | Ollama window, tools, tier | unchanged |
| `shards/engine/providers/client.go` — `ListModels` | availability | unchanged |
| `shards/engine/intent/analyzer.go` — `lowEffortReasoning` | "z.ai glm-5.3* accepts `reasoning_effort=low`" | **E1**: read the snapshot (`zai/glm-5.3`: effort `low/high/max` — no `medium`) |
| `shards/engine/registry/agents.go` — `ReasoningEffort`, `MaxOutputTokens` | per-agent declarations (enum low\|medium\|high\|none) | unchanged in 16; **E1** adds a load warning when the pinned model does not accept the level |
| `~/.zbot/config/providers/model_limits.yaml` | the operator's table; its header documents the *old* chain (donor-era text; nothing seeds it now) | kept; header becomes stale → an upgrade note / seeded rewrite |
| **new** `shards/engine/modelsdev` (+ `bundle/`, `cmd/bundle`) | the pinned snapshot, identity, the refresh | added |

## 2. The window and every place it lands

```
providers.Resolve / ResolveWindow            ← the one chain (limits.go)
│
├─ modelrouting.ModelInputBudget  (modelrouting/budget.go)
│    window − reserve → the engine's InputBudget
│    └─ eino.Adapter.InputBudget  (eino/contextbudget.go)
│         ├─ eino/request_budget.go   over-budget preflight; compaction target = 70 % of the budget
│         ├─ eino/adkrun.go           the budget asked once per run
│         └─ compaction.Service       (compaction/compaction.go) — the summarizer preflights the same budget
│              wired in daemon/boot: boot.go, session_state_wiring.go (wireCompactor),
│              session_eviction.go, evidence_review.go (inputBudget per candidate)
│
├─ daemon/boot/analyst.go  analysisWindow → intent.Analyzer.Window
│    └─ shards/engine/intent/analyzer.go   max_tokens = the window; safety valve at window − 4,000;
│                                          one retry without max_tokens when rejected   ← E2 changes the quantity
│         wired in daemon/boot/intentwiring.go
│
├─ daemon/server/intent_handlers.go   effective settings: context_window + window_source
│    └─ UI  features/settings/advanced/IntentAnalysisCard.svelte  sourceLabel()
│
└─ daemon/server/models_handlers.go   GET /api/models: effective_window, window_source, input_budget
     └─ UI  ModelPicker.svelte (ids only) · CLI  agent-jk/cmd/zbot/api.go FirstModel (first provider/model)
```

**So the number a model resolves to decides when Karta compacts and when
it refuses a request** — a window 8× too small means compaction 8× too
early. That is why provider-qualified identity (design D4) is the core of
the change, not a detail.

Not connected today: `daemon/chat/chat.go` bounds chat history by
`HistoryBound = 200` **rows**, not by any model window. Adjacent; its own
change.

## 3. Catalog facts and every place they land

```
providers.Catalog  — Snapshot / Lookup / ModelOrID   (+ the Enrich hook: 16)
│
├─ modelrouting/catalog_policy.go
│    ResolvedModelTier (tier: provider report / operator — never the snapshot)
│    candidates for the intent analyzer  "tier=…, tools=…, context=…"
│    ModelProposalValidator             refuses a model whose tools are unknown
│    → BEHAVIOR CHANGE: a model on a non-Ollama provider becomes proposable (today all are refused)
├─ daemon/boot/evidence_review.go   independent-reviewer candidates (tools + tier filter)
│    → BEHAVIOR CHANGE: more candidates
├─ daemon/boot/session_eviction.go  catalog.WithSnapshot
├─ shards/engine/store/catalog.go   persisted rows (SQLite model_catalog) — unchanged; enrichment is derived at read
└─ daemon/server/models_handlers.go the listing
```

## 4. Reasoning is three different things

| | What | Where | Under 16 |
|---|---|---|---|
| a | the model **emits** reasoning | `providers/chat.go` (`ReasoningContent`) → `messages.reasoning` → `Chat.svelte` Thinking block | unchanged (model-agnostic) |
| b | the model **accepts an effort**, and which levels | `intent/analyzer.go:124` hard-coded family fact; `registry/agents.go` enum + validation; agent files (`reasoning_effort:`); `eino/contextbudget.go` `DefaultEffortOption`; `eino/adapter.go`, `eino/delegation.go`, `eino/mw_usage.go`; `daemon/boot/serve.go` | **E1** |
| c | reasoning-token **accounting** | `eino/mw_usage.go` | unchanged |

Measured in the snapshot (`reasoning_options`): `zai/glm-5.3` effort
`low/high/max`; `zai/glm-4.5` toggle only; `openai/gpt-5.4-pro`
`medium/high/xhigh` (no `low`); `anthropic/claude-opus-4-8` toggle +
`low…max`. 1,836 models declare none. An agent pinned to `glm-5.3` with
`reasoning_effort: medium` is sending a level the model does not list —
the snapshot can say so at load.

## 5. "Max tokens" today

- Nobody knows it. `intent/analyzer.go:280` sends `max_tokens` equal to
  the **context** window — the wrong quantity — and survives by retrying
  without it when the provider objects (`MaxTokensDropped`).
- Agents may declare `max_output_tokens` — opt-in, because the operator
  has to know the endpoint accepts the field.
- 16 as written carries `output_limit` and shows it (design D8).
  **E2**: the analyst asks for the model's output limit when the
  snapshot knows it (provider scope), else today's behavior.

## 6. Surfaces

| Surface | File | Change |
|---|---|---|
| Contract | `contracts/openapi.yaml` — `WindowSource`, `ModelEntry` (its description states the old order), `ModelCatalog`, three `IntentAnalysis*` schemas that ref `window_source` | two enum values; four fields; provenance; the refresh operation; description text |
| Settings · Providers | `features/settings/Providers.svelte` | the Model metadata block (provenance, stale marker, Refresh, outcome) |
| Settings · Intent analysis | `features/settings/advanced/IntentAnalysisCard.svelte` | `sourceLabel()` gains `catalog` / `catalog-min`; **its fallback label says "32k fallback" — the code's fallback is 128,000** (fixed with the label) |
| Chat | `entities/timeline-event/analysisText.ts`, `Chat.svelte` analysis line | window text only; unchanged |
| Header picker | `shared/ui/ModelPicker.svelte` | ids only; optional badges later |
| CLI | `agent-jk/cmd/zbot/api.go` | `FirstModel` reads the listing; unchanged |
| Operator home | `~/.zbot/config/providers/model_limits.yaml` (header), `~/.zbot/agents/*.md` (`reasoning_effort`), `~/.zbot/config/intent-analysis.json` | the file's header goes stale; **E1** may warn on effort |

## 7. Records

| Kind | Items |
|---|---|
| Specs (MODIFIED in 16) | `model-catalog` (3 requirements), `intent-analysis` (1; its "else 32,000" is stale — the code says 128,000), `settings-shell` (1), `model-providers` (1) |
| Specs (ADDED) | `model-metadata` |
| Specs stating "the budget" without its source — **unchanged** | `agent-engine` ("The model context is budgeted", "Over-budget requests stop before dispatch"), `simple-chat` ("Provider context windows are exchange-complete") |
| Specs **E1** would touch | `config-registry` ("Agent reasoning effort"), `intent-analysis` (the analyst's default effort) |
| Docs | `shards/engine/providers/AGENTS.md`; `docs/product/product-context.md`; `docs/architecture/intent-analysis-enhancement-plan.md` (§ on token limits); root `AGENTS.md` rule 1 (the exception) |
| Constitution | rule 1, scoped exception (c) |
| Tests that pin the old chain or rows (16 files) | `shards/engine/providers/{limits,catalog,ollama,providers,names}_test.go`; `shards/engine/store/catalog_test.go`; `shards/engine/intent/{analyst,wrapper,limits,analysis,packet}_test.go`; `shards/engine/compaction/compaction_test.go`; `daemon/server/{server,crud,intent_handlers,distillation_handlers}_test.go`; conformance scenarios |
| Gates | 500-LOC budget on `limits.go`/`catalog.go`; deadcode (the deleted rows cite nothing callable — n/a); contract drift (`CONTRACT_CHANGE=1`); `task verify` |

## 8. Not impacted — said explicitly

Provider discovery and credentials; Ollama's `/api/show`; locality and
`prefer_tier`; the stream's reasoning capture and the Thinking UI; the
SQLite `model_catalog` rows (no migration); distillation (no window use);
research/wards/chat tool planes.

## 9. What a user would notice after 16

| Where | Before | After |
|---|---|---|
| z.ai `glm-4.7-flash` | window 131,072 (hand row, stale) | 202,752 (z.ai's published limit) |
| z.ai `glm-5.x` | 1,048,576 (OpenRouter's number) | 1,000,000 (z.ai's) — −4.6 % |
| a model on a non-Ollama provider, Intent analysis | "tool capability is unsupported or unknown" — refused | accepted when its provider is bound |
| Settings · Intent analysis | source "limits table" / "32k fallback" | "models.dev (z.ai)" / "smallest of 132 providers" / "128k fallback" |
| an unbound provider's `glm-5.3` | 1,048,576 (hand row applied to any provider) | 131,072, labelled `catalog-min`, hint to pin |

## 10. Gaps between the proposal as written and "replace the web-searched facts"

- **E1 — Reasoning effort becomes data.** Provider-bound `reasoning` +
  `reasoning_options` fill the model; `lowEffortReasoning` reads them
  (operator setting first; unknown model → provider default); an agent's
  `reasoning_effort` the pinned model does not accept is a load warning,
  not an error; the enum is not widened. Specs: `config-registry` +
  `intent-analysis`. Small: one function, one validation, two tests.
- **E2 — The max output becomes real.** The intent analyst sends
  `max_tokens` = the model's output limit when known (provider scope),
  else the window as today. Spec: `intent-analysis`. Small; removes a
  class of "provider rejected max_tokens" retries.
- **Adjacent, not model facts:** chat history bounded by rows (200),
  not tokens — its own change.

Recommendation: fold E1 and E2 into 16 (they are the "reasoning" and
"max tokens" in the operator's definition of *replace*); keep the rest as
recorded.
