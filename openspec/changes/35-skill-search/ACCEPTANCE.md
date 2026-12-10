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
pass shards/engine ./registry TestSkillSearchRanking TestRowsTrim && echo "AC1 MET"
```

## AC2 — the semantic fields survive a rescan

```bash
pass shards/engine ./registry TestCarrySemantic && pass daemon ./boot TestSkillIndexWrittenAtBoot && echo "AC2 MET"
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
| 35.2 the name weighs most | every field weight 1 | `a name match must outrank a description match: [y …]` |
| 35.2 a person-only skill never matches | the disabled check removed | `pdf = [pdf …, hidden …]` |
| 35.2 the prompt caps its rows | the cap disabled | `rows over the cap` |
| 35.4 an edited skill starts empty | the hash ignored in the carry | `an unchanged skill lost its fields` (b, edited, kept "does b") |
| 35.4 the semantic fields survive a rescan (boot) | the previous index never read | `an unchanged skill lost its semantic fields` |
| 35.3 the search is in every run inventory | `skill_search` dropped from the inventory | `karta skill search = ""` |

Each restored byte-identical (`cmp`); the three packages green after.
