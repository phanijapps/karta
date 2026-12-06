# Karta — Repository Constitution

This file is the root constitution for every coding agent working in this
repository. Scoped constitutions (`backend/AGENTS.md`, `frontend/AGENTS.md`)
add rules for their subtrees. Product truth lives in
[`docs/product/product-context.md`](docs/product/product-context.md); the
founding record in [`docs/architecture/architecture-brief.md`](docs/architecture/architecture-brief.md). The ratified repository
layout — `zh/` (harness), `shards/` (capabilities), `agent-jk/` (product,
UI embedded), no `backend/` or `internal/` — and the hygiene ratchet that
guards it live in
[`docs/architecture/goal-repository-layout.md`](docs/architecture/goal-repository-layout.md);
[`docs/development/go-rules.md`](docs/development/go-rules.md) rules 6–7
are their mechanical enforcement.

## Product Identity

The app and product are named **Karta**. Use Karta in user-facing UI and current
documentation. Existing `zbot` code identifiers, daemon/CLI names,
`zbot-reviewer`, and `~/.zbot/` storage paths remain unchanged for compatibility;
the rebrand does not authorize an API or data migration.

## Global Rules

1. **Local-first storage.** All persistent state lives under `~/.zbot/`: the
   SQLite database at `~/.zbot/data/zbot.db` (sessions, Timeline Tree,
   compactions — conversations only) and the alaya database at
   `~/.zbot/data/alaya/` (ONE LadybugDB holding both alaya domains:
   memory records and the knowledge graph, with their cross-domain
   links), plus the configuration tree `~/.zbot/{agents,skills,hooks}/**`
   (skills and hooks are TOP-LEVEL user content, relocated from
   config/ — migrateLegacySkillsHooks moves classic installs once),
   `~/.zbot/config/{prompts,mcps,providers,schedules}/**`, and the
   daemon-owned shell preferences `~/.zbot/config/ui.yaml` + `ui.epoch`
   (behind `GET/PUT /api/ui/preferences`; written only by the daemon, read
   by every client through the contract, never by the agent — go-rules
   5.5a). Two scoped
   exceptions: (a) provider credential VALUES for daemon-managed providers
   live in the platform keyring (Linux Secret Service, macOS Keychain,
   Windows Credential Manager), namespaced per home root — never under
   `~/.zbot/`, never in files, responses, or logs, and never a plaintext
   fallback; (b) the **ward vault** — user-chosen local data — lives
   OUTSIDE `~/.zbot` (default OS-aware `~/Documents/wards`, overridable
   via `wards.vault_root` in config.yaml; absolute paths only, and the
   resolver REJECTS roots inside `~/.zbot` — wards are documented
   knowledge the user owns, not daemon state). The daemon only reads
   and lints the vault, except for explicit user-confirmed ward deletion
   through the daemon API (which removes that ward and its sessions);
   bootstrap creates it and seeds the archetype
   templates plus a `.gitignore` starter write-once, never overwriting
   user files. No cloud storage, no remote state, no other data leaving
   the device.
2. **Contract-first API.** `contracts/openapi.yaml` is the single source of
   truth for the daemon HTTP/SSE API. Endpoint changes update the contract
   first, then regenerate clients (`task codegen`), then implement handlers.
   No handler-first changes, no hand-rolled client bindings.
3. **Channel-agnostic core.** No package under `backend/internal/` may import
   UI, CLI, Wails, or messaging-plugin code. Clients (`frontend/`,
   `desktop/`, `cmd/zbot`) consume the daemon over the contract; core packages
   never know them.
4. **Eventbus emission.** Every agent step, delegation, tool call, hook
   decision, and compaction event emits to `internal/eventbus` so it persists
   to the Timeline Tree and streams to all clients via SSE. Silent work is a
   bug.

## Repository Map

The tree is being rebuilt unit by unit into the shape below
(`docs/architecture/goal-repository-layout.md` is the ratified target;
`openspec/changes/README.md` sequences it). Two trees coexist until the
new one runs the full conformance suite against a real daemon — that day
the donor is deleted.

