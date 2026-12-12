# 40a — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the record: a child is an execution of the parent's session

```bash
pass shards/engine ./store TestChildExecutionIsTiedToItsParent && echo "AC1 MET"
```

## AC2 — the verb: offered to a root under the cap, refused otherwise; the answer folds back

```bash
pass engines/einohand . TestDelegateRunFoldsTheChildsAnswerBack TestDelegateRefusalsAreTyped TestADepthCapOfZeroOffersNoDelegation TestDelegationPassesTheRootAgentAllowlist TestEachDelegateVerbHasItsHelp && pass shards/engine ./config TestDelegationMaxDepth && echo "AC2 MET"
```

## AC3 — isolation: the child sees its brief, the root sees the answer

```bash
pass engines/einohand . TestTheChildSeesOnlyItsBriefAndTheRootOnlyTheAnswer && echo "AC3 MET"
```

## AC4 — one lifetime: cancel joins the children; a timed-out wait leaves them be

```bash
pass engines/einohand . TestCancellingTheParentCancelsTheChild TestDelegateWaitTimesOutWithoutCancelling TestAStragglerChildDoesNotTakeTheParentDown TestTheChildrenCapHoldsUnderParallelLaunches TestAChildFiresNoSessionHookAndCancelWaitsItsTime TestForwardEndsWithItsContext && echo "AC4 MET"
```

## AC5 — the product and the stream

```bash
(cd daemon && CGO_ENABLED=1 GOWORK=off ZBOT_CONFORMANCE_TARGET=product ZBOT_CONFORMANCE=1 go test -count=1 ./apiconformance/ -run 'TestScenarios/research.delegated-review') && (cd agent-jk/ui && node --test tests/unit/delegation-steps.test.ts) && echo "AC5 MET"
```

## AC6 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac40a-verify.log && echo "AC6 MET"
```

## Each one FAILED on `alpha-hand` first (`6bc8763`, a clean detached worktree with the tests copied in)

| AC | Before | Exit |
|---|---|---|
| AC1 | `s.StartChildExecution undefined (type *Store has no field or method StartChildExecution)` | 1 |
| AC2 | `undefined: Delegation` (and on the base's behaviour: `karta delegate …` is refused "not available in this build") | 1 |
| AC3 | `undefined: Delegation` (and a run's history was the whole session's rows) | 1 |
| AC4 | `undefined: Delegation` | 1 |
| AC5 | the scenario does not exist; the base's `delegation.ts` names no verb — `node --test`: fail 1 | 1 |
| AC6 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 40a.2 a child is tied to the parent session | the insert's `AND session_id = ?` out | `another session's root started a child here: exec-child-reviewer-…` |
| 40a.3 an unknown agent is refused | an unknown name invented as a described target | `c1 = "started exec-child-nobody-… (nobody) — x…"` |
| 40a.3 a run without a delegator is offered nothing | the `rc.delegator == nil` refusal out | `help lists delegation under a zero cap, or the verb is not refused` |
| 40a.3 the root is told it may delegate | the note not appended | `no root request carried the delegation note` |
| 40a.3 child frames nest under the delegation | `parentEvent` not set | `child frame out of place: … ParentID: Agent:re…` |
| 40a.3 the answer folds back through wait | `wait` returns "done" | `wait = "done"; root answer = "root: done…"` |
| 40a.4 history is the run's own rows | the execution filter out | `child request 0 carries the root's words:` |
| 40a.4 the parent joins its children | the exit's `join` out | `the child's completion did not precede the root's terminal: []` |
| 40a.4 a timed-out wait leaves the child running | the timer's branch cancels | `wait = "… still running after 1s …"` then the status no longer says running |
| 40a.4 the children cap answers busy | the cap at 99 | `a second child over the cap: "started exec-child-reviewer-…-2 …"` |
| 40a.4 the verbs are scoped to the run's own children | `own()` answers any child | `a child that is not this run's: "exec-child-reviewer-… reviewer: running …"` |
| 40a.5 the config's hold reaches the engine (boot) | `DelegationConfig{}` handed over | `research.delegated-review: … no child id in the run's result` (the product scenario) |
| 40a.5 a karta delegate command is named by its verb (UI) | a bash call stays bash | `✖ a karta delegate command is named by its verb…`; `✖ the transcript reads a delegation…` |
| 40a.2 the parent must be running (round 1, P2-1) | `AND status = 'running'` out | `an ended parent started a child: exec-child-reviewer-…-3` |
| 40a.2 an explicit `max_depth: 0` stays 0 (round 1, P1-2) | the decoder's zero taken for an absent key (the code before the fix) | `an explicit max_depth: 0 must stay 0 — delegation off: 1 <nil>` |
| 40a.3 a child never closes or opens the session (round 1, P1-1) | the terminal `session` frame for a child too | `a child closed or opened the session mid-run: {… Kind:session …}` |
| 40a.4 a straggler child cannot take the parent down (round 1, P0-1) | the completion on the stream unguarded | `panic: send on closed channel` |
| 40a.4 the cap holds under parallel launches (round 1, P0-2) | launches in flight not counted | `children under a cap of one: [{… Task:second …}]` |
| 40a.4 the slot is held until the child is counted (round 2, P1-2) | a window between the count's release and the insert | `children under a cap of one: [{… Task:first Status:cancelled} …]` (two) |
| 40a.4 the exit's own budget starts after the join (round 2, P1-1) | the exit's context created before the join | `the session-end hook ran with an expired context: context deadline exceeded` |
| 40a.4 a forward ends with its context (round 2, P0-1) | `forward` without its context's end | `forward blocked past its context's end on a full stream` |
| 40a.3 a typed refusal keeps its code for a script (round 3, P2-2) | `execInner` without `typedRefusalCode` | `the capped launch's exit code for a script: "… last=1 …"` (the bridge answered 1, not 3) |
| 40a.3 a child fires no session hook, its whole exit long (round 3, P1-1) | `sessionEnd` unguarded | `session hooks: 1 starts, 2 ends — the child fired the session's` |

Round 3's ordering fix — `closeStream` right after the join, so the terminal frame is LAST even with a straggler — is pinned by the exit's order in `goal_driver.go`, not by a plant (the window between the terminal frame and the old place is not reproducible on demand).

Round 2's other findings are pinned by tests without plants: the root agent's allowlist (`TestDelegationPassesTheRootAgentAllowlist`), each verb's help (`TestEachDelegateVerbHasItsHelp`), no child session hook and the cancel timeout (`TestAChildFiresNoSessionHookAndCancelWaitsItsTime`), the slideout's refused launch and bridged wait (`delegation-steps.test.ts`).

Not tripping, recorded: *a child is never offered delegation* (`withoutDelegation` out of `startChild`) — the delegator gate refuses the verb to a child before its inventory matters, so the inventory filter is defence in depth, not the guard.

Each restored byte-identical; every package green after.
