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
engine_closure() ( cd daemon && GOWORK=off CGO_ENABLED=1 go list -deps ./... | grep -E '^zbot/engine/[a-z]+(/|$)' | sort -u )
```

## AC1 — the config keys are retired

```bash
pass shards/engine . TestEngineKeysAreRetired && echo "AC1 MET"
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
[ "$(grep -c 'product-hand' daemon/apiconformance/*.go | awk -F: '{s+=$2} END {print s}')" = 1 ] && [ "$(task --list | grep -c -i hand)" = 0 ] && echo "AC4 MET"
```

## AC5 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac30-verify.log && grep -q 'hygiene gates: OK' /tmp/ac30-hygiene.log && echo "AC5 MET"
```

## Each one FAILED on `alpha-hand` first (`556a6a3`, clean detached worktree)

| AC | Before | Exit |
|---|---|---|
| AC1 | (the test written first; on the unchanged code) `engine_loop must be one of "adk", "legacy"` | 1 |
| AC2 | | |
| AC3 | | |
| AC4 | | |
| AC5 | | |

## Plants

| Guard | Plant | What failed |
|---|---|---|
