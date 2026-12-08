# Acceptance — 19-einohand

Exactly five, each a command. Each FAILED on `main` before implementation
(recorded below); each must pass on the branch; the one-shot must print
`ALL ACS MET`. Unit and integration tests only — no daemon, no provider, no
network; a fake model and a fake bus.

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

- [ ] **AC1 — The seam and durable-first events.** The engine answers
  through `AgentEngine`, cancels idempotently, offers one definition, and
  persists before it publishes.

```bash
pass engines ./einohand TestEinohandEngineSeam TestEinohandDurableEvents && echo "AC1 MET"
```

- [ ] **AC2 — Mediation and policy parity.** The exact-token rule, refusals
  that never fall back, inner names on the seam.

```bash
pass engines ./einohand TestEinohandCommandRouting TestEinohandInnerPolicy && echo "AC2 MET"
```

- [ ] **AC3 — The engine-contract suite.** The same contract the first
  engine passes.

```bash
pass engines ./einohand TestEinohandContractSuite && echo "AC3 MET"
```

- [ ] **AC4 — An engine under `engines/`, measured like the first.** Its own
  module, in the workspace, in the gate's list, its closure clean.

```bash
test -f engines/einohand/go.mod && grep -q '^module zbot/engine/einohand' engines/einohand/go.mod && grep -q './engines/einohand' go.work && grep -q 'ENFORCED_ENGINES="eino einohand"\|ENFORCED_ENGINES:-eino einohand' scripts/gates.sh && pass engines ./einohand TestBoundary && echo "AC4 MET"
```

- [ ] **AC5 — The record and the boundary to the first engine.** The engine's
  document exists; it never imports the first engine; the map names it; the
  change validates.

```bash
test -f engines/einohand/AGENTS.md && ! grep -l '"zbot/engine/eino"' engines/einohand/*.go | grep -q . && grep -q 'engines/einohand' AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 19-einohand 2>&1 | grep -q 'is valid' ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

| AC | On `main` `3621f86` | Exit |
|---|---|---|
| AC1 | | |
| AC2 | | |
| AC3 | | |
| AC4 | | |
| AC5 | | |

(Filled with the exact output at implementation start, task 19.1.)

## Spike S1's numbers

Filled by task 19.7: K1 hits per case (must be 0); the schema count on
every root and child attempt, including fallback and nudge (K2).
