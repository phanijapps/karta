# 34 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the index

```bash
pass shards/engine ./registry TestScanSkillDir TestSkillRows TestSkillIndexPrecedence TestSkillIsPersonOnly && echo "AC1 MET"
```

## AC2 — rows, not bodies, in the prompt

```bash
pass shards/engine ./intent TestWrapperSkillsAreRows && echo "AC2 MET"
```

## AC3 — the composition root: the index at boot, rows per run

```bash
pass daemon ./boot TestSkillIndexWrittenAtBoot TestSkillRowsFollowTheActiveWard && echo "AC3 MET"
```

## AC4 — the ward packet and the verb

```bash
pass agent-jk ./wardtools TestWardUseListsTheWardSkills && pass engines/einohand . TestKartaSkillList && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac34-verify.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`764baa5`)

| AC | Before | Exit |
|---|---|---|
| AC1 | the tests copied in: `undefined: ScanSkillDir`, `SkillEntry`, `SkillIsPersonOnly` | 1 |
| AC2 | `w.SkillRows undefined` (the wrapper had `ProgressiveSkills`) | 1 |
| AC3 | `undefined: writeSkillIndex`, `skillRowsFor` | 1 |
| AC4 | `res.Output` lacks `## Ward skills` (the packet had no skills); `undefined: skillListTool`, `SkillListName` | 1 |
| AC5 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 34.2 a person-only skill is never offered | the `Disabled` check dropped from `Rows` | `rows = "Instructions the person keeps … - hidden: …"` |
| 34.2 the user skill shadows the ward one | the collision guard disabled | `merged = [… alpha/user …, alpha/ward:thesis …]` — both offered |
| 34.3 no rows, no section | the nil guard replaced by an invented row | `prompt missing "- clean-code: …"` (the invented row replaced the index's) |
| 34.4 a session in a ward gets the ward skills | the active ward's directory ignored | `ward session = [alpha]` — beta missing |
| 34.4 the index carries the shadowed entries | the shadowed left out of the file | `index = [… four, not five …]` |
| 34.4 the verb is in every run inventory | `withSkillList` inverted | `karta skill list = ""` |
| 34.5 entering a ward tells its skills | `wardSkills` dropped from the packet | `the ward packet does not list the ward's skills` |

Each restored byte-identical (`cmp`). Two first attempts at plants did not trip — `false || x` keeps `x`, and a guard whose body produced the same rows either way — the recorded ones change behaviour.
