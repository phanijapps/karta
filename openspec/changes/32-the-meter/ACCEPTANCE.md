# 32 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the meter is told, request-only

```bash
pass engines/einohand . TestTheMeter && echo "AC1 MET"
```

## AC2 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac32-verify.log && echo "AC2 MET"
```

## Each one FAILED on `alpha-hand` first (`2d1a2ed`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `request 2: the last message lacks the meter line` (the test, run before the code existed) | 1 |
| AC2 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 32.2 no meter on the first request | `step > 0` | `the first request carries a meter` |
| 32.2 the output so far is the completion tokens | `totals.prompt` | `… 10 out so far …, want step 1 and 5 out` |
| 32.2 the line is appended | the append removed | `the last message lacks the meter line` |

Each restored byte-identical (`cmp`). Not falsifiable by this test: the copy (a mutated live message would leave the same stored rows) — kept by reading.
