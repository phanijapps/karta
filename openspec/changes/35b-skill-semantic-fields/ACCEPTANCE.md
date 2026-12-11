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
pass shards/engine ./registry TestParseSemantic TestSemanticPromptTrimsTheBodyAtALine TestSemanticWriterFillsOnlyTheEmptyOnes TestSemanticWriterAsksOncePerSkillVersion TestSemanticWriterEnsureIsSingleFlight TestSemanticWriterMergesRowsSeenAfterBoot TestSemanticWriterWithoutAModel TestSemanticWriterStopsOnCancel TestSemanticWriterRequiresAContext TestSemanticWriterWriteFailureKeepsNoFields && echo "AC1 MET"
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

## Review round 1 (`zbot-reviewer`, read-only over 9d7fe76)

No P0; 2 P1, 8 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1-1 every non-Ollama provider was excluded, automatic and override: only an Ollama-stamped catalog entry qualified, so the owner's `zai`/`openrouter` could never write or be named | an unstamped entry (every non-Ollama listing) qualifies under its provider; a stamped one still must match | fixtures no longer stamp by hand; plant: `override: "" "no configured model qualifies…"` |
| P1-2 the boot drain raced `mountEngine` on `kit.catalog` (a data race; a no-op that spent the once-only line on a false reason) | the drain starts after the mount restored the catalog | by construction (no `boot.Run` test exists — recorded, not planted) |
| P2-1 lost wakeup between a drain's last empty check and its exit | the exit is one critical section with the queue check | by reading (a race, not planted) |
| P2-2 a nil `Ctx` panicked in a goroutine | a writer without a context is no writer (`Enabled` requires it; no `context.Background()` — rule 2.2's gate refused the first fix, a default context, by file and line) | `TestSemanticWriterRequiresAContext` — plant: the check removed → `a writer without a context claims to be enabled` |
| P2-3 `fill` described shadowed entries nothing offers | skipped while shadowed | `TestSemanticWriterFillsOnlyTheEmptyOnes` — plant: `… beta: cannot read …/ward-beta/SKILL.md` |
| P2-4 a failed index write kept the claim and left the fields in memory for a later write | the fields are cleared on a failed write | `TestSemanticWriterWriteFailureKeepsNoFields` — plant: `the file holds a field a failed write left` |
| P2-5 `skills.semantic_model` refused a routed id (`openrouter/openai/gpt-4o`) | a slash in the model id loads | `TestSkillsSemanticModel` — plant: `a routed id: "" … must be a qualified provider/model-id` |
| P2-6 the brace span was fragile (a thinking model's braces) | every balanced span, strings respected; of the objects with a meaning the last wins | `TestParseSemantic` — plants: `a brace in a string: "" … unexpected end of JSON input`; `two fences: "first"` |
| P2-7 `catalogPrice` read only the binding's first vendor | every vendor of the binding is asked | `TestCatalogPrice` — plant: `the sibling's price: 0 false` |
| P2-8 hygiene: the hint printed twice; an unused recorded field; three inaccurate comments | all four | — |

## Review round 2 (`zbot-reviewer`, read-only over 43e1fac — after the rule 2.2 fix)

No P0, no P1; 4 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2-1 `ParseSemantic` reused one answer struct across spans: a trailing object without a meaning still read the earlier one's meaning (Unmarshal keeps the fields a span lacks) | each span decoded into a fresh value | `TestParseSemantic` — plant: the shared value back → `a trailing object without a meaning: "M" ["x"] <nil>` |
| P2-2 in the steady no-model state every run's rows were queued and never drained | a no-model drain drops the queue (every run offers its rows again) | `TestSemanticWriterWithoutAModel` — plant: the queue kept → `3 row sets kept by no-model drains` |
| P2-3 a test comment said "nothing starts" where a drain starts and ends | reworded | — |
| P2-4 records: `tasks.md`'s test count; `registry/AGENTS.md` behind D6 and silent on the context; a "providers that are not Ollama" scenario; D5 on the override needing the listing | all four | — |

## Review round 3 (`zbot-reviewer`, read-only over 563d67c — closing)

No P0, no P1, 1 P2 — fixed: the new tail of `TestSemanticWriterWithoutAModel` synchronized on a 50 ms sleep (a false fail only, under a starved scheduler); it polls under the writer's lock to a 5 s bound now, with the same failure line. The registry's document says a no-model drain drops the queue.
