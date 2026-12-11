# 38b — the analyst's machinery

## Why
38a removed the analyst's endpoints and card. The machinery stayed: the wrapper's analysis switch (always bypassed since 28/30), the intent package's analyzer, router, packet builder and model routing (about 1,400 lines), the boot recipe's analyzer wiring, the settings-file reader and the contract validators — all dead on the one engine, each emitting a `analysis_bypassed` event that says so.

## What (backend only — no contract change)
- The wrapper no longer analyzes: no decision, no sanitize, no model proposals, no `analysis_*` event (the bypassed one included). It binds the run's model, composes the prompt, keeps a research session's purpose, titles the session, and runs the engine with its default budget.
- Deleted: `analysis.go`, `analyst.go`, `analyzer.go`, `analyzer_prompt.go`, `caps.go`, `packet.go`, `packetbuild.go`, `router.go`, `goal_plan.go` and their tests; the `task_analysis` and `ward_step` inputs (never filled since 28; supplied as empty and migrated out of the kind); `modelrouting.IntentModelCatalog`; the settings file (`config.IntentSettings`, `ReadIntentSettings`); the domain's contract parsing and validation (`ParseIntentAnalysis`, `Sanitize`, `ValidateIntentPlan`, `ValidateIntentModelProposals`); `resourceindex.KnownMCP`; the boot recipe's analyzer, event sink, completer accounting and the ward index it alone read. The deadcode tool named the last set; it reads 0 before and after.
- Kept, on purpose: a continuation's original goal and, for sessions analyzed earlier, that analysis as advisory text; the `analysis_*` timeline kinds and `IntentAnalysisPayload` (replay — the contract, 38c); `GoalRequest.PlanSteps`/`ModelAssignments` (always empty now; 38c with the contract); the resource index and its feed (the future session skill's data); the `intent_analysis` prompt kind and seeds (38c); the `intent_analysis.*` config keys (parsed, unread — 38d).

## Depends on
38a (the endpoints), 28/30 (the analyst already off).
