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
pass engines/einohand . TestEinohandEngineSeam TestEinohandDurableEvents && echo "AC1 MET"
```

- [ ] **AC2 — Mediation and policy parity.** The exact-token rule, refusals
  that never fall back, inner names on the seam.

```bash
pass engines/einohand . TestEinohandCommandRouting TestEinohandInnerPolicy && echo "AC2 MET"
```

- [ ] **AC3 — The engine-contract suite.** The same contract the first
  engine passes.

```bash
pass engines/einohand . TestEinohandContractSuite && echo "AC3 MET"
```

- [ ] **AC4 — An engine under `engines/`, measured like the first.** Its own
  module, in the workspace, in the gate's list, its closure clean.

```bash
test -f engines/einohand/go.mod && grep -q '^module zbot/engine/einohand' engines/einohand/go.mod && grep -q './engines/einohand' go.work && grep -q 'ENFORCED_ENGINES="eino einohand"\|ENFORCED_ENGINES:-eino einohand' scripts/gates.sh && pass engines/einohand . TestBoundary && echo "AC4 MET"
```

- [ ] **AC5 — The record and the boundary to the first engine.** The engine's
  document exists; it never imports the first engine; the map names it; the
  change validates.

```bash
test -f engines/einohand/AGENTS.md && ! grep -l '"zbot/engine/eino"' engines/einohand/*.go | grep -q . && grep -q 'engines/einohand' AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 19-einohand 2>&1 | grep -q 'is valid' ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

Run against `main` `3621f86` (the main checkout), each command exactly as
written (the `pass` directory is the module, `engines/einohand`, with `.`):

| AC | On `main` | Exit |
|---|---|---|
| AC1 | `cd: engines/einohand: No such file or directory` — no PASS line | 1 |
| AC2 | same | 1 |
| AC3 | same | 1 |
| AC4 | `test -f engines/einohand/go.mod` false; nothing printed | 1 |
| AC5 | `test -f engines/einohand/AGENTS.md` false; nothing printed | 1 |

Corrected during implementation: the ACs first named `engines` as the
`pass` directory, but `engines/` is not a module — `engines/einohand` is
(the 18 commands used the module directory); and AC5's map check needed the
map to say the path, which it now does.

## Spike S1's numbers (task 19.7)

The seam, without a provider — every name-keyed check that exists in
change 19, driven THROUGH the command, each also plant-falsified:

| Case | Result | Plant |
|---|---|---|
| A PreToolUse hook blocks under the inner name; the tool never runs | 0 wrong identities (`TestEinohandInnerPolicy`) | hooks under `bash` → fails; a denied approval run → fails |
| An allowlisted-out verb is refused; no hook sees a lacking capability | 0 | — |
| Local-only drops shared-memory writes before any hook | 0 | — |
| A hallucinated tool is refused by name and recorded under it | 0 | — |
| Durable-first: append → publish → stream, asserted at the publishing seam | 0 events published before append | publish before append → 2 events named |
| A failed durable write fails the run, the loss named | 1 test | — |
| Typed `Delegation` / `AfterApproval` results through the seam | **not exercised in 19** — they arrive with threads and feeds (22); the seam passes `domain.Result` through unchanged and has no string wrapper | — |
| **K2** — the schema count on every request (root; no child runs, no fallback and no nudge exist in 19) | exactly 1, every request (`TestEinohandEngineSeam`) | a second schema mounted → fails |

**K1: 0 hits. K2: 1 schema.** The engine-contract suite (`contracttest`)
passes whole: ten groups, including goroutine hygiene and concurrent runs.