```
contracts/openapi.yaml   # API source of truth
zh/                      # THE HARNESS — module zbot/zh, stdlib-only by constitution. Knows no product, no shard.
  compose/               #   the plate: Slot · Scope · Piece · Mount/Unmount (rule 6.1)
  domain/                #   pure contracts: tool, memory, engine seams (incl. the WardHost seam), the timeline envelope
  eventbus/              #   the bus every step emits to (constitution rule 4)
  store/                 #   SQLite: sessions, messages, events, approved-source provenance (the Timeline Tree's spine)
  registry/  providers/  config/  progress/  noclobber/   # the kernel the engine dragged in with 05 — each copied because code named it
shards/                  # CAPABILITIES — each its own module, imports zh + itself (rule 6.2, ENFORCED)
  tools/                 #   builtins + MCP executor + ward file/shell tools (child processes owned, killed at Off)
  memory/                #   alaya + pieces + distiller + textutil/typeref (they need golang.org/x/text — so NOT zh)
  engine/                #   eino adapter, intent, synthesis, hooks, compaction, modelrouting, resourceindex, retrieval, sysprompt + pieces
backend/                 # THE DONOR — the previous tree. Reference only; copy from it, never into it.
frontend/                # retires into agent-jk/ui/ when agent-jk is proposed
docs/product/            # product truth
docs/architecture/       # founding brief, the layout goal, research
.agents/skills/  .pi/agents/
```

**zh is stdlib-only, and that boundary is what decides where a package lives.**
`textutil`/`typeref` import `golang.org/x/text`, so 04 moved them into the
memory shard rather than amend the constitution; `store` uses
`modernc.org/sqlite` (pure Go, cgo-free) and stays in zh. A package that
needs a non-stdlib import goes into the shard that needs it.

**Wards are a seam, not an import.** The product owns the vault
(`agent-jk/wards`); the engine runs hosted sessions against
`zh/domain.WardHost` and mounts the "wards" slot through
`domain.WardProvider`. With no provider bound the slot is off — a goal
run completes and no ward tools are offered. The reference implementation
the engine's tests use is `shards/engine/wardtest`.

**Three kinds of unit, three rules** — the whole point of the layout:

| Unit | May import | Enforced by |
|---|---|---|
| `zh/` | stdlib only, within `zh` | an explicit purity guard in zh (intra-zh imports are invisible to `go list`, so the guard names them); gates rule 6.1 |
| `shards/<name>` | `zbot/zh`, itself, third-party | `boundary_test.go` per shard (GOWORK=off, full -test closure); gates rule 6.2 — **enforced** for shards in `ENFORCED_SHARDS` |
| `agent-jk/` (future) | zh + shards; nothing imports it | gates rule 6.3 |

**How code enters the new tree — copied by reference, never by weight.**
A declaration is copied from the donor only when a unit's code names it
or a copied declaration references it. The compiler is the oracle for
what is referenced; `deadcode` over the whole workspace is the backstop
against orphans. Nothing speculative survives: no `Register`/`Boot`/
`Wire` until a shard needs them, no kernel package until a shard
imports it.

## Working Rules

- Planning changes: use OpenSpec (`openspec/`). Specs live in
  `openspec/specs/`, in-flight changes in `openspec/changes/`.
- This constitution is the authoritative statement of the brief's rules. A
  change that alters any rule encoded here updates the corresponding AGENTS.md
  file in the same change.
- No god classes. Keep it simple; Keep it modular; Keep it explainable.
- Don't boil the ocean - Simple comments so that the next agent can understand the crap you spat out.

### Backend Rules
- Add a simple AGENTS.md explaining in each package


## Verification

Run the checks relevant to what you touched. Never claim a task is complete based on reading code alone—run the commands and inspect the output.

- **Contracts (if `contracts/openapi.yaml` or handlers changed):**
  - `task codegen` — regenerate Go server types and TS client; verify zero uncommitted drift.
