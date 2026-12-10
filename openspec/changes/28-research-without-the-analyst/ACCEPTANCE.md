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
pass shards/engine ./intent TestAnalysisOffSkipsTheAnalyst TestBudgetInputNamesTheBudget TestResearchKindTellsTheBudget && echo "AC1 MET"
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
pass shards/engine ./config TestResearchKindSeedsTheHandProtocol TestResearchKindMigrates TestHandResearchSeedsOnAMarkedHome TestResearchKindMigratesWithoutOSLine && echo "AC3 MET"
```

- [ ] **AC4 — The template.** A fresh research ward is exactly the
  four-entry template and lints clean; an unmodified v1 template copy
  upgrades; an edited one and existing wards are untouched.

```bash
pass agent-jk ./wards TestResearchTemplateIsFourEntries TestResearchTemplateUpgrade TestMigrateV2LeavesResearchWardsFourThings TestLintMatchesDotEntries && pass agent-jk ./wardtools TestWardCreate TestWardCreateFromAnUncarriedTemplate && echo "AC4 MET"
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
| 28.5 the carry spares a template with an extra file (round 1) | the per-file comparison's fallback | `an untouched template's AGENTS.md was rewritten` (the walk compares every file to v1 or the new text) — the redundant length check was removed |
| 28.5 `.attachments` is a required node (round 1) | no plant run: the lint test was written with the code and fails without the node match (the pre-28 linter matched it already; the fix was the conf) | `TestLintMatchesDotEntries` |
| 28.5 an un-carried template is not seeded into (round 2) | the seeding walk's research skip removed | `TestWardCreateFromAnUncarriedTemplate: created ward does not lint clean: no layout rule matches "src"` (the failing test that found it) |
| 28.5 the carry spares an extra directory (round 2) | the directory judge removed | `TestResearchTemplateUpgrade/an_extra_empty_directory` |
| 28.5 the carry spares a symlink (round 2) | the regular-file check removed | `TestResearchTemplateUpgrade/a_symlinked_file` |
| 28.5 the carry keeps the file's mode (round 2) | `Chmod(0o644)` restored | `TestResearchTemplateUpgrade/mode_kept` |
| 28.5 a file where the directory belongs is not a panic (round 3) | — (the test was written first: `slice bounds out of range`) | `TestResearchTemplateUpgrade/a_file_where_the_directory_belongs` |
| 28.5 an empty directory is seeded (round 3) | — (written first: `the carried template lacks AGENTS.md`) | `TestResearchTemplateUpgrade/an_empty_directory_is_seeded` |
| 28.5 a carry that cannot write never fails boot (round 3) | the write error returned instead of noticed | `boot must live: open …/.carry-*.tmp: permission denied` |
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

## Review round 2 (`zbot-reviewer`, read-only over ac1f63c)

Every round-1 finding confirmed fixed. 1 new P1, 8 P2:

| Finding | Fix | Test |
|---|---|---|
| P1 the seeding walk added `src/` and `.attachments/` to a research template the carry refused; `karta ward create … research` then failed lint (`no layout rule matches "src"`) at every boot | `upgradeResearchTemplate` reports whether the tree is current (absent, carried or fresh); the walk adds nothing to an un-carried one | `TestWardCreateFromAnUncarriedTemplate` (failing first), `TestResearchTemplateUpgrade`'s untouched cases assert no `src`/`.attachments` |
| P2 the carry ignored directories, symlinks, a leftover `.carry-*.tmp`; forced 0644 | an extra directory or a symlink is "not ours"; our temp files are removed; the file's mode is kept | `TestResearchTemplateUpgrade/{an_extra_empty_directory,a_symlinked_file,after_an_interrupted_rewrite,mode_kept}` |
| P2 conformance never read the `analysis_bypassed` row | a fresh stream replays the session; the frame's `intent_analysis` must say `bypassed` with "the hand build" | `research.shell-by-default` |
| P2 the title fallback changed eino's behaviour, unrecorded | proposal + the wrapper comment say it (both builds) | — |
| P2 commands wrapped inside code spans | one line per command | — |
| P2 `migrateResearchKind` scope (below) | Stat failure skips, like `migrateWardStep`; the rest recorded as decisions | — |
| P2 the Settings card blamed config.yaml on the hand build | "off for this build or by config.yaml" (one sentence) | `task check:frontend` |
| P2 `MigrateV2` fails open to the generic layout on an unparsable conf | recorded in the ward-v2 delta (additive; harmless) | — |
| P2 records | proposal (contract note, eino note), design D5, tasks 28.2, ward-v2 wording, plants tagged, the AC pass lists carry the round-1 tests, package comments | — |

Decisions recorded for `migrateResearchKind`: comments are the owner's and
stay (a comment-only edit still carries the lines); a kind translated
from a non-default retired selection, or one whose os line names another
platform, is the owner's and is never rewritten; `hand-research.md`
seeds before the translated kinds are validated (a standalone file;
benign). Noted: the told budget is the step budget; a lower
`execution.max_model_calls` is not reflected in the sentence.

## Review round 3 (`zbot-reviewer`, read-only over 2fe227e)

No P0/P1; 9 P2 + 1 nit, all fixed or recorded:

| Finding | Fix | Test |
|---|---|---|
| P2-1 a file (or symlink) where `.templates/research` belongs panicked the walk | the root's type judged first: not ours, nothing seeded, boot lives | `TestResearchTemplateUpgrade/a_file_where_the_directory_belongs` (written first: the panic) |
| P2-2 an emptied directory was never seeded | no files of anyone's → seeded like an absent one | `TestResearchTemplateUpgrade/an_empty_directory_is_seeded` (written first) |
| P2-3 a carry write error failed boot where pre-28 boot lived | noticed, tree left v1, nothing seeded into it | `TestResearchTemplateUpgrade/a_read-only_directory_is_left_as_it_is` (plant tripped) |
| P2-4 tasks said "src optional" | every entry a required node | — |
| P2-5 design D5 duplicated a clause and lacked the walk's skip | rewritten | — |
| P2-6 a test comment did not start with the function's name | fixed | — |
| P2-7 the carry did no `ctx` check | `upgradeResearchTemplate(ctx, …)` checks between files | — |
| P2-8 the Settings card's "Saved —" sentence promised an analysis on the hand build | gated on `eff.enabled` | `pnpm check`, `tests/intent-analysis.spec.ts` |
| P2-9 `analysisBypassedRow` dropped the stream's error channel | `replayed` + the error surfaced | — |
| Nit `.carry-*.tmp` exempt tree-wide, cleaned root-only | noted (the carry only ever writes them at the root) | — |

## Review round 4 (`zbot-reviewer`, read-only over b61b94f → 5ed1673 as it moved)

Round 3 confirmed. 6 P2 + 2 nits, all fixed or recorded:

| Finding | Fix | Test |
|---|---|---|
| P2-1 a fully carried template was rewritten on every boot (mtime churn; the notice on a read-only mount) | the walk remembers files that already carry the new text; the loop skips them | `TestResearchTemplateUpgrade/carried_twice_writes_nothing` (written first) |
| P2-2 the emptied-directory seed left v1's empty `apps/` and `reports/` | removed before the seed | `an_empty_directory_is_seeded` (written first: `still has apps`) |
| P2-3 the card's "Saved" gate was pinned by no test | `analyzes with this model` asserted in the enabled test; a save with analysis off asserts "Analysis is off for this build" | `tests/intent-analysis.spec.ts` |
| P2-4 D5's closing sentence was the pre-round-2 rule | rewritten | — |
| P2-5 AGENTS.md promised a notice for every refusal | split: the root-type case is silent; the write failure notices | — |
| P2-6 the in-flight `removeCarryTemps` edit was untested and unrecorded | the emptied-directory test plants a `.carry-7.tmp` and asserts it gone; this row | `an_empty_directory_is_seeded` |
| Nit-1 the read-only case's "tree stays v1" is mostly true (map order may drop `apps/.gitkeep` first) | noted; the next writable boot finishes | — |
| Nit-2 (pre-existing) AGENTS.md said `Bootstrap(root)` and "stdlib only" | `Bootstrap(ctx, root)`; the import list corrected | — |

## Review round 5 (`zbot-reviewer`, read-only over 6c7b351 — closing)

Round 4 confirmed; no P0/P1. 4 P2, all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2-1 the package document's import line missed `gopkg.in/yaml.v3` | corrected | — |
| P2-2 the proposal's "Not in this change" listed "the UI" | "the UI beyond the Settings card's two sentences" | — |
| P2-3 `templates.go` comments said Bootstrap never rewrites | the carry named as the one exception | — |
| P2-4 a v1 template whose changed file the owner deleted was left missing (pre-28 re-seeded it) | a missing file is skipped; the seeding walk fills it back | `TestResearchTemplateUpgrade/a_deleted_changed_file_is_seeded` (written first: `still has canonical.md`) |
