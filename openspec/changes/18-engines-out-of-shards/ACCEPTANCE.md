# Acceptance — 18-engines-out-of-shards

Exactly five, each a command. Each FAILED on `main` before implementation
(recorded below); each must pass on the branch; the one-shot must print
`ALL ACS MET`.

`pass` runs the named top-level tests with `-race` and requires every
`--- PASS: <name> (` line, failing on any `--- FAIL:`, `panic:` or `FAIL`
(`go test`'s exit code is never trusted):

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

- [ ] **AC1 — The move is whole and green.** The engine is a module under
  `engines/`, gone from the shard, its whole suite passing with `-race`.

```bash
test ! -d shards/engine/eino && test -f engines/eino/go.mod && grep -q '^module zbot/engine/eino' engines/eino/go.mod && ( cd engines/eino && GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./... >/tmp/ac18s-1.log 2>&1 ); ! grep -qE '^(--- FAIL|FAIL|panic:)' /tmp/ac18s-1.log && grep -q '^ok' /tmp/ac18s-1.log && echo "AC1 MET"
```

- [ ] **AC2 — The boundary.** No file outside `engines/` imports Eino; no
  shard or kernel package imports an engine; the engine's own closure is
  clean, standalone.

```bash
! ( grep -rl 'cloudwego/eino' --include='*.go' shards zh daemon agent-jk desktop 2>/dev/null | grep -q . ) && ! ( grep -rlE '"zbot/engine/' --include='*.go' shards zh 2>/dev/null | grep -q . ) && pass engines/eino . TestBoundary && echo "AC2 MET"
```

- [ ] **AC3 — The seam is the slot's type.** The consumer pieces know
  `domain.AgentEngine`, not an engine; the engine's piece publishes the seam.

```bash
pass shards/engine ./intentpiece TestEngineSlotIsTheSeam && pass shards/engine ./recoverypiece TestEngineSlotIsTheSeam && pass engines/eino ./piece TestPiecePublishesTheSeam && echo "AC3 MET"
```

- [ ] **AC4 — The rules are gates; the workspace and tasks follow.** The
  gate script knows engines; the workspace lists the module; the Taskfile
  covers it; `task gates` is green.

```bash
( export PATH="$HOME/go/bin:$PATH"; task gates >/tmp/ac18s-4.log 2>&1 && grep -q 'gates: OK' /tmp/ac18s-4.log ) && grep -q './engines/eino' go.work && grep -q 'engines/\*/' Taskfile.yml && grep -q 'ENFORCED_ENGINES' scripts/gates.sh && echo "AC4 MET"
```

- [ ] **AC5 — The documents and the record.** The map, the layout record and
  the rules say `engines/`; the shard no longer claims the engine; the
  engine's document moved with it; the change validates.

```bash
grep -q 'engines/' AGENTS.md && grep -q 'engines/' docs/architecture/goal-repository-layout.md && grep -q 'engines/' docs/development/go-rules.md && test -f engines/eino/AGENTS.md && ! grep -q 'the ONLY code that imports eino' shards/engine/AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 18-engines-out-of-shards 2>&1 | grep -q 'is valid' ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

| AC | On `main` `8b413a5` |
|---|---|
| AC1 | |
| AC2 | |
| AC3 | |
| AC4 | |
| AC5 | |

(Filled with the exact output at implementation start, task 1.1.)

## The baseline

Filled by task 1.1: the engine suite on `main` the day of the move —
packages `ok`, `--- PASS:` count — and the same numbers on the branch.
