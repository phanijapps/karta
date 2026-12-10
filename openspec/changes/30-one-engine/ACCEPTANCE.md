# 30 — acceptance

`pass <module dir> <package> <tests…>` runs `go test -race -count=1 -v` and
greps the `^--- PASS: <name> (` line of each named test; `measure` is a
shell fact checked on the branch and, for the same command, on a clean
detached `alpha-hand 556a6a3` before the change.

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
engine_closure() (
  cd daemon || exit 1
  GOWORK=off CGO_ENABLED=1 go list -deps ./... | grep -E '^zbot/engine/[a-z]+(/|$)' | sort -u
)
```

## AC1 — the config keys are retired

```bash
pass shards/engine ./config TestEngineKeysAreRetired && echo "AC1 MET"
```

## AC2 — the daemon's closure carries einohand and never eino

```bash
c=$(engine_closure) && printf '%s\n' "$c" | grep -qE '^zbot/engine/einohand(/|$)' && ! printf '%s\n' "$c" | grep -qE '^zbot/engine/eino(/|$)' && [ "$(ls -d engines/*/ | wc -l)" = 1 ] && echo "AC2 MET"
```

## AC3 — one wiring, untagged, mounting einohand

```bash
[ "$(grep -l '^//go:build einohand' daemon/boot/*.go 2>/dev/null | wc -l)" = 0 ] && pass daemon ./boot TestBootMountsEinohand && echo "AC3 MET"
```

## AC4 — one product target, no hand tasks

```bash
[ "$(grep -E 'Target\(\) [=!]= "product-hand"' daemon/apiconformance/*.go | wc -l)" = 0 ] && [ "$(task --list | grep -c -E '(^| )build:[a-z-]*-hand|check:daemon-hand|product-hand')" = 0 ] && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac30-verify.log && grep -q 'hygiene gates: OK' /tmp/ac30-hygiene.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`556a6a3`, clean detached worktree)

| AC | Before (`556a6a3`) | Exit |
|---|---|---|
| AC1 | the test written first, run on the unchanged config package: `no value of a retired key is validated: config: … engine_loop must be one of "adk", "legacy" (got "bogus")` | 1 |
| AC2 | closure = `zbot/engine/eino zbot/engine/eino/piece` (no einohand); `engines/` held two modules | 1 |
| AC3 | five `//go:build einohand` files under `daemon/boot`; no `TestBootMountsEinohand` | 1 |
| AC4 | eight `Target() == "product-hand"` branches in `daemon/apiconformance`; four tasks naming "hand" | 1 |
| AC5 | (the oracle — measured after) | — |

