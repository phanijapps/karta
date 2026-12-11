# 39 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the policy

```bash
pass shards/engine ./compaction TestClearingPlan TestInputGuardIsCheckRequest TestPoliciesRouteAModel TestPoliciesFromConfig && echo "AC1 MET"
```

## AC2 — the engine

```bash
pass engines/einohand . TestJunkIsClearedBeforeTheBound TestContextPolicySeam TestContextPolicySeamCoversTheToolFreeRequests && echo "AC2 MET"
```

## AC3 — Quick Chat

```bash
pass daemon ./chat TestChatClearsOldToolResults && pass daemon ./boot TestChatContextPolicyIsWired && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac39-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`36d467c`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `undefined: Message` | 1 |
| AC2 | `undefined: clearedPrefix` — and on the base the run died on the guard: `model input budget exceeded for m: estimated 5121 tokens, limit 5000` (the first cut's limit; the final test's limit makes the base fail at the sixth request) | 1 |
| AC3 | `svc.SetContextPolicy undefined` | 1 |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 39.2 the policy clears | `clearable := 0` | `clear = [] (roles [system user assistant tool …])` |
| 39.2 the oldest clear first | the indexes reversed | `clear = [13 11 9 7] (roles […])` |
| 39.2 only tool results are junk | every message a candidate | `clear = [0 1 2 3 4 5 6 7] (roles [system user assistant …])` |
| 39.3 junk is cleared before the guard (the loop) | `clearContext` not called | `the last request: cleared=0 kept=6` (and the run died on the guard) |
| 39.3 the plan is applied to the request | the stub never written | `the last request: cleared=0 kept=6` |
| 39.4 the chat plane carries the policy | `SetContextPolicy` not wired | `the wired policy cleared nothing: 6 tool rows` |
| 39.4 the chat request is cleared | the stub never written | `the request: cleared=0 kept=6` |

Each restored byte-identical (`cmp`); every package green after.
