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
pass shards/engine ./config TestAnalystAndSkillsKnobsAreRetired TestNoAnalystSeeds TestPromptKindsSeed TestContextBudgetKnobs TestEngineKeysAreRetired && pass daemon ./boot TestRetiredKeysNotice && echo "AC1 MET"
```

## AC2 — nothing unread remains

```bash
! grep -rn '\bTitle: *"\|\bPrompt: *"\|Descriptions:\|KindIntentAnalysis\|TaskAnalysis\|WardStep\|SkillsProgressive\|SkillsBodies\|upgradeToolsPrompt\|seedIntentAnalyst' --include=*.go zh shards daemon engines agent-jk | grep -v _test && test ! -e shards/engine/config/seedassets/prompts/tools.md && test ! -e shards/engine/config/seedassets/prompts/intent-analysis.md && test ! -e shards/engine/config/seedassets/prompts/research-protocol.md && test ! -e shards/engine/config/seedassets/system-agents && test ! -e shards/engine/config/seedassets/upgrades && echo "AC2 MET"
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

## Review round 1 (`zbot-reviewer`, read-only over 991cd7f)

No P0; 2 P1, 6 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 AC2's grep matched `desktop/main.go`'s window `Title` and a seams `SystemPrompt`, and its `ls` failed open | AC2 word-anchors the patterns over the five Go trees and `test ! -e` every deleted file and directory | AC2 |
| P1 `TestContextBudgetKnobs` lost its absent-defaults assertion (an ineffective assignment left behind) | the default assertion restored (`tool_result_cap`, `summarizer`, `semantic_model`); the comment says what is live | `TestContextBudgetKnobs` |
| P2 `shippedSelection` without `Tools`/`Custom` made every untouched pre-27 home hear the `system_prompt:` notice | the pre-27 shape kept (the seeding ignores those two fields; only `SystemPromptIsDefault` reads them) | `TestPromptKindsSeed` |
| P2 the retired-key test missed `enabled: true` (what pre-38d `Default()` wrote), `engine_loop`, and the default file's contents | all three asserted | `TestAnalystAndSkillsKnobsAreRetired` |
| P2 `migrateOneEngine` no longer visited an old home's `intent_analysis.yaml` (an engine-prefixed line would fail boot validation) | the file is visited again (a no-op when absent or clean) | by reading |
| P2 the analyst-file boot notice was inline, untested, and matched a directory | `retiredAnalystSeedNotice` (a file, not a directory) with its test | `TestRetiredKeysNotice` |
| P2 stale documents and comments in seven package documents and nine files; the gates allowlist named two deleted files | all updated | — |
| P2 the `config-plane` delta lost the honesty-contract sentence and carried a pre-relocation path | restored; the path is `skills/<name>/SKILL.md` | — |

## Review round 2 (`zbot-reviewer`, read-only over 3e46294 — closing)

No P0, no P1, 2 P2 (comments and documents) — fixed: ten comment and document lines round 1 had missed or left as broken sentences (the knobs test's doc comment, `boot.go`'s ward-capability comment, the memory and builtin `Capabilities` comments, the domain's capability line, `SkillsConfig`'s comment, the shard and memory documents, the kinds test's comment, the chat plane's comment); the two ACCEPTANCE rows are true as written.
