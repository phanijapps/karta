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

## AC2 — no reference survives in the UI

```bash
! grep -rn 'intent-analysis\|IntentAnalysisCard\|IntentAnalysisStatus\|IntentAnalysisTestResult' agent-jk/ui/src --include=*.svelte --include=*.ts | grep -v 'schema.d.ts' | grep -v 'timeline\|session.svelte.ts\|analysisText.ts\|Chat.svelte' && echo "AC2 MET"
```

## AC3 — the oracle (a contract change: `CONTRACT_CHANGE=1`)

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac38a-verify.log && echo "AC3 MET"
```

## Each one FAILED on `alpha-hand` first (`91bc5ca`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `Get "…/api/intent-analysis": EOF` — the handler panicked in a server without a config dir; the endpoints existed | 1 |
| AC2 | the card, its wrappers and the spec referenced the endpoints | 1 |
| AC3 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 38a.3 the routes stay unmounted | a stub mounted at `/api/intent-analysis` | `GET /api/intent-analysis: 200, want 404 — the endpoint is retired` |
