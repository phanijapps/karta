# 38a — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the routes are gone

```bash
pass daemon ./server TestIntentAnalysisEndpointsAreRetired && echo "AC1 MET"
```

## AC2 — no reference to the retired surface survives (UI source and tests)

```bash
! grep -rn '/api/intent-analysis\|IntentAnalysisCard\|IntentAnalysis\(Settings\|Effective\|Status\|TestRequest\|TestResult\)\|getIntentAnalysis\|putIntentAnalysis\|testIntentAnalysis' agent-jk/ui/src agent-jk/ui/tests --include=*.svelte --include=*.ts && echo "AC2 MET"
```

## AC3 — the oracle (a contract change: `CONTRACT_CHANGE=1`)

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac38a-verify.log && echo "AC3 MET"
```

## Each one FAILED on `alpha-hand` first (`91bc5ca`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `Get "…/api/intent-analysis": EOF` — the endpoint existed: its handler panicked in a server built with a nil provider store when this machine's `intent-analysis.json` named a model (the derivation read the store's limits) | 1 |
| AC2 | the card, its wrappers (three functions, four types) and `tests/intent-analysis.spec.ts` referenced the endpoints | 1 |
| AC3 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 38a.3 the routes stay unmounted | a stub mounted at `/api/intent-analysis` | `GET /api/intent-analysis: 200, want 404 — the endpoint is retired` |

## Review round 1 (`zbot-reviewer`, read-only over 4276dce)

No P0; 1 P1, 4 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 `(*Wrapper).PacketEstimate` lost its only caller (the deleted derivation); the reviewer predicted the deadcode row would fail | re-verified by running the tool with the method present: 0 unreachable — the prediction did not hold; removed anyway as dead code, with its document line (every helper it used still serves `TestAnalysis` and the analyzer) | the deadcode row (0 before and after) |
| P2 design D1 justified 0.12.0 with a 0.x rule the `api-contract` spec did not state (it says a removal bumps the major) | a MODIFIED delta states the pre-1.0 convention (a removal bumps the minor until 1.0.0) and the contract's description says so | — |
| P2 AC2's grep excluded `client.ts` by accident (an unanchored `timeline`), listed files that never matched, and omitted five removed symbols and the tests directory | AC2 greps the retired surface over `src` and `tests` with no exclusions; the before row names the wrappers and the spec | AC2 |
| P2 the before row blamed the base's panic on a missing config dir | the cause as read: a nil provider store and this machine's settings file | — |
| P2 the product record's "Its" pointed at the research ward; two stale comments (`server.go`'s file list, the boot document's Settings-card sentence) | the sentence moved beside the analyst's; both comments updated | — |

## Review round 2 (`zbot-reviewer`, read-only over 1bf922a — closing)

No P0, no P1, 3 P2 (records) — fixed: the `api-contract` delta claimed a retirement at 0.6.0 → 0.10.0 that never happened (0.11.0 changed deletion semantics; the claim is gone) and mixed "major" with a full version string; the feature deck still advertised the card and its probe, and showed a sample call to an endpoint that does not exist (now the session state's `intent_analysis`); `tasks.md` named two deltas where there are three.
