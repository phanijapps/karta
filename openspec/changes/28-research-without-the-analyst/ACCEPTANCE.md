# Acceptance — 28-research-without-the-analyst

Exactly five, each a command. Each FAILED on `main` before implementation
(recorded below); each must pass on the branch; the one-shot must print
`ALL ACS MET`.

`pass` runs the named top-level tests with `-race` and requires every
`--- PASS: <name> (` line (the module directory is the `pass` directory):

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

- [ ] **AC1 — No analyst on the hand build; the budget told.** The wrapper
  with analysis off never calls the analyst, emits the typed bypass, uses
  the default budget and supplies the budget text.

```bash
pass shards/engine ./intent TestAnalysisOffSkipsTheAnalyst TestBudgetInputNamesTheBudget && echo "AC1 MET"
```

- [ ] **AC2 — The script bound.** A 40 KiB plain command runs as one step;
  a 20 KiB mediated command is refused.

```bash
pass engines/einohand . TestScriptBound && echo "AC2 MET"
```

- [ ] **AC3 — The research kind and its guidance.** The seeded kind lists
  the hand build's protocol and budget; `hand-research.md` seeds; a
  pre-28 home's shipped lines migrate; an edited kind is untouched.

```bash
pass shards/engine ./config TestResearchKindSeedsTheHandProtocol TestResearchKindMigrates && echo "AC3 MET"
```

- [ ] **AC4 — The template.** A fresh research ward is exactly the
  four-entry template and lints clean; an unmodified v1 template copy
  upgrades; an edited one and existing wards are untouched.

```bash
pass agent-jk ./wards TestResearchTemplateIsFourEntries TestResearchTemplateUpgrade && pass agent-jk ./wardtools TestWardCreate && echo "AC4 MET"
```

- [ ] **AC5 — The real product, and the documents.** On the hand build a
  research run reaches its first shell step with an `analysis_bypassed`
  event and no analysis; the change validates; the documents name it.

