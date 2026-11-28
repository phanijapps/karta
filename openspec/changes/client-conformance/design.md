# Design

> Planning artifact. Decisions D-C1–D-C6 are RECOMMENDED; the operator
> takes them before apply (the workspace-panels pattern), then they are
> recorded here as taken.

## Context (measured — file:line)

**Codegen today.** `backend/internal/server/apigen/oapi-codegen.yaml`:
`package: apigen`, `models: true`, `chi-server: true`, output
`internal/server/apigen/gen.go`. The TS side is `openapi-typescript` →
`frontend/src/shared/api/schema.d.ts` (+ the thin typed `client.ts`).
`Taskfile.yml` `codegen` runs redocly lint, the TS generation, the one Go
generation. The drift gate hashes three files — `gen_hash()` in
`scripts/backend-gates.sh:163` lists `apigen/gen.go`, `client.ts`,
`schema.d.ts` — and rule 5.3 (`go-rules.md`) names "apigen + frontend
client". **Nothing generates a Go client.** `backend/cmd/` holds
`zbotd` only; `cmd/zbot` does not exist yet.

**The dependency graph** (`backend/AGENTS.md` "Downward Dependency
Graph"): `domain → config, registry, eventbus, uiprefs (a leaf: stdlib +
yaml only) → compaction, hooks, tools, wards → server, channels`. The
gate enforces two edges of it (rule 5.1: eino isolation; `internal/`
never imports `cmd/`, `frontend/`, `desktop/` —
`backend-gates.sh:125–134`); the rest is the zbot-reviewer's checklist
item 3. `internal/uiprefs` is imported by `internal/server`
(`server.go`, `ui_preferences_handlers.go`) and nothing else — a fact.

**The specs.** The preferences endpoint pair's daemon behavior is
specified only in `openspec/specs/desktop-shell/spec.md` "The daemon
remembers the workspace layout and appearance" (four scenarios: Reload
restores the workspace; Offline keeps the defaults; A broken file never
blocks startup; An action that races the load is kept).
`openspec/specs/api-contract/spec.md` (26 requirements, endpoint-shaped
— "`GET /api/agents` SHALL …") says nothing about it. The root
`AGENTS.md` rule 1 enumerates `~/.zbot/config/{prompts,mcps,providers}`
and not `config/ui.yaml` / `config/ui.epoch` (`backend/AGENTS.md:94–99`
does). The contract's `servers:` is `http://127.0.0.1:8787`;
`bearerAuth` exists for the OpenAI-compatible endpoints.

## Goals / Non-Goals

