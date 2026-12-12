# 40b — acceptance

Backend only (the owner's call): no UI work, no UI tests.

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — read in pages

```bash
pass engines/einohand . TestDelegateReadPagesTheAnswer TestEachDelegateVerbHasItsHelp TestAPageNeverLoopsOnInvalidBytes TestAChildFiresNoSessionHookAndCancelWaitsItsTime && echo "AC1 MET"
```

## AC2 — the list of records to close

```bash
pass shards/engine ./store TestInterruptedDelegationsListTheOnesWithoutARecord && echo "AC2 MET"
```

## AC3 — the record closes at boot

```bash
pass daemon ./boot TestARestartClosesDelegationRecords && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac40b-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`d47337a`, a clean detached worktree with the tests copied in)

| AC | Before | Exit |
|---|---|---|
| AC1 | `wait = "… reviewer completed — its answer:\nxéééé…"` (the old truncation, no page, no pointer) | 1 |
| AC2 | `s.InterruptedDelegations undefined (type *Store has no field or method InterruptedDelegations)` | 1 |
| AC3 | `closeDelegationRecords` does not exist on the base (the detached worktree's daemon module could not resolve its `third_party` replacement, so the test was not run there) | — |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 40b.2 a page starts on a character | the offset not backed up to a rune start | `c4 = "[delegate read … bytes 4096–8191 of 18001] …\n\xa9ééé…"` (a page beginning mid-rune) |
| 40b.2 a page ends on a character | the end cut raw | `c3 = "[delegate read … bytes 0–4096 of 18001] …xééé…` (a page ending mid-rune) |
| 40b.2 wait says where to read on | the head cut with no pointer | `wait = "… its answer:\nxéééé…"` with no `the first N of M bytes` |
| 40b.3 a completion takes the child off the list | the `NOT EXISTS` made always true | `after the completion: [{… ChildID:exec-child-reviewer-…-1 …}]` |
| 40b.3 the completion nests under the start | `ParentID` empty | `parent "" execution "exec-root-s1"` |
| 40b.3 the completion is durable first | the append skipped | `completion frames: 0` |

Round 1 (review) added five:

| Guard | Plant | What failed |
|---|---|---|
| 40b.3 a frame names its child exactly | the payload matched by substring | `after the sibling's completion: []` (a task quoting the id closed the other child) |
| 40b.3 only a delegated child has a record to close | the role filter out | `interrupted delegations: [… the analyst's row …]` |
| 40b.2 a cancelled child reads as cancelled | the status check out | `a cancelled child read: "[delegate read … bytes 0–0 of 0] (the agent wrote no final answer)"` |
| 40b.2 a page never loops on itself | the guard out | `the page: "[delegate read … bytes 0–0 of 11] (next: … --offset 0)"` |
| 40b.2 a bare trailing `--` is refused | `Task` checked instead of `HasTask` | `c10 = "[invalid_input] no child \"exec-child-x\" in this session …"` |

Round 2 (review) added one:

| Guard | Plant | What failed |
|---|---|---|
| 40b.2 a later page never points back at itself | the offset backed up across any run of bytes | `the page at 8: "[delegate read … bytes 0–4 of 11] (next: … --offset 4)…"` |

The session scope of `read` (`store.ChildExecution`'s `session_id = ?`, and the root's and the analyst's rows excluded), a named root's agent on the record, and a payload that is not JSON are asserted in `TestInterruptedDelegationsListTheOnesWithoutARecord` — by a test, not a plant.

Round 3 (review) corrected that record: the guard IS load-bearing — the earlier plant had only removed it from the completion lookup, and no non-JSON completion row existed; with a legacy non-JSON row on each lookup:

| Guard | Plant | What failed |
|---|---|---|
| 40b.3 a payload that is not JSON breaks no lookup | `json_valid` out of the completion lookup | `interrupted delegations: [] store: interrupted delegations: SQL logic error: malformed JSON (1)` — which boot treats as fatal |
| 40b.3 a payload that is not JSON breaks no start lookup | `json_valid` out of the start lookup | `… SQL logic error: malformed JSON (1)` |

Each restored byte-identical; every package green after.
