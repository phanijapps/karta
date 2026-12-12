# 40c — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the stream carries the parent

```bash
pass daemon ./server TestSSEFramesCarryTheParent TestSSEFramesAttributed && echo "AC1 MET"
```

## AC2 — the shipped role speaks the one engine, and reaches an unedited home once

```bash
pass shards/engine ./config TestRoleSeedV3Upgrade TestPersonaV2UpgradeMarkedHome TestSeedExamplesNeverOverwrite && echo "AC2 MET"
```

## AC3 — the thread nests by id and names every verb

```bash
(cd agent-jk/ui && node --test tests/unit/delegation-steps.test.ts && pnpm exec playwright test tests/delegation-tools.spec.ts tests/context-meter.spec.ts tests/run-legibility.spec.ts) && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac40c-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`307b192`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `frame evt-child: parent_id = null, want "evt-start"` (the two tests copied into a clean detached worktree) | 1 |
| AC2 | `undefined: roleSeedV3Body` (the test copied in) — and on the base the shipped role names `delegate_to_agent` and `respond` | 1 |
| AC3 | the base's `delegation-steps.test.ts` has no read case and no two-launch case; the two added here fail there (`read.name` is `bash`; a root step after an open launch is swallowed, one launch instead of two) | 1 |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 40c.2 a nested frame carries its parent on the wire | `writeSSE` without `parent_id` | `frame evt-child: parent_id = null, want "evt-start"` |
| 40c.2 a replayed frame carries its parent | the replay mapper drops `ParentID` | `frame evt-child: parent_id = null, want "evt-start"` |
| 40c.4 the earlier seed upgrades to the new role | the comparison against the new body | `an unmodified earlier seed must become the new role: "# Role …"` |
| 40c.3 a read call is named by its verb | `DELEGATE_COMMAND` without `read` | `not ok 1 - tests/unit/delegation-steps.test.ts` (`# fail 1`) |
| 40c.3 a child binds to its launch by id | the id lookup out | `not ok 1 …` (`# fail 1`) |
| 40c.3 an attributed root step is never a child | the `!step.executionId` guard out | `not ok 1 …` (`# fail 1`) |

Round 1 (review) added five (the open-launch row below trips only once a child's rows precede the launch's result — the test places them so):

| Guard | Plant | What failed |
|---|---|---|
| 40c.3 a child matched by name never takes an id-owned launch | `launchByExec`'s launches left out of `claimed` | `not ok 1 …` (`# fail 1`) — both children under one launch |
| 40c.3 an id-owned open launch is not taken by name | the `!claimed.has(openDelegate)` check out | `not ok 1 …` (`# fail 1`) |
| 40c.3 the slideout matches a child by its execution first | the open launch to the same agent matched first | `not ok 1 …` (`# fail 1`) |
| 40c.4 an unmarked home with the v2 role upgrades too | the v3 pass left off the unmarked path | `an unmarked home's v2 role must upgrade: "# Role …"` |
| 40c.4 the marker stops a second pass | the marker check deleted | `with the marker present the earlier body was upgraded again: "# Role …"` |

(The SSE rows' failure text is verbatim: Go prints a nil `json.RawMessage` under `%s` as `null`.)

Not planted, recorded: *an unreadable `role.md` is neither touched nor marked* (the read error returns before the marker) — the harness would have to make a file unreadable to a test running as its owner.

Each restored byte-identical; every package green after.
