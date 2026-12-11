# 38b — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — no analysis rides a run; the kept rules hold

```bash
pass shards/engine ./intent TestRunGoalEmitsNoAnalysisEvent TestARetiredInputRendersNothing TestLocalOnlyRejectsCloud TestAgentPinIsBoundBeforeTheRun TestExplicitLocalSelectionIsNotRaised TestContinuationReusesOriginalWithoutAnalystOrOldPlan TestResearchAdmissionDoesNotClaimRejectedModelAndCleansFailedStart TestWrapperForwardsGrants TestBudgetInputNamesTheBudget && pass shards/engine ./seams TestResearchIntentEndToEndAcrossContinuationAndRestart && pass shards/engine ./config TestKindsLoseTheRetiredInputs TestAPre36KindLandsOnTheCurrentShape TestKindsGainTheMCPSection && pass daemon ./boot TestIntentRecipeWiresThePrompt && echo "AC1 MET"
```

## AC2 — nothing of the analyst is reachable

```bash
! grep -rn 'intent.Analyzer\|IntentModelCatalog\|ReadIntentSettings\|ValidateIntentPlan\|ParseIntentAnalysis' --include=*.go zh shards daemon engines agent-jk && echo "AC2 MET"
```

## AC3 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac38b-verify.log && echo "AC3 MET"
```

## Each one FAILED on the base first (`factory/38a ce35d58`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `the stream must be the engine's own: [… {Kind:session …} … analysis_bypassed …]` — the bypass event rode every run | 1 |
| AC2 | the analyzer, its catalog, the settings reader and the validators were all reachable | 1 |
| AC3 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 38b.2 no analysis event rides a run | a bypassed event forwarded after the engine's first | `the stream must be the engine's own: […]` |
| 38b.3 the recipe wires the prompt | `RenderResearch` left out of the wrapper's config | `the wrapper's wiring: renderer=false steps=48 engine=true snapshot=true` |
| 38b.3 the retired inputs leave before the MCP carry | the two migrations swapped | `a pre-36 kind did not land on the current shape` |

## The verify round (`task verify` on `27d8281` failed at the CLI's product conformance)

Three defects the tree's own suites could not see, all fixed before any merge:

| Defect | Found by | Fix | Test |
|---|---|---|---|
| the recipe handed the wrapper no `RenderResearch` — every product goal run failed "no prompt renderer wired" | the product conformance (`research.one-schema-run`) | `RenderResearch: d.renderResearch` | `TestIntentRecipeWiresThePrompt` — plant: `renderer=false …` |
| a home's research kind still listed `task_analysis`/`ward_step`, now without a supplier — the renderer refused the kind | the product conformance | the two inputs supplied as empty; `migrateRetiredInputs` removes the lines once (before 36's carry, whose tail is `context`, `skills`) | `TestARetiredInputRendersNothing`, `TestKindsLoseTheRetiredInputs` |
| the scenario `research.shell-by-default` demanded an `analysis_bypassed` row | the product conformance | it asserts no `analysis_*` row | the scenario |

## Review round 1 (`zbot-reviewer`, read-only over 27d8281)

3 P0 (the three above — already fixed in the working tree when the review read it), 1 P1, 5 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 the rewritten stream forwarder returned on the caller's `ctx.Done()`: the server's request context dies at the 201, so the lease would release early and a run past 64 events would deadlock the engine's buffer | the loop drains `events` to the engine's closure, as the base did (the send is best-effort) | by reading (the server's lease test is the conformance's) |
| P2 dead remnants: `StepBudget`, `IntentTestResult`, the `Max*` clamp consts; `config/intent.go`'s two consts | removed; the complexity values' comments say what they are now | deadcode 0 |
| P2 an unused `bus` in `intentDeps`; `applyOrchestrator` returned a string nobody read | removed; returns nothing | — |
| P2 production-dead helpers kept alive by tests only | recorded in D3 (modelrouting's validators, the store's analysis writes, `sysprompt.TaskAnalysis`/`WardStep`) | — |
| P2 test gaps: no unit test titled a session or checked `DefaultSteps → MaxSteps`; the seams fixture passed `"x"` for the goal | `TestRunGoalEmitsNoAnalysisEvent` asserts both; the fixture forwards the goal | — |
| P2 stale analyst/bypass mentions in the product record, the feature deck, the boot and shard documents, two boot comments | all updated | — |

## Review round 2 (`zbot-reviewer`, read-only over 1fdcf93 — closing)

No P0, no P1, 3 P2 — all fixed: two broken sentences from the doc edits and five documents still describing the analyst (config, resource-index and intent-piece documents, a test comment, the product record, the feature deck's slide 5); the records said the retired inputs were "the owner's to drop" where the wrapper supplies them empty and the migration drops them, AC1 omitted `TestARetiredInputRendersNothing`, D4/D5 were out of order; the chained pre-36 migration had no direct test — `TestAPre36KindLandsOnTheCurrentShape` pins the order.
