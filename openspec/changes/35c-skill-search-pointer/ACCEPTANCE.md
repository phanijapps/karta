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
pass shards/engine ./registry TestRowsNameTheSearch && pass shards/engine ./intent TestWrapperSkillsAreRows && echo "AC1 MET"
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

Restored byte-identical (`cmp`); both packages green after.
