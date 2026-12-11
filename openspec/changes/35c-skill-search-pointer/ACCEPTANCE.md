# 35c — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the prompt's rows name the search

```bash
pass shards/engine ./registry TestRowsNameTheSearch TestSkillRows TestRowsTrim TestListRowsIsNeverCapped && pass shards/engine ./intent TestWrapperSkillsAreRows && pass agent-jk ./wardtools TestWardUseListsTheWardSkills && pass engines/einohand . TestKartaSkillList && echo "AC1 MET"
```

## AC2 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac35c-verify.log && echo "AC2 MET"
```

## Each one FAILED on the base first (`factory/35b-skill-semantic-fields 165446f`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `the prompt's rows do not name the search` / `prompt missing "karta skill search \""` | 1 |
| AC2 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 35c.2 the prompt names the search | the clause removed | `the prompt's rows do not name the search` (registry); `prompt missing "karta skill search \""` (intent) |
| 35c.2 the search is for when no row matches | the clause rewritten "before every task, …" | `the prompt's rows do not name the search` (registry) |
| 35c.3 a list keeps the plain sentence | the clause copied into `ListRows` | `a list needs no pointer` (registry); `karta skill list = "…when no row does…"` (einohand); `the ward packet does not list the ward's skills` (wardtools) |

Restored byte-identical (`cmp`); every package green after. The before and plant lines are per package: AC1 chains four `pass` calls with `&&`, so run as one line it stops at the first failing package — the table's lines come from the guards run one package at a time.

## Review round 1 (`zbot-reviewer`, read-only over 91752c0)

No P0, no P1; 6 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2-1 design D1 stated that the tool definitions ride every request — false in the one engine (one tool definition per request: `bash`; a verb's description is in `karta help`) | D1 corrected: this line is the only standing mention | — |
| P2-2 34's `system-prompt` delta pins the section's sentence "and nothing else" | D4 records what supersedes it at archive (the main spec has no such requirement yet to MODIFY) | — |
| P2-3 the condition "when no row does" was not pinned | asserted | `TestRowsNameTheSearch` — plant: `the prompt's rows do not name the search` |
| P2-4 AC1 skipped the unchanged-surface guards; "a list is plain" had no plant; `TestKartaSkillList` would not notice a leak | AC1 runs the five guards; `TestKartaSkillList` asserts no pointer | plant: `a list needs no pointer` / `karta skill list = …` / `the ward packet does not list the ward's skills` |
| P2-5 stale comments: the search tool's, `Rows`' doc, the architecture record | three phrases | — |
| P2-6 an agent-named run with a narrowed `tools:` list is told a verb it cannot run | D2 accepts the edge (typed refusal; the rows stay readable) | — |

## Review round 2 (`zbot-reviewer`, read-only over 5bef5d7 — closing)

No P0, no P1, 2 P2 (records) — fixed: the plant table's closing line said "both packages" where the plants span four; it now says how the per-package lines were obtained. A garbled clause in D4 was rewritten.
