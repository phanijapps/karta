# 38c — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — nothing of the analyst reaches a client

```bash
pass daemon ./server TestRetiredAnalysisRowsDoNotReplay TestSessionStateCarriesNoAnalysis TestSessionState TestOriginalResearchIntentStateIsOptionalAndIndependent && echo "AC1 MET"
```

## AC2 — the contract and the UI carry none of it

```bash
! grep -n 'IntentAnalysis\|analysis_\|intent_analysis\|IntentModelProposal' contracts/openapi.yaml | grep -v 'analysis_availability\|retired (38c)\|no analysis is made' && ! grep -rn 'IntentAnalysisPayload\|intentAnalysis\|analysisText\|Task Analysis' agent-jk/ui/src --include=*.svelte --include=*.ts | grep -v 'schema.d.ts' && echo "AC2 MET"
```

## AC3 — the oracle (a contract change: `CONTRACT_CHANGE=1`)

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac38c-verify.log && echo "AC3 MET"
```

## Each one FAILED on `alpha-hand` first (`a16d706`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `a retired analysis row reached the client ("event: analysis_")`; `the state of sess-r carries a recorded analysis ("intent_analysis")` | 1 |
| AC2 | the schemas, the kinds, the payload, the chip and the popover | 1 |
| AC3 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 38c.3 the retired rows never replay | the replay skip disabled | `a retired analysis row reached the client ("event: analysis_")` |

## The UI round (Playwright, the tree's own suite)

The first run failed twelve specs: a careless cut in `Chat.svelte` had removed the effect that opens the right panel for a research session — restored. Then the popover: its original-purpose section had lost the availability notes (restored, minus the payload); the (i) stayed disabled for a run with only a model selection (the run's model is telemetry too); the run details were not there mid-run (a run's first step frame re-reads the state once). Eight specs whose subject was the analyst's live chip (decision ordering ×7, the stale-decision chip) were deleted; the rest read "Run details". 261 passed.
