# 30 — acceptance

`pass <module dir> <package> <tests…>` runs `go test -race -count=1 -v` and
greps the `^--- PASS: <name> (` line of each named test; `measure` is a
shell fact checked on the branch and, for the same command, on a clean
detached `alpha-hand 556a6a3` before the change.

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
engine_closure() (
  cd daemon || exit 1
  GOWORK=off CGO_ENABLED=1 go list -deps ./... | grep -E '^zbot/engine/[a-z]+(/|$)' | sort -u
)
```

## AC1 — the config keys are retired

```bash
pass shards/engine ./config TestEngineKeysAreRetired && echo "AC1 MET"
```

## AC2 — the daemon's closure carries einohand and never eino

```bash
c=$(engine_closure) && printf '%s\n' "$c" | grep -qE '^zbot/engine/einohand(/|$)' && ! printf '%s\n' "$c" | grep -qE '^zbot/engine/eino(/|$)' && [ "$(ls -d engines/*/ | wc -l)" = 1 ] && echo "AC2 MET"
```

## AC3 — one wiring, untagged, mounting einohand

```bash
[ "$(grep -l '^//go:build einohand' daemon/boot/*.go 2>/dev/null | wc -l)" = 0 ] && pass daemon ./boot TestBootMountsEinohand && echo "AC3 MET"
```

## AC4 — one product target, no hand tasks

```bash
[ "$(grep -E 'Target\(\) [=!]= "product-hand"' daemon/apiconformance/*.go | wc -l)" = 0 ] && [ "$(task --list | grep -c -E '(^| )build:[a-z-]*-hand|check:daemon-hand|product-hand')" = 0 ] && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac30-verify.log && grep -q 'hygiene gates: OK' /tmp/ac30-hygiene.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`556a6a3`, clean detached worktree)

| AC | Before (`556a6a3`) | Exit |
|---|---|---|
| AC1 | the test written first, run on the unchanged config package: `no value of a retired key is validated: config: … engine_loop must be one of "adk", "legacy" (got "bogus")` | 1 |
| AC2 | closure = `zbot/engine/eino zbot/engine/eino/piece` (no einohand); `engines/` held two modules | 1 |
| AC3 | five `//go:build einohand` files under `daemon/boot`; no `TestBootMountsEinohand` | 1 |
| AC4 | eight `Target() == "product-hand"` branches in `daemon/apiconformance`; four tasks naming "hand" | 1 |
| AC5 | (the oracle — measured after) | — |

`TestTargetNames` was written after its code (the package's suite is opt-in; `TestMain` now runs the plain unit tests when it is not opted in) — recorded, not claimed as first.

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 30.4 a retired key is not validated | the `engine_loop` check restored | `TestEngineKeysAreRetired` FAIL |
| 30.2 the wiring is untagged | `//go:build einohand` put back on `engine_einohand.go` | `go build ./boot/`: `wardhosts.go:133:10: undefined: staticProvider` |
| 30.2 the analyst is off | `analystFor` returns on | `TestBootMountsEinohand` FAIL |
| 30.4 the old target name maps to the product | `Target()` returns the old name | `Target() with "product-hand" = "product-hand", want "product"` |
| 30.4 hygiene's positive control | the root pattern names a package that does not exist | `task hygiene` exit 1 |
| 30.4 the engine list is enforced | `ENFORCED_ENGINES` lists the deleted engine | `task gates` exit 1 |
| 30.4 gate 6.4's closure check | the check run on the old tree's closure (`eino` only) | both lines fail: `carries no einohand`, `reaches eino` |

Each restored byte-identical (`cmp`).

## Inventory left for later changes (measured, not enforced)

`deadcode` with production roots only (no `-test`) lists 330 names —
most of it ordinary unused API surface, among it what is alive
through tests alone — the eino-era machinery whose retirement needs a
contract change: the synthesis service and its routes, the wrapper's
analysis path, session state. 38 takes the analyst; the rest is its own
change when the owner wants it.
