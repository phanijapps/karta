# 35 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the search ranks by meaning

```bash
pass shards/engine ./registry TestSkillSearchRanking TestRowsTrim TestListRowsIsNeverCapped && pass agent-jk ./wardtools TestWardUsePacketIsNeverCapped && echo "AC1 MET"
```

## AC2 — the semantic fields survive a rescan

```bash
pass shards/engine ./registry TestCarrySemantic && pass daemon ./boot TestSkillIndexWrittenAtBoot TestSkillRowsFollowTheActiveWard && echo "AC2 MET"
```

## AC3 — the verb

```bash
pass engines/einohand . TestKartaSkillSearch && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac35-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`5c78a9f`)

| AC | Before | Exit |
|---|---|---|
| AC1 | the tests copied in: `undefined: Search`, `RowsMax` | 1 |
| AC2 | `undefined: CarrySemantic` | 1 |
| AC3 | `undefined: skillSearchTool` | 1 |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 35.2 the name weighs most | every field weight 1 | `a name match must outrank a description match and a repeated usecase: [y …]` |
| 35.2 a person-only skill never matches | the disabled check removed | `pdf = [pdf …, hidden …]` |
| 35.2 the prompt caps its rows | the cap disabled | `rows over the cap` |
| 35.4 an edited skill starts empty | the hash ignored in the carry | `an edited skill kept stale fields` (registry) / `an unchanged skill lost its semantic fields` (boot) |
| 35.4 the semantic fields survive a rescan (boot) | the previous index never read | `an unchanged skill lost its semantic fields` |
| 35.3 the search is in every run inventory | `skill_search` dropped from the inventory | `karta skill search = ""` |

Each restored byte-identical (`cmp`); the three packages green after.

## Review round 1 (`zbot-reviewer`, read-only over 06f259e)

No P0; 2 P1, 7 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1-1 the semantic lane had no run-time reader: a run's rows were a fresh scan, so search never saw the index's fields — today or after 35b | `skillRowsFor` overlays the index (`CarrySemantic` over the merged rows) | `TestSkillRowsFollowTheActiveWard` (the rows carry "what alpha is for") — plant: the overlay off → `a run's rows do not carry the index's semantic fields` |
| P1-2 the cap had leaked into `karta skill list` and the ward packet (the capped `Rows` edited in place, against D2) | `registry.ListRows` — the introduction + every offered row — serves both | `TestListRowsIsNeverCapped`; `TestWardUsePacketIsNeverCapped` (17 ward skills — plant: the capped `Rows` → `the ward packet was capped: 16 of 17 rows`) |
| P2-1 the tokenizer kept every non-ASCII rune (smart apostrophes, em dashes, CJK punctuation) | `unicode.IsLetter || unicode.IsDigit` | `TestSkillSearchRanking` (the terms case — plant: punctuation a word char → `terms = ["reader’s" "market—data" "—" "x"]`) |
| P2-2 "BM25" was unsaturated weighted TF (a use-case list repeating the word outranked a name match); `termFreq` redundant; df counted fields, not documents (a term in two fields of one of two documents made the IDF negative and the search empty) | presence per field, tokenized once; df per document; `termFreq` gone | `TestSkillSearchRanking` (name vs description vs repeated usecase; df — plant: df per field → `df must count documents, not fields: []`) |
| P2-3 a broken previous index was dropped silently | logged once | by reading |
| P2-4 shadowed entries never carried their semantic fields | carried too | by reading |
| P2-5 stale change numbers and comments (the writer is 35b's, not 35/36) | seven places | — |
| P2-6 records: the plant row's text; the top-8 cap and the miss's `karta skill list` untested | both asserted; the row corrected | `TestKartaSkillSearch` |

## Review round 2 (`zbot-reviewer`, read-only over c21c7e3)

No P0; 1 P1, 6 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1-1 the overlay was ward-only: both early returns (`return user`) skipped it, so every unhosted goal run's rows carried no semantic fields | one exit: `rows` built on either path, `return overlay(rows)` | `TestSkillRowsFollowTheActiveWard`: `rows("plain")` carries alpha's fields; an edited skill's start empty — plant: no overlay → `a run's rows do not carry the index's semantic fields` |
| P2-1 design D2 contradicted itself (`PlainRows` "the ward packet") | `PlainRows` is what `ListRows` builds on | — |
| P2-2 package documents: wardtools said `Rows` (capped); boot named one verb and no run-time reader; registry's `Rows` uncapped | all three | — |
| P2-3 "BM25" in the tool comment and a stale test header | presence per field × smoothed IDF, everywhere | — |
| P2-4 records: a plant row's text; no AC ran `TestWardUsePacketIsNeverCapped`; `tasks.md` trailing labels; test gaps — the shadowed carry, an engine hit reachable by the name alone | AC1 runs the wardtools test; the shadowed case in `TestSkillIndexWrittenAtBoot` (plant: the shadowed not carried → `a shadowed skill lost its semantic fields`); the engine's hit reachable only through the meaning (`yfinance-workflows`, "market data pulls") | by the two tests |
| P2-5 the delta pinned neither "a list is never capped" nor the run-time reader | the requirement gains both; scenario "A list is never capped"; "Found by meaning" in a session with no ward | — |
| P2-6 the top-eight truncation was silent; a sysprompt comment "the skills section lists them" | `… and N more matched: `karta skill list` lists them all.`; the comment names the search | `TestKartaSkillSearch` (eight rows — plant: uncapped → `the search lists at most eight`) |

## Review round 3 (`zbot-reviewer`, read-only over 63347a5 — closing)

No P0, no P1, 3 P2 (records only) — all fixed: `tasks.md`'s counts (twelve plants, three rounds); design D2 said `PlainRows` twice (merged); the engine's package document predates the search's footer (now says it).
