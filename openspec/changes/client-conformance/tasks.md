# Tasks

## 0. Decisions (operator) — D-C1…D-C6 in design.md

- [ ] 0.1 Decided (operator): D-C1…D-C6 as recommended, or amended here —
  the Go client as its own generated package `internal/apiclient`; the
  client rule for `cmd/*` (gated); the prefs boundary specified (api-contract
  "No agent surface") and gated (uiprefs a server-only leaf); the
  second-client rule in `backend/AGENTS.md`; rule 5.5 as two greps; the
  root constitution enumeration. Verify: the taken wording recorded here
  and in design.md ("Decisions — taken").

## 1. The generated Go client

- [ ] 1.1 `backend/internal/apiclient/oapi-codegen.yaml` (`package:
  apiclient`, `models: true`, `client: true`, output
  `internal/apiclient/gen.go`); a second `go tool oapi-codegen` step in
  `Taskfile.yml` `codegen` after the server generation; `gen_hash()` in
  `scripts/backend-gates.sh` lists `internal/apiclient/gen.go`. Verify:
  `task codegen` regenerates both files with zero diff on a second run;
  `go build ./...` and `go vet ./...` clean; the drift gate still passes
  (`PATH=$HOME/go/bin:$PATH task gates:backend`).
- [ ] 1.2 `backend/internal/apiclient/gen_test.go`: an `httptest` server
  serving the health response and one preferences GET/PUT pair; the
  generated `Client` is driven against it (typed params/body, decoded
  response, a 409 surfaced as the typed error). Proves the plumbing
  without importing `internal/server`, and satisfies rule 4.1's test
  floor. Verify: `go test ./internal/apiclient/` green under `-race`.
- [ ] 1.3 `backend/internal/apiclient/AGENTS.md` — the package's one
  hand-written file: generated from `contracts/openapi.yaml` by `task
  codegen`; never hand-edit `gen.go`; the client every `cmd/` but `zbotd`
  uses; SSE bodies are read by the caller. Verify: rule 5.2 gate OK; the
  reviewer's content check (responsibility / boundaries / entrypoints).

## 2. Specs placed where the behavior lives

- [ ] 2.1 `api-contract` ADDED "The daemon remembers the shell's
  preferences" with its seven scenarios (design.md D-C3; the delta as
  drafted in `specs/api-contract/spec.md`), each grounded in the shipped
  handler (`internal/server/ui_preferences_handlers.go`, `internal/uiprefs`)
  — any wording the handler does not match is corrected HERE, in the
  delta, before apply. Verify: `openspec validate client-conformance
  --strict`.
- [ ] 2.2 `desktop-shell` MODIFIED: same header; the shell's half only;
  three scenarios verbatim, "A broken file never blocks startup"
  re-worded to the shell's view; the pointer to `api-contract`. Verify:
  `openspec validate client-conformance --strict`.
- [ ] 2.3 The audit table for the archive (in findings.md): each of the
  four original `desktop-shell` scenarios → kept verbatim / re-worded;
  each daemon behavior (epoch reservation, never-write-on-read, 409,
  no clock, 400 naming the field, missing/unparseable file, malformed
  counter, no agent surface) → its `api-contract` scenario. Verify: the
  table has no "lost" row before `openspec archive`.

## 3. Gates and rules

- [ ] 3.1 `scripts/backend-gates.sh` rule 5.5a: `internal/uiprefs` is
  imported only under `internal/server/` (grep over `--include='*.go'`
  for `"zbot/backend/internal/uiprefs"`, excluding `internal/server/` and
  the package itself → `note`). Verify: the gate passes on the tree; the
  negative test — a temporary import from `internal/tools` fails with the
  note, reverted — recorded in findings.md.
- [ ] 3.2 Rule 5.5b: every `backend/cmd/<name>` other than `zbotd` imports
  `zbot/backend/internal/` only via `"zbot/backend/internal/apiclient"`
  (grep each cmd's `*.go` for `"zbot/backend/internal/` and filter).
  Verify: passes today (only `zbotd`); the negative test — a temporary
  `cmd/zz-probe/main.go` importing `internal/config` fails, reverted —
  recorded in findings.md.
- [ ] 3.3 `docs/development/go-rules.md`: 5.3 names the Go client
  ("apigen + apiclient + frontend client"); new 5.5 — "Edges are gated:
  prefs are a server-only leaf; clients are contract-only" with its
  *Why* and **[gate]** (the script lines). Verify: the rules doc reads
  rationale + enforcement for 5.3 and 5.5; `task gates:backend` OK.
- [ ] 3.4 `backend/AGENTS.md`: under the dependency graph, "uiprefs is a
  leaf imported only by `server` — gated (5.5a)"; a new "Clients are
  contract-only" section (the `cmd/` rule, SSE from the response body,
  lifecycle commands exec the daemon, never a file under `~/.zbot/`) and
  "The second-client test" (design.md D-C4 wording). Verify: the
  reviewer's content check; a CLI author can find both in `backend/AGENTS.md`.
- [ ] 3.5 Root `AGENTS.md` rule 1: the enumeration gains
  `~/.zbot/config/ui.yaml` and `config/ui.epoch` (the daemon-owned shell
  preferences behind `GET/PUT /api/ui/preferences`; no agent reads them).
  Verify: the constitution names every file the daemon writes under
  `config/`; `git diff` shows only that sentence.

## 4. Docs

- [ ] 4.1 `docs/development/ui-preferences.md`: a "Who reads the file"
  section — the daemon (the endpoint pair), every client through the
  contract (the CLI to come), never the agent (no tool; gated). Verify:
  it agrees with 3.4/3.5 and the `api-contract` requirement.

## 5. Final gate (integration only)

- [ ] 5.1 `task test:backend` (`-race`), `task lint:backend`,
  `task gates:backend` (PATH with `~/go/bin`), zbot-reviewer (terra)
  over the diff to `/tmp/*.diff` with command output supplied; every
  P0/P1 fixed, P2s dispositioned in findings.md. Verify: the gate rounds
  recorded in findings.md.
- [ ] 5.2 `task verify` with the dev stack stopped (restart after) and
  **no** `CONTRACT_CHANGE` (the contract file is untouched); the budget
  gate at its 32 s line. Verify: green, or the exception recorded in
  signoff.md.

## Workflow follow-up

- `openspec archive client-conformance -y`; audit BOTH synced specs'
  `### Requirement`/`#### Scenario` headers against the table in 2.3;
  `openspec validate --specs`.
- Then the CLI change: its FIRST task is the client conformance suite
  (every adapter passes the same scenarios through its own transport),
  built on `internal/apiclient` under rule 5.5b.
- Update `docs/SESSION-HANDOFF.md`. Stage explicitly; push only when the
  operator says.