- **The new tree — `zh/` and `shards/` (any change there):**
  - `task test:zh` — every zh package, standalone (`GOWORK=off`), `-race`. The
    purity test in each package fails the build on a non-stdlib import,
    including an intra-`zh` one that the stdlib rule cannot see.
  - `task test:shards` — every shard module, standalone (`CGO_ENABLED=1
    GOWORK=off`; the engine's Eino JSON library is cgo), `-race`. Each
    shard's `boundary_test.go` walks the full `-test` closure; a module that
    cannot resolve its own imports is a failure, never an empty pass.
  - `task lint:zh` / `task lint:shards` — `golangci-lint` with the backend's
    config, standalone. The engine shard lints clean; zh carries 02/04's
    exported-comment debt, which the hygiene ratchet (`lint`, baseline 50)
    holds from growing — lower the baseline as it is paid down.
  - `task gates:backend` — rule 6.2 is **enforced** for every shard in
    `ENFORCED_SHARDS` (default: `tools memory engine`): the gate runs `go vet`
    standalone (a shard that cannot resolve its own imports fails) and
    walks the `go list -deps -test` closure (a resolving cross-shard import
    fails by name). Both lines are plant-falsified.
  - `task hygiene` — the ratchet (go-rules rule 7): deadcode, over-budget
    files, nolint, markers, panics, `any` fields, lint — numbers may only go
    down. A measurement that cannot run (a missing linter, zero modules) FAILS
    the gate rather than counting zero.
- **The donor (`backend/`) — while it still ships:**
  - `task test:backend` (or `go test -race ./...`) — all unit/integration tests pass using in-memory SQLite and fake LLM/engine stubs (zero live API calls).
  - `task lint:backend` (`golangci-lint run`, configured by `backend/.golangci.yml`) — zero lint errors.
  - `task budget:backend` — suite runtime budget (machine-qualified, see go-rules 4.3).
  - The backend engineering rules these enforce live in [`docs/development/go-rules.md`](docs/development/go-rules.md) — every rule states its rationale and enforcement; a rule without enforcement does not belong there.
- **Frontend (`frontend/`):**
  - `task check:frontend` (`pnpm check` / `svelte-check` + `pnpm build`) — zero TypeScript, Svelte 5 rune, or static build errors.
- **Desktop (`desktop/`, if shell or build config changed):**
  - The Wails v3 shell has not landed yet; when it does, its build task
    (compiling with embedded `frontend/dist`) joins this list — added here
    only then, not before (reviewer finding: this bullet previously named a
    `task build:desktop` that does not exist).
- **Full repo (before opening a PR or closing an OpenSpec change):**
  - `task verify` — gates, codegen (+ contract-drift regenerate-and-compare), lint, the donor's tests (incl. real-LadybugDB suite), runtime budget, **`test:zh` + `test:shards` + `hygiene` for the new tree**, and build end-to-end. A contract change runs with `CONTRACT_CHANGE=1` declared and the diff recorded in its change.

- **Documents Updated:**
  - Documents in `docs/` need to be updated as implemenation changes. (product, architecture or guidelines)

## Definition of Done

A task is **not** done until every applicable box is true:

1. **Spec & Constitution Aligned:** Implementation matches the active `openspec/changes/` spec. If any architectural rule changed, the corresponding `AGENTS.md` was updated in the same change.
2. **Contract Synced:** Any API/SSE change started in `contracts/openapi.yaml`, regenerated via `task codegen`, and has matching handler + client usage.
3. **Observable:** New agent steps, tool calls, delegations, hook decisions, or compaction runs emit structured events to `internal/eventbus` and have test coverage proving emission.
4. **Package Docs Updated:** Every new Go package under `backend/internal/` has a short, plain-English `AGENTS.md` explaining its responsibility, boundaries, and key entrypoints.
5. **Verified Locally:** All relevant Verification commands ran and passed **after** the final edit—no skipped tests, no `TODO` stubs left in critical paths, no live network calls in unit tests.
6. **Clean Diff:** No unrelated refactors, debug logs, or leftover generated junk. Ready for the next agent to read cold.
7. **Reviewed:** The `zbot-reviewer` subagent ran read-only over the change; every P0/P1 finding is fixed; `task verify` is green after the final edit. P2s are fixed or the reason is recorded in the change summary.

> For additional agent configs use `AGENTS.local.md`.
