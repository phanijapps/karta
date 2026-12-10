# 32 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the meter is told, request-only

```bash
pass engines/einohand . TestTheMeter && echo "AC1 MET"
```

## AC2 — on a steering line too, and once per request

```bash
pass engines/einohand . TestEinohandSteering TestTheMeter && echo "AC2 MET"
```

## AC3 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac32-verify.log && echo "AC3 MET"
```

## Each one FAILED on `alpha-hand` first (`2d1a2ed`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `request 2: the last message lacks the meter line` (the test, run before the code existed) | 1 |
| AC2 | `TestEinohandSteering` passed without the assertion (it had none); `TestTheMeter`'s single-line check did not exist | — |
| AC3 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 32.2 no meter on the first request | `step > 0` | `the first request carries a meter` |
| 32.2 the output so far is the completion tokens | `totals.prompt` | `… 10 out so far …, want step 1 and 5 out` |
| 32.2 the line is appended | the append removed | `the last message lacks the meter line` |

| 32.2 the meter rides on a steering line (round 1) | user-role last messages left alone | `the meter is not on the steering line when it is the last message` |

Each restored byte-identical (`cmp`). The copy is pinned: exactly one
line per request (an in-place append would leave the step-1 line inside
the first tool result at step 3).

## Review round 1 (`zbot-reviewer`, read-only over b78d86e)

No P0/P1; 5 P2, all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2 the test's elapsed regex rejected the format the code emits at ≥ 60 s (`1m2s`) | `(?:(?:[0-9.]+)(?:h|m|s))+` | `TestTheMeter` |
| P2 records said "the input guard's measure"; the code counted the messages only | the tool definition counted (as the guard does, without its headroom); the four statements corrected | — |
| P2 the checkpoint (33) was recorded as told; none exists | future tense in the proposal, the design and the package document | — |
| P2 the design's named cases were not pinned: steering-last; the copy; a discarded `Replay` error; two ACs where five is the convention | the steering test asserts the line on the steering message; `TestTheMeter` asserts exactly one line per request; the error checked; AC2 added | `TestEinohandSteering`, `TestTheMeter` (plant: user-role last messages left alone) |
| P2 Quick Chat's missing meter was stated only in the engine's document | one line in `daemon/chat/AGENTS.md` | — |

The first verify run died in `zh/compose` `TestFailureIsStickyAndLeavesNothing` — the known
load-ordering flake (0 failures in 20 reruns; `zh` unchanged from `alpha-hand`); rerun green.
