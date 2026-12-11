# 38d — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the keys, the seeds, the notice

```bash
pass shards/engine ./config TestAnalystAndSkillsKnobsAreRetired TestNoAnalystSeeds TestPromptKindsSeed TestContextBudgetKnobs && pass daemon ./boot TestRetiredKeysNotice && echo "AC1 MET"
```

## AC2 — nothing unread remains

```bash
! grep -rn 'Title:\s*"\|Prompt:\s*"\|Descriptions:\|KindIntentAnalysis\|SkillsProgressive\|SkillsBodies\|upgradeToolsPrompt\|seedIntentAnalyst' --include=*.go zh shards daemon engines agent-jk desktop | grep -v _test && ! ls shards/engine/config/seedassets/prompts/tools.md shards/engine/config/seedassets/prompts/intent-analysis.md >/dev/null 2>&1 && echo "AC2 MET"
```

## AC3 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac38d-verify.log && echo "AC3 MET"
```

## Each one FAILED on the base first (`factory/38c 071ef28`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `cfg.RetiredConfigKeys undefined` (the package's tests could not compile past it); `skills.injection: inline` failed loading; a fresh home seeded all six files | 1 |
| AC2 | every field, writer, renderer and seed file present | 1 |
| AC3 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 38d.2 the retired keys are named | the analyst key never listed | `retired keys = ["skills.injection"]` |
| 38d.2 one key is "it", several "them" | always "them" | `one key: "config.yaml: skills.injection: retired — remove them"` |

Each restored byte-identical (`cmp`); the packages green after.
