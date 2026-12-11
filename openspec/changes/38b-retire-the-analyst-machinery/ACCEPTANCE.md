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
pass shards/engine ./intent TestRunGoalEmitsNoAnalysisEvent TestLocalOnlyRejectsCloud TestAgentPinIsBoundBeforeTheRun TestExplicitLocalSelectionIsNotRaised TestContinuationReusesOriginalWithoutAnalystOrOldPlan TestResearchAdmissionDoesNotClaimRejectedModelAndCleansFailedStart TestWrapperForwardsGrants TestBudgetInputNamesTheBudget && pass shards/engine ./seams TestResearchIntentEndToEndAcrossContinuationAndRestart && echo "AC1 MET"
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