**Goals:** one generated Go client from the one contract, drift-gated;
the daemon's prefs behavior specified where an API reader looks, with
the agent's exclusion stated; the two edges that answer real questions
gated, not remembered; the second-client rule written where a CLI author
will read it; the constitution enumeration closed. **Non-Goals:** the
client conformance suite (the CLI change's first task); unifying the two
generated Go packages; A2A/A2C adapters; mesh identity, addressing, or
transport security; any `contracts/openapi.yaml` change.

## Decisions — RECOMMENDED (operator to take)

- **D-C1 — the Go client is its own generated package, `internal/apiclient`**
  (`package apiclient`, `models: true, client: true`, output
  `internal/apiclient/gen.go`, config `internal/apiclient/oapi-codegen.yaml`,
  a second `go tool oapi-codegen` step in `task codegen`, its file added to
  `gen_hash`). Self-contained: the server tree is untouched. *Why not*
  `client: true` in `apigen`: the CLI would import `internal/server/apigen`
  — a client depending on the server's package, the wrong direction.
  *Why not* one shared generated package both import (`internal/contract`):
  the right end state, but a server-wide import rename is out of
  proportion now; the duplicate models are GENERATED from one source in
  one task and hashed by one gate — the cost is a second file, not a
  second truth. *Why not* a hand-written thin client: the constitution
  forbids hand-rolled bindings. Two consequences recorded: (a) SSE
  operations return the raw `*http.Response` from the generated client —
  the CLI reads `text/event-stream` with its own small decoder, as the
  frontend's `shared/sse/` does; "no hand-rolled bindings" governs
  request/response shapes, not stream parsing. (b) The base URL is
  config in the client (`--address` / env), never the contract's
  `servers:` entry — the same knob lets a client point at a peer zbot.
- **D-C2 — the client rule, gated (rule 5.5b):** every `cmd/<name>` other
  than `zbotd` imports `zbot/backend/internal/` only through
  `internal/apiclient`. This is "one process owns `~/.zbot/`" made
  mechanical: every package that opens a file under the home lives under
  `internal/`, so a client that cannot import them cannot bypass the
  daemon. Lifecycle commands (`zbot daemon start`) exec the daemon binary
  and read none of its files. Vacuous until `cmd/zbot` exists — written
  now so the CLI's first commit meets it.
- **D-C3 — the prefs boundary is specified AND gated.** `api-contract`
  gains the endpoint pair's behavior with a "No agent surface" scenario;
  rule 5.5a: `internal/uiprefs` is imported only by `internal/server`
  (its tests included). The agent's I/O boundary is its tool surface; a
  prefs tool would be a Timeline-visible action the shell must honor —
  the wrong direction. The shell interprets session events (auto-dock,
  auto-open); the agent never writes the layout.
- **D-C4 — the second-client test, as a rule in `backend/AGENTS.md`:**
  "anything a second client would have to re-derive from raw events to
  match the UI is a contract gap — fix the contract (`openspec` change to
  `contracts/openapi.yaml` or the state snapshot), never copy the
  derivation." A judgment, so it lives in AGENTS.md, not `go-rules.md`
  (a rule there needs a gate); its mechanical half is the conformance
  suite, owned by the CLI change.
- **D-C5 — rule 5.5's shape: two greps, not a tier table.** The script's
  idiom (`grep -rln … | grep -v …` → `note`). A full per-package tier
  map would rot; the general graph stays the reviewer's. Each check is
  proven once by a negative test recorded in findings.md (a stray import
  fails the gate; reverted).
- **D-C6 — the constitution enumeration closes:** root `AGENTS.md` rule 1
  names `~/.zbot/config/ui.yaml` and `config/ui.epoch` — "the daemon-owned
  shell preferences; no agent reads them" — the sync ui-preferences missed
  (DoD #1).

## Risks / Trade-offs

1. **[Generated-client quirks]** — `client: true` requires `models`; a
   26-requirement contract makes a large `gen.go`; SSE operations come
   back as raw responses. → `internal/apiclient/gen_test.go` drives
   `GET /api/health` through the generated `Client` against an
   `httptest` server (also satisfies rule 4.1's test floor for a
   generated package); the CLI's stream decoder is its own unit.
2. **[Two generated model sets]** → both from `contracts/openapi.yaml` in
   one `task codegen`, both in `gen_hash`; a contract edit regenerates
   both or fails the gate.
3. **[The `cmd/` rule is vacuous today]** → deliberate (D-C2); the
   negative test in findings.md proves it bites.
4. **[The spec move loses a scenario at archive]** → the audit table
   (tasks 2.3): the four original scenarios map to three verbatim + one
   re-worded in `desktop-shell`; the daemon half maps to seven new
   scenarios in `api-contract`.
5. **[Scope creep: the conformance suite]** → out. It needs a second
   client to run against; the CLI change starts with it.
6. **[`task verify` without `CONTRACT_CHANGE`]** → correct: the contract
   file is untouched; only generated output and specs change.

## Migration Plan

Additive. The new package is imported by nothing yet; the gates are two
greps; the specs move text between capabilities. Rollback = revert the
commit. The CLI change builds on D-C1/D-C2 unchanged.
