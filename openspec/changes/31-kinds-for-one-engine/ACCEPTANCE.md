# 31 — acceptance

`pass <module dir> <package> <tests…>` as in 30.

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the grammar has no engine prefix

```bash
pass shards/engine ./sysprompt TestKeyHasNoEnginePrefix TestWardStep && echo "AC1 MET"
```

## AC2 — the shipped kinds, whole

```bash
pass shards/engine ./config TestPromptKindsSeed && echo "AC2 MET"
```

## AC3 — the carry from the two-engine grammar

```bash
pass shards/engine ./config TestKindsMigrateToOneEngine TestHandResearchSeedsOnAMarkedHome && echo "AC3 MET"
```

## AC4 — the wrapper's inputs and the ward step

```bash
pass shards/engine ./intent TestWardStepInSection TestResearchKindTellsTheBudget && echo "AC4 MET"
```

## AC5 — no prefixed key, no roster machinery in the tree

```bash
[ "$(grep -rn 'ToolRosterMarker\|WithRoster\|RosterNames\|KartaWardStep\|karta_ward_step\|RenderRoster' --include='*.go' zh shards daemon agent-jk engines | grep -v '_test.go' | wc -l)" = 0 ] && echo "AC5 MET"
```

## AC6 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac31-verify.log && echo "AC6 MET"
```

## Each one FAILED on `alpha-hand` first (`c4be0ad`, clean detached worktree)

| AC | Before | Exit |
|---|---|---|
| AC1 | the new tests copied in: `cannot use snap (… registry.Snapshot) as string value in argument to k.Render` (the grammar still took an engine) | 1 |
| AC2 | `--- FAIL: TestPromptKindsSeed` (the seeded kind carried `eino.*`/`einohand.*` lines) | 1 |
| AC3 | `TestKindsMigrateToOneEngine`/`TestHandResearchSeedsOnAMarkedHome` did not exist (`undefined` — the config package's build under AC2's run) | 1 |
| AC4 | the intent package's build failed (`too many arguments in call to sysprompt.NewRenderer`; `KartaWardStep`) | 1 |
| AC5 | 22 references to the roster machinery, `karta_ward_step` and `RenderRoster` in non-test Go (the migration's test inputs carry the old grammar on purpose) | 1 |
| AC6 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 31.2 a prefixed key is refused | the engine prefix let back into the key grammar | `eino.tools: err = <nil>, want a KindError naming the key` |
| 31.2 the ward step names the engine verb | `WardStep` returns eino's `ward_use(...)` | `use_existing = "Ward step: call ward_use(name=\"stock-analysis\")"` |
| 31.3 the seed tells the budget | the `budget` line removed from the seed | `research.yaml = […]` without it |
| 31.3 a current kind is never rewritten | the carry reports a change for an untouched file | `a current kind was rewritten on the next boot` |
| 31.3 the carry keeps the file mode | the temp file chmod'ed to 0644 | `the carried kind lost its mode` |
| 31.3 the ward step line is carried | `einohand.ward_step` dropped instead of unprefixed | `research.yaml = […]` without `- ward_step` |
| 31.3 a key lands once (round 2) | the taken-key guard disabled | `…/eino's_protocol_beside_the_hand's` (a repeated `protocol`) |
| 31.3 the budget follows the protocol (round 2) | the budget placed at the static end | `…/a_kept_protocol_below_the_dynamic_line` |
| 31.3 the header rewrite only when it changed (round 2) | not falsifiable: detection and removal share the clause, so a header that matches always changes; the earlier form (two different matchers) was the bug | — |

Each restored byte-identical (`cmp`); the three packages green after.

## Review round 1 (`zbot-reviewer`, read-only over 49f2bee)

No P0; 1 P1, 8 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 the `system-prompt` delta left "Dynamic sections are appended per surface" (28's text: two engine-specific ward steps, the roster marker) and "The persona" (27's: the research protocol keeps its place) unmodified | both MODIFIED in the delta: one ward step carrying the engine's verb, no roster; the engine's protocol takes the research protocol's place | — |
| P2 D3's pass two: protocol/budget landed at the file's end without a method line, below a comment placed after the method; the shipped two-engine header survived the carry; a file whose only match was an unknown prefix was rewritten byte-identically | inserted after the last static section before the first dynamic one, comments kept above it; the header's engine clause dropped by content; `changed` only when a line moved | `TestKindsMigrateToOneEngine/{no_method_line,a_comment_after_the_method,the_two-engine_header}` |
| P2 `seededKinds`' comment described the retired order its code did not follow | the comment tells the code's order, and the fresh-vs-carried difference | — |
| P2 AC5's grep counted the migration's test inputs | non-test files only (`grep -v '_test.go'`); the before-count re-taken with the same scope: 22 | — |
| P2 records: unticked tasks, the `# Research` heading claimed (30 had already done it), the proposal's stale bullets | ticked / struck with reason / rewritten | — |
| P2 stale documents and comments naming the removed machinery (boot, kernel, sysprompt ×3, a test comment, chat ×2, the architecture doc) | one sweep | — |
| P2 dead plumbing: `chat.Service.caps`/`SetCapabilities` (write-only), `boot.engineName` (its own assertion), `RenderRoster` and friends (tests only) | deleted with their tests; `Capability`'s roster fields inventoried for 34/38 | the packages' suites |
| P2 the rewritten chat-plane test under-asserted its comment | the comment states the two facts it proves | — |
| P2 (pre-existing) `shell`'s no-ward error named `ward_use(name=...)`; the eino-era seeds contradict `hand-research.md` if re-listed | the string names `karta ward use NAME`; the seed retirement named in D4 (38) | — |

## Review round 2 (`zbot-reviewer`, read-only over e29a6c4)

No P0; 1 P1, 6 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 `Capability.Describes`/`Description` left dead by the roster deletion (the deadcode row's baseline is 0) | deleted; D4 names them | `task hygiene` |
| P2 the carry could leave `protocol` (or `ward_step`) twice — a kind that then fails at boot | a key lands once; the engine's own line wins, in place | `TestKindsMigrateToOneEngine/{eino's_protocol_beside_the_hand's,a_required_protocol,_twice}` |
| P2 a protocol kept below the first dynamic line put the budget above it | the budget goes after the protocol, wherever it sits | `…/a_kept_protocol_below_the_dynamic_line` |
| P2 the header clause: detection and removal disagreed (a rewrite on every boot); the test could not falsify the historical literal | one clause constant for both; `changed` only on an actual replacement; the 27–30 header pinned as a literal | `…/the_two-engine_header` |
| P2 a model-facing refusal still named `ward_use`; the ward provider's `Prompt` carried it | both name `karta ward use NAME` | `wardtools` green |
| P2 docs still naming the roster as current, or misattributing its removal | the shard, kernel, sysprompt and chat documents repaired; "31" where 31 did it | — |
| P2 records: AC5's two counts disagreed; D2 said `RenderRoster` stays; D3's placement stale; 31.4's list disagreed with itself | all corrected | — |
