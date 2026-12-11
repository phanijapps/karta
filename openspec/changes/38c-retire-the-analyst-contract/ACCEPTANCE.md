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
pass daemon ./server TestRetiredAnalysisRowsDoNotReplay TestReplayPagesPastRetiredRows TestReplayDoneOnAnExactPage TestSSEFramesAttributed TestSessionStateCarriesNoAnalysis TestSessionState TestOriginalResearchIntentStateIsOptionalAndIndependent && echo "AC1 MET"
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
| 38c.3 the replay pages past retired rows | the cursor not advanced for a skipped row | `the row after a page of retired rows never reached the client` |
| 38c.3 the boundary frame names the last frame delivered | `writeReplayDone(w, afterID, …)` — the store cursor instead | `replay_done = map[count:1 last_event_id:evt-l]` (a skipped row's id) |

## The UI round (Playwright, the tree's own suite)

The first run failed twelve specs: a careless cut in `Chat.svelte` had removed the effect that opens the right panel for a research session — restored. Then the popover: its original-purpose section had lost the availability notes (restored, minus the payload); the (i) stayed disabled for a run with only a model selection (the run's model is telemetry too); the run details were not there mid-run (a run's first step frame re-reads the state once). Eight specs whose subject was the analyst's live chip (decision ordering ×7, the stale-decision chip) were deleted; the rest read "Run details". 261 passed.

## Review round 1 (`zbot-reviewer`, read-only over ab4d70c)

1 P0, 4 P1, 6 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P0 the replay paged by delivered frames: a page with a retired row ended the replay early, and an all-retired page looped on the same cursor (found by the author's own check before the review returned; the first cut of the fix had the loop) | `dbSessionEventsPage` returns the cursor (the last row read, delivered or skipped) and whether the store may hold more | `TestReplayPagesPastRetiredRows` — plant: `the row after a page of retired rows never reached the client` |
| P1 AC2's grep matched the author's own comments | the comments reworded | AC2 |
| P1 deleting `intent_stream_test.go` dropped `TestSSEFramesAttributed` (attribution was not the analyst's) | restored in `sse_frames_test.go`, with the analysis row asserted absent | `TestSSEFramesAttributed` |
| P1 the run-details facts list lost its CSS and rendered empty without a model | shown only with a model; the former `.analysis-meta` rules under `.analysis-facts` | Playwright (261) |
| P1 living docs contradicted 38c (the product record's "rows replay", the deck's state sample and "old rows replay" line and a deferred gap, the frontend shell's decision-ordering protocol) | all updated | — |
| P2 the TUI's retired switch case; the live SSE path unguarded; an unused import, an unused helper, a reconnect edge in the mid-run refresh (a replayed previous-turn step) | the case removed; `isRetiredKind` on the live path too; the refresh gated by the frame's stamp against the run's start; the helper removed | — |
| P2 user-facing copy still advertised intent analysis and provisioned skills; stale comments in `client.ts` and `timeline.svelte.ts` | reworded | — |
| P2 stale Go doc comments on three edited daemon files | updated | — |
| P2 contract descriptions, the conformance manifest's obsolete `analysis.precedence` gap, the intent package document, two architecture docs, retired keys in Playwright mocks | all updated; codegen re-run (descriptions are contract) | — |

## Review round 2 (`zbot-reviewer`, read-only over ef54209 — closing)

No P0; 2 P1, 3 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1-1 `replay_done.last_event_id` wiped to "" on an exact page multiple (an empty tail page returned a zero cursor) and named a SKIPPED retired row when retired rows trailed the delivered ones | the cursor starts at the id it was given; the boundary frame names the last frame DELIVERED (`lastID`), the store cursor pages | `TestReplayDoneOnAnExactPage` (100 rows → `evt-x099`, count 100); `replay_done` asserted in the two replay tests — plant: the store cursor passed to `writeReplayDone` → `replay_done = map[count:1 last_event_id:evt-l]` |
| P1-2 ACCEPTANCE: AC1 omitted the round-1 tests and the plant table its second row | AC1 names seven server tests; three plant rows | — |
| P2 one contract description missed (`ChatSendRequest.session_id`); retired keys left in four Playwright state mocks; two stale comments | all fixed; codegen re-run | — |

## Review round 3 (`zbot-reviewer`, read-only over 45f8f24 — closing)

No P0, no P1, 1 P2 — fixed: two Playwright state mocks (`steering`, `workspace-themes`) still carried the retired `intent_analysis` key inline; both stripped.
