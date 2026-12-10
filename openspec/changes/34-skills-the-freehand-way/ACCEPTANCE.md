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
pass shards/engine ./registry TestScanSkillDir TestSkillRows TestSkillIndexPrecedence TestSkillIsPersonOnly TestScanSkillDirEdges TestSkillFrontmatterSinks TestScanSkillDirWardSourceRefusesLinks TestLoaderFollowsASymlinkedSkillDir && echo "AC1 MET"
```

## AC2 — rows, not bodies, in the prompt

```bash
pass shards/engine ./intent TestWrapperSkillsAreRows && echo "AC2 MET"
```

## AC3 — the composition root: the index at boot, rows per run, the lookup under the lock

```bash
pass daemon ./boot TestSkillIndexWrittenAtBoot TestSkillRowsFollowTheActiveWard TestWardHostsViewUnderConcurrency && echo "AC3 MET"
```

## AC4 — the ward packet and the verb

```bash
pass agent-jk ./wardtools TestWardUseListsTheWardSkills && pass agent-jk ./wards TestVaultWardDir && pass engines/einohand . TestKartaSkillList && echo "AC4 MET"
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

| 34.2 a symlinked skill directory is a skill; a duplicate name is reported once per copy; a multi-line description is one row (round 1) | — (the tests written with the fixes; `TestScanSkillDirEdges`) | — |
| 34.4 the view lookup takes the lock (round 1, P0) | the lock removed | `DATA RACE` ×5 under `-race` (`TestWardHostsViewUnderConcurrency`) |
| 34.4 the boot index enters nothing (round 1) | a `Reenter` path restored | `the boot index entered N ward(s) — it must only locate them` |
| 34.4 a ward-vs-ward collision is never "shadowed by user" (round 1) | the per-ward merge against the accumulated set | `a ward-vs-ward collision must be listed twice, never shadowed` |
| 34.4 the kit's view is read per run (round 2, P0) | captured before the engine fills the kit | `ward session = [alpha]` — the ward's rows missing |
| 34.5 the packet drops the ones a user skill shadows (round 2) | the user's skills never read | `a shadowed ward skill was offered` |
| 34.2 a ward source refuses links (round 2) | the ward-source guard removed | `ward = [… werrs = [duplicate skill name…]]` |
| 34.4 a link is not a member (round 2) | `WardDir` through `os.Stat` | `"linked" named "…/linked"` |
| 34.2 the loader follows a linked skill directory (round 2) | the loader's link-following removed | `the second directory with one name must be reported: []` |

Each restored byte-identical (`cmp`). Two first attempts at plants did not trip — `false || x` keeps `x`, and a guard whose body produced the same rows either way — the recorded ones change behaviour.

## Review round 1 (`zbot-reviewer`, read-only over 4658938)

