# 37 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the seam

```bash
pass shards/engine ./compaction TestInputGuardIsCheckRequest TestPoliciesRouteAModel TestPoliciesFromConfig && echo "AC1 MET"
```

## AC2 — the key

```bash
pass shards/engine ./config TestCompactionFreehandModels && echo "AC2 MET"
```

## AC3 — the loop

```bash
pass engines/einohand . TestContextPolicySeam TestContextPolicySeamCoversTheToolFreeRequests && echo "AC3 MET"
```

## AC4 — the wiring

```bash
pass daemon ./boot TestContextPoliciesAtBoot && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac37-verify.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`9859664`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `undefined: Request` | 1 |
| AC2 | `cfg.Compaction.FreehandModels undefined` | 1 |
| AC3 | `undefined: compaction.Request` | 1 |
| AC4 | `undefined: compaction.Request` | 1 |
| AC5 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 37.2 the guard behind the seam still refuses | `InputGuard.Check` returns nil | `limit 1000 bytes 4000: guard <nil>, CheckRequest model input budget exceeded…` |
| 37.2 a mapped model gets its policy | the mapping ignored | `a mapped model did not get its policy` |
| 37.2 an unknown policy name is said once | the notice removed | `notes = []` |
| 37.3 the loop asks the mapped policy | the root mapping ignored | `last event = agent_step "engine: model input budget exceeded for m: estimated 493 tokens, limit 1"` |
| 37.3 an oversized request fails before the provider | `checkRequest` returns nil | `the model was asked 1 time(s) under a one-byte ceiling` |
| 37.4 a key is a qualified model | the key check disabled | `"…glm-5.3: loose\n" loaded: <nil>` |
| 37.4 the root maps the configured models | the config never mapped | `a configured model did not get its policy: compaction.InputGuard` |
| 37.2 a nil under a name is no policy | `ok` instead of `pol != nil` | `a nil policy: compaction.InputGuard notes = []` |
| 37.3 the checkpoint asks the policy | its `checkRequest` removed | `the policy was asked 2 time(s), want 3` |
| 37.3 the final answer asks the policy | its `checkRequest` removed | `the policy was asked 2 time(s), want 3` |
| 37.4 a policy name is one word, any whitespace | back to space and tab only | `"…zai/glm-5.3: \|\n            loose\n" loaded: <nil>` |

Each restored byte-identical (`cmp`); every package green after.

## Review round 1 (`zbot-reviewer`, read-only over d9b50a5)

No P0, no P1; 6 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2 `PoliciesFromConfig` swallowed a `nil` under a known name (mapped nothing, said nothing) and panicked on a nil `logf` | a nil policy is no policy (said); a nil `logf` is silence | `TestPoliciesFromConfig` — plant: `a nil policy: … notes = []` |
| P2 a policy name was checked for space and tab only (a YAML `\|` scalar's newline loaded, then matched nothing) | any Unicode whitespace refuses | `TestCompactionFreehandModels` — plant: `…loaded: <nil>` |
| P2 test gaps: the seam test ignored `(provider, modelID)`; the checkpoint and the final answer were never exercised against a mapped policy; the boot test dropped the notice's arguments | a real `Policies` routes `fake/m`; a one-step run asks the policy three times; the boot notice is read formatted | `TestContextPolicySeam`, `TestContextPolicySeamCoversTheToolFreeRequests` — plants: `the policy was asked 2 time(s), want 3` (each tool-free site); `TestContextPoliciesAtBoot` |
| P2 unused `err` fields in two test doubles | dropped | — |
| P2 stale comments and docs: the compaction document's "the seam is 37" and "imports domain only"; `InputBudget`'s "bytes; nil or 0 = no guard"; the checkpoint's "passes the input guard"; the budget-keys comment; the product record's clause order | all six | — |
| P2 records: `Policies.FromConfig` for `PoliciesFromConfig`; "eight plants" for seven; the commit message's broken identifier | fixed; ten plants now; the message amended | — |

## Review round 2 (`zbot-reviewer`, read-only over 69159e5 — closing)

No P0, no P1, 2 P2 — fixed: the plant count (eleven rows) in the records and the commit message; the tool-free test built a second scripted model where the harness's own would do (removed).
