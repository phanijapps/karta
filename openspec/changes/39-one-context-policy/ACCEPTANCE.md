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
pass engines/einohand . TestJunkIsClearedBeforeTheBound TestJunkIsClearedAtTheCheckpoint TestContextPolicySeam TestContextPolicySeamCoversTheToolFreeRequests && echo "AC2 MET"
```

## AC3 — Quick Chat

```bash
pass daemon ./chat TestChatClearsOldToolResults TestChatClearsBetweenRounds && pass daemon ./boot TestChatContextPolicyIsWired && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac39-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`36d467c`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `undefined: Message` | 1 |
| AC2 | `undefined: clearedPrefix` — and with the clearing out of the loop the run dies on the guard (`terminal = "goal: do it"`, the limit 6000: the seventh request ≈ 7k tokens; the checkpoint test's limit 5500: the checkpoint ≈ 5.8k) — the base's own behaviour |makes the base fail at the sixth request) | 1 |
| AC3 | `svc.SetContextPolicy undefined` | 1 |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 39.2 the policy clears | `k >= keepFrom` → every row kept | `clear = [] (roles [system user assistant tool …])` |
| 39.2 the oldest clear first | the indexes walked newest first | `clear = [11 9 7] (roles […])` |
| 39.2 only tool results are junk | the model's words candidates too | `clear = [2 3 4 5 6 7 8 9 10 11] (roles [system user assistant tool assistant …])` |
| 39.2 unread results stay (review round 1, P1-5) | the unread-tail rule off | `unread results: {Clear:[1 2 4 5 6] …}` (index 4 is after the model's last message) |
| 39.2 a stub is never cleared again (P1-2) | the `Cleared` check off | `stubs and short rows: {Clear:[2 4 5] …}` (index 2 is a stub) |
| 39.2 the estimate never grows and never goes negative (P1-1) | `afterBytes = afterBytes - msgs[i].Bytes` (the stub not added back) | `after=4632 want=4838` |
| 39.3 junk is cleared before the guard (the loop) | `clearContext` not called | `the last request: cleared=0 kept=6` (and the run died on the guard) |
| 39.3 the plan is applied to the request | the stub never written | `the last request: cleared=0 kept=6` |
| 39.3 the checkpoint is cleared too (P1-6/P2-4) | the first tool-free site's `clearContext` out | `the run did not answer at the bound: {…Role:assistant …}` (the checkpoint died on the guard) |
| 39.4 the chat plane carries the policy | `SetContextPolicy` not wired | `the wired policy cleared nothing: 6 tool rows` |
| 39.4 the chat request is cleared | the stub never written | `the request: cleared=0 kept=6` |
| 39.4 every round asks the policy (P2-1) | only the first round | `round 1 cleared nothing: 6 tool rows` |

Twelve plants (review round 1 added five); each restored byte-identical (`cmp`); every package green after.
