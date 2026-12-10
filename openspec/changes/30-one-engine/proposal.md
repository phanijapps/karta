# 30 — one engine: einohand

## Why
The owner's direction for the `alpha-hand` line: retire the eino engine completely and make einohand the engine. Everything the line adds next — the meter, the model-decided budget, skills as index rows — lands on one engine; keeping the second alive means building each twice and testing two products.

## What
- **The build-time switch goes.** `daemon/boot`'s `einohand`-tagged files lose the tag; the `!einohand` wiring (`engine_eino.go`, session state, eviction, evidence review, the recovery piece) is deleted; `engine_einohand.go` is the one wiring; `engineKit` keeps only what the recipe uses.
- **`engines/eino` is deleted** (module, workspace entry, replaces). With it, what only it used: `shards/engine/recoverypiece`, `shards/engine/retrieval` (`karta_fetch_url` + the source index), `shards/memory/tools` (the typed memory tools), and the functions only it called (`compaction.ReclaimableSpan`, `modelrouting.ResolvedCloudModel`, `store.QueryChildExecutions`, `domain.BuiltinClassOf`/`HasStableBuiltin`, `synthesis.Service.CanReuse`/`Closing`) — the deadcode ratchet measures zero again, without an allowlist.
- **One product.** `task build:agent-jk` builds the product (einohand) and the `karta` client beside it; the `-hand` tasks, the `product-hand` conformance target (kept as an alias for old scripts) and the `engine:`/`engine_loop:` config keys are retired — a home that still names them loads and hears it once.
- Gates: rule 6.4 checks the daemon's closure carries `zbot/engine/einohand` and never `zbot/engine/eino`; rule 6.6 lists one engine; hygiene's positive control is that its roots resolve (the old floor lived in the deleted engine).

## Not in this change
Retiring the pre-run analyst's machinery (38 — it never runs now; the Settings card says off); the prompt kinds' `eino.*` lines (31); compaction policies (37); agents/delegation (F7). The Eino *library* stays under `engines/einohand` (rule 5.1); retiring the library is its own decision.

## Impact
`engines/` (one module), `daemon/boot`, `daemon/apiconformance`, `shards/engine/{config,compaction,modelrouting,synthesis,store}`, `shards/memory`, `zh/domain`, `Taskfile.yml`, `scripts/{gates,hygiene-gates}.sh`, `desktop` tests' config, the constitution and package documents, `docs/`, the specs `agent-engine` / `engine-delegation` / `dev-agent-tooling`.
