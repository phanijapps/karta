# 33 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the model decides

```bash
pass engines/einohand . TestTheModelDecidesToContinue TestAMalformedCheckpointFinishes TestAnOutOfRangeRequestFinishes && echo "AC1 MET"
```

## AC2 — the ceiling

```bash
pass engines/einohand . TestTheCeilingCapsTheGrant && echo "AC2 MET"
```

## AC3 — the person's grant, end to end through the wrapper

```bash
pass engines/einohand . TestThePersonsGrantIsConsumed && pass shards/engine ./intent TestWrapperForwardsGrants && echo "AC3 MET"
```

## AC4 — the bound never ends a run without words

```bash
pass engines/einohand . TestEinohandEngineSeam && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac33-verify.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`949ab34`)

| AC | Before | Exit |
|---|---|---|
| AC1 | the tests copied in: `undefined: budgetCeiling`, `checkpointInstruction` (the engine had no checkpoint) | 1 |
| AC2 | as AC1 | 1 |
| AC3 | `h.engine.ExtendSteps undefined`; `w.ExtendSteps undefined` | 1 |
| AC4 | `last event = "run completed"` was `"run stopped: step bound reached"`; the call count 3, not 5 | 1 |
| AC5 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 33.2 a continue decision continues | every reply read as not-continue | `the Timeline does not record the grant` |
| 33.2 the ceiling caps a grant | the grant unchecked | `granted 16 … (18 of 96)` where 2 was the ceiling's room |
| 33.2 the person's grant is consumed | the queue never drained | `the Timeline does not record the grant` |
| 33.2 the checkpoint is tool-free | the checkpoint on the bound model | `request 3 offered 1 tools` |
| 33.2 a checkpoint is not a budget step | `step--` removed | `the run did not end with the model's answer` |
| 33.2 a request out of range is finish | the range check disabled | `asked for 100 more steps: greedy — granted 95` |
| 33.3 the wrapper forwards grants | the type assertion disabled | `the "fake" engine does not take grants` |
| 33.2 a steer before the bound reaches the closing requests (round 1) | the steer drain moved back below the bound branch | `request 2 does not carry the steer queued before the bound` |
| 33.2 a cancel during the final answer is a cancel (round 1) | the `ctx.Err()` check after `finishNow` removed | `terminal = "run stopped: no answer at the step bound", want a cancellation` |
| 33.2 the checkpoint is accounted (round 1) | its usage not added | `the final request's meter does not count the checkpoint` |

Each restored byte-identical (`cmp`). The first "out of range" plant did not trip — `false && a || b` keeps `b` — the recorded one is `if false {`.

## Review round 1 (`zbot-reviewer`, read-only over ce2c041)

4 P1, 10 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 `granted` returned the bound; the contract says "iterations actually granted" | `ExtendSteps` returns the amount granted | `TestThePersonsGrantIsConsumed` (3) |
| P1 steers queued before the bound never reached the checkpoint or the final answer | the steer drain moved above the bound branch; the closing requests dispatch their outcomes | `TestASteerBeforeTheBoundReachesTheAnswer` |
| P1 a cancel/deadline during the closing requests read as a failure at the bound | `ctx.Err()` checked after each closing request → `deadlineOrCancel` | `TestACancelDuringTheFinalAnswerIsACancel` |
| P1 the checkpoint was an unaccounted model call | counted, its usage kept (the meter counts it), the input guard applied | `TestTheCheckpointIsAccounted` |
| P2 the person's grant was not cut to the ceiling; "as it will stand" wrong for a second grant | cut to the ceiling's room once queued grants are counted; the amount returned | `ExtendSteps`'s ceiling error |
| P2 a grant pushed after the last drain vanished | named on the Timeline at exit ("arrived after the run's last step — unused") | by reading |
| P2 `liveRun.bound` write-only; the checkpoint's meter "0 out"; its error swallowed; JSON fragile (`8.0`, `"8"`, `Continue`); no input guard on the closing requests | field deleted; totals passed; the error emitted; `iterationsOf` reads a number, a float or a quoted number, the decision case-insensitive; the guard on both closing requests | `TestTheCheckpointIsAccounted` |
| P2 records | the plant story told; tasks ticked | — |
| P2 (pre-existing, for the owner) the UI shows a Continue control only when `budgetRemaining` is known — the hand build reports none | recorded in `product-context.md` | — |