```bash
( cd daemon && ZBOT_CONFORMANCE_TARGET=product-hand ZBOT_CONFORMANCE=1 go test -race -count=1 -v ./apiconformance/ > /tmp/ac28-5.log 2>&1 && grep -q -- '--- PASS: TestScenarios/research.shell-by-default' /tmp/ac28-5.log && grep -q 'analysis bypassed on the hand build' /tmp/ac28-5.log && ! grep -q -- '--- FAIL: TestScenarios/' /tmp/ac28-5.log ) && grep -q 'without the analyst' daemon/boot/AGENTS.md && grep -q 'hand-research' shards/engine/config/AGENTS.md && grep -q 'four entries\|four-entry' agent-jk/wards/AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 28-research-without-the-analyst ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

Run against a clean detached worktree of `main` `2d10597` with only the new
test files copied in; each command exactly as written:

| AC | On `main` | Exit |
|---|---|---|
| AC1 | `intent/budget_test.go:19:8: w.Cfg.BypassReason undefined` | 1 |
| AC2 | `--- FAIL: TestScriptBound` (the 40 KiB script refused) | 1 |
| AC3 | `config/promptkinds_test.go:40:155: undefined: HandResearchPromptName` | 1 |
| AC4 | `wards/wards_test.go:680:23: undefined: templateV1FS` | 1 |
| AC5 | no `analysis bypassed on the hand build` line in the hand build's log (the analysis call was made) | 1 |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 28.2 analysis off never calls the analyst | the `Enabled` branch disabled | `the analyst was called 3 time(s) with analysis off` |
| 28.2 the bypass names why | the reason always the config default | `bypass = … Reason:intent analysis disabled (config)` |
| 28.2 the budget is told | the `budget` input never set | `budget input without analysis = ""` |
| 28.3 the script bound | 16 KiB for everything | `the 40 KiB script did not run as one step` |
| 28.4 the seeded kind | the two hand lines removed from the seed | `research.yaml lacks "- einohand.protocol: hand-research.md"` |
| 28.4 the migration carries | the match inverted | `the pre-28 lines were not carried` |
| 28.4 the migration spares an owner's kind | every kind rewritten | `an owner's kind was rewritten` (the test's edited kind) |
| 28.5 the carry spares an edited template | `unmodified` ignored | `an edited template was rewritten` |
| 28.5 the carry spares a template with an extra file | the per-file comparison's fallback | `an untouched template's AGENTS.md was rewritten` (the walk compares every file to v1 or the new text) — the redundant length check was removed |
| 28.5 the carry spares an empty extra file (round 1) | an unknown file compared to nil (`bytes.Equal([]byte{}, nil)`) | `TestResearchTemplateUpgrade/an_empty_extra_file: an untouched template lost canonical.md` |
| 28.5 a research ward gets wiki only (round 1) | `MigrateV2`'s research exemption disabled | `a research ward gained reports` |
| 28.4 a marked home seeds the hand protocol (round 1) | a home marked by 27 skips the seeding | `a marked home did not seed the hand protocol (0 bytes)` |
| 28.2 a session without an analysis is titled (round 1) | the goal's-first-line fallback removed | `titled = ""` |

Each restored byte-identical (`cmp`); the touched packages green after.

## Review round 1 (`zbot-reviewer`, read-only over c7fb0a7)

1 P1, 12 P2. Every fix failing-test-first; re-verified by running.

| Finding | Fix | Test |
|---|---|---|
| P1-1 `hand-research.md` never seeds into a home the 27 build marked (the migration names a file that does not exist) | seeds under its own marker `.hand-research-seeded` before the kinds marker's return | `TestHandResearchSeedsOnAMarkedHome` |
| P2-1 `budget` supplied only when > 0 | always supplied; empty skips the section | `TestResearchKindTellsTheBudget` (eino case) |
| P2-2 no rendered-prompt test | a kind-level render: `<budget>` told, the hand protocol from the file, no `<task_analysis>`; conformance asserts the same on the real prompt | `TestResearchKindTellsTheBudget`, `research.shell-by-default` |
| P2-3 no wiring test per build | `analystFor(cfg, engine, defaultSteps)` — the switch is one pure function | `TestHandBuildMountsEinohand`, the eino mount test |
| P2-4 `MigrateV2` added `reports/`/`apps/` to a research ward at boot | a research ward gets `wiki/` only; the ward-v2 delta amended | `TestMigrateV2LeavesResearchWardsFourThings` |
| P2-5 "the linter skips dot-entries" was false | `.attachments` is a required node; the three comments corrected | `TestLintMatchesDotEntries` |
| P2-6 (a) an empty extra file passed the comparison (b) the carry was not resumable (c) a read error failed boot | known-file check; every file compared to v1 or the new text; an unreadable entry is "not ours to judge" | `TestResearchTemplateUpgrade/{an_empty_extra_file,resumed}` |
| P2-7 the upgrade test's cases ran on an already carried template | rebuilt from the v1 tree, one vault per case | `TestResearchTemplateUpgrade` |
| P2-8 os `auto` only; mode forced; a blank line without comments; a boot notice claimed | both os shapes, mode kept, no blank line; the notice removed from the design | `TestResearchKindMigratesWithoutOSLine`, the marked-home test |
| P2-9 conformance proved the absence only | the fake's system message must carry the budget, the hand protocol, `karta ward create`; no `<task_analysis>` | `research.shell-by-default` |
| P2-10 no auto-title on the hand build | titled from the goal's first line | `TestAnalysisOffSkipsTheAnalyst` |
| P2-11 the Settings card reported the analyst on, and its probe called it | `SetIntentEnabled` off and no tester on the hand build (503 "not wired") | by reading + the eino mount test |
| P2-12 nits | the proposal quotes the prompt as written; the bypass reason no longer doubles ("analysis bypassed — the hand build: …"); `lint_test` and `shell_test` comments; the contract description names the hand build (description-only, `task codegen`) | — |

Not taken: pinning `templates_v1` to `main`'s bytes by test (the reviewer verified all ten files' text by reading; a test cannot see another tree).
