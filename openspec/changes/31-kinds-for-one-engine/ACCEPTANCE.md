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
[ "$(grep -rn 'ToolRosterMarker\|WithRoster\|RosterNames\|KartaWardStep\|karta_ward_step' --include='*.go' zh shards daemon agent-jk engines | wc -l)" = 0 ] && echo "AC5 MET"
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
| AC5 | 35 references to the roster machinery and `karta_ward_step` in the tree | 1 |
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

Each restored byte-identical (`cmp`); the three packages green after.