1 P0, 3 P1, 10 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P0 `wardHosts.dir` read the hosts map unlocked (a concurrent map read is fatal for the daemon) | the lookup under `w.mu`, as every other access | `TestWardHostsViewUnderConcurrency` (`-race`, the plant: `DATA RACE` ×5) |
| P1 the boot index merged each ward against the accumulated set — a ward-vs-ward collision read "shadowed by user" | each ward merges against the user's alone; two wards may keep one name | `TestSkillIndexWrittenAtBoot` (the twin case) |
| P1 the boot sweep entered every ward: `last_used` stamped, `.zbot/config.yaml` written into every ward, a second lint | a side-effect-free locator: `domain.WardLocator` / `wards.Vault.WardDir` (the vault builds the path); no host is entered | `entered != 0` fails the test |
| P1 `WardView` gained `Dir`; the constitution that said `{Name}` was not updated | the root, kernel and shard documents and both comments say `{Name, Dir}` — `Dir` for reading, never writing; rule 1 lists the skill index | — |
| P2 `TaskAnalysisProgressive` orphaned; "Skills provided in context" | removed; the text names the `<skills>` rows | `sysprompt` green |
| P2 `GoalRequest.Skills` a dead seam field | removed | — |
| P2 `karta skill` / `karta help skill` said "not available" | a family with real verbs lists them | `TestKartaSkillList` |
| P2 `ScanSkillDir` edges | symlinked directories followed, a duplicate name reported once per copy (the first kept), a description flattened to one row | `TestScanSkillDirEdges` |
| P2 `compatibility` still refused; per-run scan errors discarded | a sink key; the per-run errors logged | `TestSkillIsPersonOnly`'s decode path |
| P2 `skillRowsFor`: a double call, the ward's identity from a path | one call; the active ward's `WardView` (name and dir) | `TestSkillRowsFollowTheActiveWard` |
| P2 vault index failure silently omitted every ward skill | logged ("ward skills not indexed") | — |
| P2 `wardSkills` offered a shadowed ward skill; `ward_create` had none | the user's shadows removed; `ward_create` lists too | `TestWardUseListsTheWardSkills` |
| P2 stale docs (the sentence the spec removed) | the shard, kernel, sysprompt, intent documents, the architecture doc, the deck; the delta MODIFIES "Dynamic sections are appended per surface" (31's text with the skills clause) | — |

Recorded, not fixed: `skills.injection` (dead since 30) — 38 retires it with the rest.

## Review round 2 (`zbot-reviewer`, read-only over 132bd1e)

1 P0, 2 P1, 9 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P0 the ward's skills never reached a run: `kit.activeWardView` was copied into the rows closure before `mountEngine` assigned it | `skillRowsFor(home, kit)` reads the kit per run | `TestSkillRowsFollowTheActiveWard` (the user's rows before the engine fills the kit, the ward's after) |
| P1 `userSkillsDir()` was a second skills root, ignoring `--home` | the provider carries the home's skills root and gives it to every host (`SetUserSkillsDir`); the packet drops the ones a user skill shadows | `TestWardUseListsTheWardSkills` |
| P1 the record claimed a constitution edit (rule 1 listing the index) that was not in the tree | rule 1 names `data/indexes/skills.json` | — |
| P2 stale package doc / task wording (throwaway host, `activeWardDir`) | rewritten | — |
| P2 D3's "no lint" was inaccurate | D3 says one lint of every ward is added (the roster the index reads lints); ACCEPTANCE likewise | — |
| P2 the loader skipped a symlinked skill directory the index followed | the loader follows it too (one duplicate-name report) | `TestLoaderFollowsASymlinkedSkillDir` |
| P2 `compatibility` sink untested; `Vault.WardDir`'s rejects untested | both tested (mapping, scalar, sequence; link, file, dot, separators) | `TestSkillFrontmatterSinks`, `TestVaultWardDir` |
| P2 `Vault.WardDir` accepted a link (Detail refuses) | `Lstat`, dot names refused | `TestVaultWardDir` |
| P2 the reference provider lacked the seam | `wardtest.Provider.WardDir` mirrors the product's rule | by reading |
| P2 the ward packet's containment promise vs a link-following scan | a ward source never follows links | `TestScanSkillDirWardSourceRefusesLinks` |
| P2 sweep residue: the contract's "provisioned … ## Skills" description (+ generated copies), three comments/messages, the architecture doc's table row | all corrected; `task codegen` (description-only, `CONTRACT_CHANGE=1`) | — |
| P2 the proposal promised the bare cwd's `.agents/skills` | struck: a ward's only; the cwd's is a follow-up | — |

## Review round 3 (`zbot-reviewer`, read-only over 265f145 — closing)

No P0/P1; 9 P2 — fixed: a duplicate doc comment, the wrapper's comment residue, "one provisioned skill" in the shipped analyst prompts (the shipped text; homes that seeded the old wording keep it), AC1 names the round-1/2 registry tests, tasks' residue (`activeWardView`, sixteen plants), `wardSkills` logs its scans' errors, the wardtools and agent-jk documents. Recorded, not fixed: "links never followed" covers the skill-directory entry — a `.agents/skills` that is itself a link is read as the ward's own (a ward is user data; the rows name paths, the tools' containment promise is about the tools' reads); `ward_create`'s packet shares `(*Host).wardSkills` but a fresh ward keeps no skills, so no test exercises that call site.
