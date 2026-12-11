# 35b — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the writer

```bash
pass shards/engine ./registry TestParseSemantic TestSemanticPromptTrimsTheBodyAtALine TestSemanticWriterFillsOnlyTheEmptyOnes TestSemanticWriterAsksOncePerSkillVersion TestSemanticWriterEnsureIsSingleFlight TestSemanticWriterMergesRowsSeenAfterBoot TestSemanticWriterWithoutAModel TestSemanticWriterStopsOnCancel && echo "AC1 MET"
```

## AC2 — the model

```bash
pass shards/engine ./modelrouting TestPickCheapest TestCatalogPrice TestCheapestConfiguredOverARealStore && echo "AC2 MET"
```

## AC3 — the key

```bash
pass shards/engine ./config TestSkillsSemanticModel && echo "AC3 MET"
```

## AC4 — the wiring

```bash
pass daemon ./boot TestSkillSemanticWriterAsksTheCheapestModel TestSkillSemanticWriterWithoutAModelAsksNothing && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac35b-verify.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`b7715c9`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `undefined: SemanticWriter` | 1 |
| AC2 | `undefined: pricedModel` | 1 |
| AC3 | `cfg.Skills.SemanticModel undefined` | 1 |
| AC4 | `undefined: newSemanticWriter` | 1 |
| AC5 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 35b.2 asked once per skill version | the claim always granted | `a failure is named once: {Runs:1 Filled:0 Failed:0 …}` |
| 35b.2 a person-only skill is never asked | the `Disabled` skip removed | `filled: [… beta … hidden…]` |
| 35b.2 a cancel is not a failure | the cancel check after the answer removed | `a cancel is not a failure: {Runs:1 Filled:1 …}` |
| 35b.2 concurrent runs coalesce | the single-flight guard removed | `three runs started 3 drains` |
| 35b.2 an unusable answer is never written | a failed parse returns the raw text | `an unusable answer is named: {… Filled:1 Failed:1 …}` |
| 35b.3 a local model is free | the local tier never preferred | `local: "b/y"` |
| 35b.3 the lowest published price | `>` for `<` | `cloud: "a/x"` |
| 35b.3 an embedding model never wins | the id filter never matches | `local: "ollama/embed"` |
| 35b.3 only the current configuration's models | the fingerprint check removed | `a stale entry: "p/old"` |
| 35b.4 the request names the model, not the pair | the qualified name sent as the id | `requests = ["p/m" "p/m"]` |
| 35b.4 a run's rows start the writer | `Ensure` not called | `0 of 2 requests` |
| 35b.3 a malformed semantic_model fails naming the key | the validation disabled | `"just-a-name" loaded: <nil>` |

Each restored byte-identical (`cmp`); every package green after.
