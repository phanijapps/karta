# Proposal

## Why

The CLI is the third client (`docs/architecture/architecture-brief.md`:
Bubbletea + Lipgloss + Cobra at `backend/cmd/zbot`, "connecting to `zbotd`
over the same local HTTP/SSE API"; `docs/product/product-context.md`:
"clients are web, desktop (Wails), and terminal"), and `cmd/zbot` does not
exist. `client-conformance` (archived 2026-11-28) made the foundation
mechanical — the generated Go client (`internal/apiclient`), rule 5.5b
(clients are contract-only), "the second-client test" — and named this
change's first task: **the client conformance suite**, because "same
behavior" across clients is a property of every adapter passing the same
scenarios through its own transport, not of them reading the same spec.
Today nothing runs a client against the contract except the Playwright
specs, and nothing proves a second client matches the first.

## What Changes

- **The client conformance suite** — `internal/apiconformance` (test
  infrastructure, the `internal/engine/contracttest` precedent): a
  throwaway **real** daemon (`cmd/zbotd` built fresh into a temp dir,
  `ZBOT_HOME` temp, a free loopback port, `wards.vault_root` temp — the
  vault's default lives in the operator's Documents, outside the home),
  a `Driver` (request + SSE stream), a `GoClientDriver` over
  `internal/apiclient` (+ a hand-written `text/event-stream` decoder,
  `internal/apiclient/sse`), and one Go test per scenario. Run only with
  `ZBOT_CONFORMANCE=1` (the LadybugDB suite's precedent; the budget gate
  stays untouched) as `task test:conformance`, wired into `task verify`.
- **The manifest** — `contracts/conformance-scenarios.yaml`: every
  cross-client behavior with an id and a description; **two-sided
  coverage** as tests: the Go suite fails on an id without a scenario, a
  frontend unit test fails on an id without a `@scenario:<id>` tag in a
  Playwright title (and on a tag naming no id). **Parity gaps** — what
  the web client derives today that a second client would have to copy —
  are listed under `gaps:` with the proposed contract fix (first inputs:
  `client.ts`'s `ModelsFailureReason`, `MutationFailure`; the absence of
  a daemon shutdown endpoint).
- **`cmd/zbot`** — Cobra root `zbot [--address URL] [--home DIR]`:
  `daemon start [--foreground]` / `daemon status` (lifecycle: exec the
  daemon binary, read none of its files), `health`, `sessions list`,
  `sessions show <id>`, `sessions watch <id>` (one line per streamed
  event, replay then live, until the stream ends or Ctrl-C), `wards
  list`, `prefs get`. Plain-text output; exit 0 / 1 (contract `Error`) /
  2 (usage). Formatting only — no derivation.
- **Rule 5.5b's allow-list becomes a tuple**: `internal/apiclient`
  subtree (any file — the client and its SSE decoder) and
  `internal/apiconformance` (`_test.go` only — the CLI's tests run the
  suite).
- **Out of scope** (their own slices): the Bubbletea TUI; `sessions
  send`; `prefs set`; `daemon stop` (no contract endpoint — a gap entry);
  the contract changes the gap list proposes.

## Capabilities

### New Capabilities

- `cli`: the terminal client — contract-only, the observe/lifecycle
  commands, and client conformance as a test (manifest, Go suite,
  two-sided coverage).

### Modified Capabilities

_None._

## Impact

Backend only: `internal/apiconformance`, `internal/apiclient/sse`,
`cmd/zbot` (+ `AGENTS.md`), `Taskfile.yml` (`test:conformance`),
`scripts/backend-gates.sh` (5.5b), `docs/development/go-rules.md` (5.5),
`backend/AGENTS.md`, `docs/development/cli.md` (operator),
`docs/product/product-context.md`; frontend: the coverage unit test and
`@scenario:` tags on existing Playwright titles. New dependency:
`github.com/spf13/cobra`. No `contracts/openapi.yaml` change (the gap
list proposes some — separate, contract-first). Final gate: zbot-reviewer
(terra), `task verify` (stack stopped; includes the conformance suite).