`TestTargetNames` was written after its code (the package's suite is opt-in; `TestMain` now runs the plain unit tests when it is not opted in) — recorded, not claimed as first.

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 30.4 a retired key is not validated | the `engine_loop` check restored | `TestEngineKeysAreRetired` FAIL |
| 30.2 the wiring is untagged | `//go:build einohand` put back on `engine_einohand.go` | `go build ./boot/`: `wardhosts.go:133:10: undefined: staticProvider` |
| 30.2 the analyst is off | `analystFor` returns on | `TestBootMountsEinohand` FAIL |
| 30.4 the old target name maps to the product | `Target()` returns the old name | `Target() with "product-hand" = "product-hand", want "product"` |
| 30.4 hygiene's positive control | the root pattern names a package that does not exist | `task hygiene` exit 1 |
| 30.4 the engine list is enforced | `ENFORCED_ENGINES` lists the deleted engine | `task gates` exit 1 |
| 30.4 gate 6.4's closure check | the check run on the old tree's closure (`eino` only) | both lines fail: `carries no einohand`, `reaches eino` |

Each restored byte-identical (`cmp`).

## Inventory left for later changes (measured, not enforced)

`deadcode` with production roots only (no `-test`) lists 330 names —
most of it ordinary unused API surface, among it what is alive
through tests alone — the eino-era machinery whose retirement needs a
contract change: the synthesis service and its routes, the wrapper's
analysis path, session state. 38 takes the analyst; the rest is its own
change when the owner wants it.

Config knobs the one engine still decodes strictly and no longer reads:
`skills.injection` (34), `delegation.max_depth` / `max_parallel_children`
(F7), `compaction.summarizer` / `tool_result_cap` (37), `intent_analysis.*`
(38), `execution.retrieval_timeout_ms` / `retrieval_attempts_per_host` /
`child_timeout_ms` (the retrieval budget's prompt paragraph went with
`karta_fetch_url`; the knobs stay decoded until a reader returns). The store's native-fetch provenance
still keys on the deleted tool's name (`karta_fetch_url`) in its SQL and
in the synthesis source guards — legitimate for persisted history; the
change that retires synthesis and session state takes it. A fresh config still seeds them (their defaults are the documented
file); no boot notice yet — 31/34/37/38 retire or read them.

## Contract change (declared: `CONTRACT_CHANGE=1`)

Description-only: `IntentAnalysisPayload`'s description now says "bypassed
(trivial goal, disabled, or no pre-run analyst — one engine, the model
picks its own ward, plan and tools)". `task codegen` regenerated the three
generated artifacts (`daemon/server/apigen/gen.go`, `daemon/apiclient/gen.go`,
`agent-jk/ui/src/shared/api/schema.d.ts`); no shape changed. Gates and
verify run with `CONTRACT_CHANGE=1`.

## Review round 1 (`zbot-reviewer`, read-only over 8fe2b60)

4 P1, 10 P2. Every P1 fixed failing-test-first or by restoring what was never eino's; re-verified by running.

| Finding | Fix | Test |
|---|---|---|
| P1 `task setup:alaya` broke: `shards/memory/tools` was the `lbug-setup` tooling, not eino's typed memory tools | restored from `556a6a3`; the proposal, tasks and the shard document corrected | `go vet ./tools/...` |
| P1 `POST …/leave-ward` answered 204 while the host kept the ward (the only dropper was eino's) | `wardHosts.drop` / `evict`; wired through the kit to `SetWardDropper` / `SetWardEvictor` | `TestWardHostsDropAndEvict` (written first: `hosts.drop undefined`), `TestBootMountsEinohand` (the kit carries both) |
| P1 `DELETE /api/wards/{name}` was 503 forever (no evictor) | the same wiring | as above |
| P1 `config-plane` still SHALLed a strict `engine_loop` and a selectable legacy loop | delta: ADDED "Retired engine keys are parsed and ignored" and "Context budget knobs", REMOVED "Engine run path and context budget knobs" | `TestEngineKeysAreRetired` |
| P2 `TestMain` overrode `-test.run`, so the suite's plain tests other than one never ran | no override; `TestFixture`/`TestScenarios` skip when not opted in | `go test ./apiconformance/` runs `TestManifestCoverage`, `TestTargetNames`, `TestFirstCredentialLikeLine` |
| P2 unread config knobs still decoded, defaulted and seeded | recorded as an inventory (above); the config document no longer claims a deleted setter | — |
| P2 dead residue in `daemon/boot` (`engineMountInputs.cfg`, the no-op `bindWards`, two unmount names, two-build comments, "hand" test names) | removed / renamed / reworded | `go vet`, `deadcode` 0 |
| P2 `task verify` ran `test:conformance:product` twice | one run | — |
| P2 hygiene's control was weaker than claimed; stale comments | a scratch module with one dead function must be reported in the grepped shape; comments fixed | plant: the pattern altered → `deadcode's output changed shape` |
| P2 `gates.sh` closure grep unguarded under `set -e` | `\|\| true` | — |
| P2 `go-rules.md` edit damage (5.6, 6.6, rule 7) | rewritten | — |
| P2 conformance leftovers: two-build comments; four one-engine scenarios asserting nothing on the daemon target; fixtures with `engine: eino` | `ProductOnly` skips them on the daemon target with a reason; the `Target()` branches removed; fixtures cleaned | `task test:conformance` / `:product` in verify |
| P2 stale text: the model-facing `shell` description ("On the eino build…"), the contract's bypass description (+ codegen), `zh/domain`'s comment, seven package documents, the feature deck | fixed | — |
| P2 `agent-engine` kept requirements still naming delegated children and the summarizer's preflight | REMOVED + ADDED without those scenarios; per-step usage MODIFIED | — |

Not fixed (recorded): the Settings card's sentence ("off for this build or by
config.yaml") — 38 removes the card; `intent-analysis`'s main spec still
SHALLs a pre-run analysis (38's delta).

## Review round 2 (`zbot-reviewer`, read-only over 1d052e2)

3 P1, 12 P2. Every P1 fixed; re-verified by running.

| Finding | Fix | Test / proof |
|---|---|---|
| P1 `go-rules.md` lost rules 5.7, 5.8, 6.3–6.5 in round 1's rewrite | restored from `alpha-hand` verbatim; re-edited: 3.1's task list (the two hand tasks are gone), 4.2's model seam, 5.1's admissibility, 5.6's first sentence, 6.6's engine list, rule 7's floor, the pinned-bug list without the eino engine's test | `grep` for 5.7/5.8/6.3–6.5 present; `git diff alpha-hand -- docs/development/go-rules.md` shows only those |
| P1 rule 6.1's zh closure row read an unbound variable and measured nothing (pre-existing, proven in this change's own oracle log) | `zh_out` assigned from `go list -deps -test`, an empty measurement fails | two plants: a bad pattern → `go list failed`; an unmatchable pattern → `the closure names no zh package` |
| P1 the records still listed `shards/memory/tools` as deleted | proposal, tasks corrected | — |
| P2 the model-facing prompt still said "prefer `karta_fetch_url`" (a deleted tool) | the paragraph removed; `execution.*` knobs inventoried | `shards/engine/intent` green |
| P2 the `shell` description kept a build qualifier, twice; a stale comment | fixed | — |
| P2 stale eino branches in the conformance fakes | a request without bash fails and is counted, asserted zero; strings say "the one engine" | `research.shell-by-default`, `chat.shell-by-default` |
| P2 `drop` created a host for a session that never had one; "hand" names | looked up under the lock, never created; the test asserts the map size; renamed | `TestWardHostsDropAndEvict` |
| P2 no route-level proof of LeaveWard / DeleteWard | `wards.leave-and-delete` (manifest + Go; ProductOnly): a scripted `karta ward use` binds the session, leave → 204 and the binding gone, a second plain command runs in the run directory, delete → 204 and the directory gone | the scenario; plant: the dropper unwired → the second send fails (502) |
| P2 `config-plane` scenario over-claimed the error text | `tool_result_cap: -1` → an error naming the key | `config_test.go`'s pinned case |
| P2 the over-budget delta kept an orphan summarizer SHALL; design D1/D6 stale | the sentence replaced; D1/D6 rewritten | — |
| P2 the source-index dropper was dead in the server | field, setter, three guards and the test's assertions removed | `daemon/server` green |
| P2 stale text adjacent to the change | `daemon/chat`, `daemon/boot`, `mount.go`, the feature deck (5 spots), `product-context`, the skill's broken description and retired step 3, `zbot-scout`, the RuntimeInfoCard's placeholder engine, the conformance document | — |
| P2 hygiene's scratch control: grep shape and message | `\.go:[0-9]+:[0-9]+: unreachable func: floor$`; "did not run, or its output changed shape" | the round-1 plant |

Not tested (recorded): the boot notice for retired config keys (a log line
in `Run`); the Settings card's sentence (38).

## Review round 3 (`zbot-reviewer`, read-only over 60bfdf2)

3 P1, 7 P2:

| Finding | Fix | Test / proof |
|---|---|---|
| P1 `wards.leave-and-delete` listed the web client without a Playwright tag (the web half of rule 5.6) | the two Playwright tests that drive leave-ward and delete-ward carry `@scenario:wards.leave-and-delete` | `tests/unit/conformance-coverage.test.ts`, `wards.spec.ts`, `sessions.spec.ts` |
| P1 rule 6.1's loop "narrowed" | by diff against `alpha-hand`, the loop's pipeline is unchanged — only the assignment and the empty-measurement check were added above it (`git diff alpha-hand -- scripts/gates.sh`); recorded, not changed | the two round-2 plants |
| P1 `tasks.md` recap still listed `shards/memory/tools` | corrected; the spec count corrected (16 REMOVED) | — |
| P2 the chat fake's zero-assertion was conditional | `noBash` checked before the row count | `chat.shell-by-default` |
| P2 two-build wording in comments and tests (22 spots across chat, conformance, seams, intent, compaction, sysprompt, config, the engine, the kernel) | one sweep: "the one engine" | every module's tests green |
| P2 the model-facing `hand-research.md` heading named a build | "Research" (homes already seeded keep their heading — 31's migration touches the kind, not the file) | — |
| P2 the Settings preview still offered an `Engine` field with the retired value | dropped from the preview fixture and the preview form (the RuntimeInfoCard shows the engine) | `pnpm check` |
| P2 `karta_fetch_url` residue: a dangling pointer comment; the store's native-fetch SQL keys on the tool's name | the comment repointed; the SQL inventoried | — |
| P2 records: the REMOVED count; go-rules' edit list | corrected above | — |

## Review round 4 (`zbot-reviewer`, read-only over 46a49d2 — closing)

Round 3 confirmed (the web half of the ward scenario, rule 6.1's loop unchanged by diff). No P0; 1 P1, 3 P2 — all records and comments:

| Finding | Fix |
|---|---|
| P1 `tasks.md`'s bold recap still listed `shards/memory/tools` (third recurrence) | removed from the recap; `shards/memory` dropped from the proposal's Impact |
| P2 `agent-jk/cmd/karta/AGENTS.md` named the deleted `-hand` task | `task build:agent-jk` |
| P2 two-build wording the sweep missed (line-wrapped comments, a `Fatalf`, four documents) and one meaning the sweep bent (`migrateWardStep`'s comment) | all reworded to the one engine; the bent comment restored to sense |
| P2 the proposal's Impact named `shards/memory` with no edit under it | dropped |
