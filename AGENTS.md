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
zh/                      # THE HARNESS — module zbot/zh, stdlib-only by constitution, zero third-party deps. Knows no product, no shard.
  compose/               #   the plate: Slot · Scope · Piece · Mount/Unmount (rule 6.1)
  domain/                #   pure contracts: tool, memory, engine seams (incl. the WardHost seam), the timeline envelope
  eventbus/              #   the bus every step emits to (constitution rule 4)
  progress/              #   the run progress tracker
shards/                  # CAPABILITIES — each its own module, imports zh + itself (rule 6.2, ENFORCED). A package that needs a third-party import lives HERE, in the shard that names it — never in zh.
  tools/                 #   builtins + MCP executor + ward file/shell tools (child processes owned, killed at Off)
  memory/                #   alaya + pieces + distiller + textutil/typeref (they need golang.org/x/text — so NOT zh)
  engine/                #   eino adapter, intent, synthesis, hooks, compaction, modelrouting, resourceindex, retrieval, sysprompt + pieces
                         #   + THE KERNEL it dragged in (05): store (SQLite: sessions, messages, events, approved-source provenance — the Timeline Tree's spine), registry, providers, config, noclobber — fsnotify/keyring/x-sys/yaml/uuid/sqlite, so NOT zh
daemon/                  # THE DAEMON — module zbot/daemon (rule 6.4): the contract's HTTP/SSE handlers (chi + oapi-codegen),
                         #   the harness services they name (chat, scheduler, skillhub, mcpimport, uiprefs), the MCP probe,
                         #   boot/ — THE COMPOSITION RECIPE as a library (08): boot.Run(ctx, Config{Home, Wards, UI});
                         #   cmd/zbotd is a ~10-line main with no vault (07's headless daemon). server.MountUI serves the
                         #   product's embedded SPA after the API routes (09). apiclient + apiconformance
                         #   (drives the REAL binary; `task test:conformance`) live beside it. Nothing imports daemon but
                         #   a product's main. Ward routes mount only when a domain.WardVault is bound.
agent-jk/                 # THE PRODUCT — module zbot/agent-jk (rule 6.3): the ward vault (wards/) + the ward host/tools
                         #   (wardtools/) — the seam's (05/06) first real implementation; ui/ (the Svelte SPA, embedded
                         #   with -tags embedui — 09); cmd/zbot/ (the terminal client, contract-only — gate 5.5);
                         #   and a ~12-line main that calls the recipe with the vault bound and the UI. Nothing
                         #   below it imports it (gate 6.3, both ways). Karta — one binary with its UI, plus its CLI.
backend/                 # THE DONOR — the previous tree. Reference only; copy from it, never into it.
frontend/                # retires into agent-jk/ui/ when agent-jk is proposed
docs/product/            # product truth
docs/architecture/       # founding brief, the layout goal, research
.agents/skills/  .pi/agents/
```

**zh is stdlib-only, and that boundary decides where a package lives —
no exceptions, not even "pure Go, cgo-free" ones.** `textutil`/`typeref`
import `golang.org/x/text`, so 04 moved them into the memory shard. 05
first put the engine's kernel (`store`, `registry`, `providers`, `config`,
`noclobber`) into zh and wrote this paragraph to allow it; the reviewer
caught it (P1-3), and 04's precedent was applied: they live in the engine
shard. Every zh package carries a `purity_test.go` (plant-falsified) and
zh's `go.mod` has no third-party `require`. A boundary that admits
"stdlib plus what we need" is not one.

**Wards are a seam, not an import.** The product owns the vault
(`agent-jk/wards`); the engine runs hosted sessions against
`zh/domain.WardHost` and mounts the "wards" slot through
`domain.WardProvider`. The seam is asked by ward NAME — the engine never
computes a vault path (`LocalOnlyWard(name)`, `LocalOnlyTemplate(arch)`,
`OrchestratorModel(name)`), never names the product's tool types (a ward
read is identity against the plane captured once per inventory), and
`WardView` is `{Name}`. With no provider bound the slot is off — a goal
run completes, no ward tool is offered, the intent prompt omits its ward
step, and an unhosted source history re-authorizes without a host. The
reference implementation the engine's tests run against is
`shards/engine/wardtest`, faithful where it matters (it refuses what the
product refuses).

**Four kinds of unit, four rules** — the whole point of the layout.

| Unit | May import | Enforced by |
|---|---|---|
| `zh/` | stdlib only, within `zh` | `purity_test.go` in EVERY zh package (incl. an explicit guard for intra-zh imports); zero third-party `require` in `zh/go.mod`; gates rule 6.1 |
| `shards/<name>` | `zbot/zh`, itself, third-party | `boundary_test.go` per shard (GOWORK=off, full -test closure); gates rule 6.2 — **enforced** for shards in `ENFORCED_SHARDS` |
| `daemon/` | zh + shards + third-party; nothing imports it but a product's main | gates rule 6.4 (nothing below reaches `zbot/daemon`; the daemon's closure has no `zbot/backend` or agent-jk) |
| `agent-jk/` | zh + shards + daemon; nothing imports it | gates rule 6.3 — **enforced** both ways: no package in zh/shards/daemon reaches `zbot/agent-jk`; the product's closure names only zh, shards, daemon and itself |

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
    including an intra-`zh` one that the stdlib rule cannot see. zh has
    exactly four packages (`compose domain eventbus progress`); a fifth
    needs a constitution decision, not a `git mv`.
  - `task test:shards` — every shard module, standalone (`CGO_ENABLED=1
    GOWORK=off`; the engine's Eino JSON library is cgo), `-race`. Each
    shard's `boundary_test.go` walks the full `-test` closure; a module that
    cannot resolve its own imports is a failure, never an empty pass.
  - `task test:daemon` — the daemon, standalone (`CGO_ENABLED=1 GOWORK=off`),
    `-race`: the donor's 33 server test files against the copied code, with
    the reference ward host; the root's own tests. `task lint:daemon` lints
    it (0).
  - `task build:daemon` — builds `daemon/bin/zbotd`, the headless daemon (no vault).
  - `task build:agent-jk` — builds `agent-jk/bin/agent-jk`, THE PRODUCT (the vault bound, the UI embedded via `-tags embedui` after `build:ui`). `task build:cli` → `agent-jk/bin/zbot`.
  - `task test:conformance:product` — the suite against the PRODUCT binary: the vault scenarios run and pass; `wards.unwired` skips (the inverse of the daemon's run).
  - `task test:conformance` — THE ORACLE: builds `daemon/cmd/zbotd` FRESH,
    starts it in a throwaway home, drives every scenario in
    `contracts/conformance-scenarios.json` through the generated client +
    SSE. The definition of "same behavior" (the donor passes the same
    scenarios). Ward scenarios skip with a recorded reason on a wards-less
    daemon; a mounted-but-unvaulted ward route is a FAILURE, never a skip.
    (The donor's own suite: `task test:conformance:donor`, until it retires.)
  - `task lint:zh` / `task lint:shards` / `task lint:daemon` — `golangci-lint` with the backend's
    config, standalone. The engine shard lints clean; zh carries 02/04's
    exported-comment debt, which the hygiene ratchet (`lint`, baseline 50)
    holds from growing — lower the baseline as it is paid down.
  - `task gates:backend` — rule 6.3 is enforced for the product (nothing
    below reaches `zbot/agent-jk`; its closure names only zh, shards, the
    daemon and itself — both plant-falsified) and rule 6.4 for the daemon
    (nothing below reaches `zbot/daemon`). Rule 6.2 is **enforced** for every shard in
    `ENFORCED_SHARDS` (default: `tools memory engine`): the gate runs `go vet`
    standalone (a shard that cannot resolve its own imports fails) and
    walks the `go list -deps -test` closure (a resolving cross-shard import
    fails by name). Both lines are plant-falsified.
  - `task hygiene` — the ratchet (go-rules rule 7): deadcode, over-budget
    files, nolint, markers, panics, `any` fields, lint — EVERY row measures
    the donor AND the rebuilt tree (`zh/` + `shards/`); numbers may only go
    down. A measurement that cannot run (a missing linter, zero modules)
    FAILS the gate rather than counting zero. `deadcode` is measured from
    the WORKSPACE root (inside one module, callers in other modules are
    invisible — 72 false hits in zh alone) and its output is FILE paths.
    **Harness entry points** — exported names the rebuilt composition root
    (`backend/zh/cmd/zhd`, still on the donor) will call once re-pointed at
    the shards — are allowlisted BY NAME in `scripts/hygiene-gates.sh` and
    recorded in the owning shard's AGENTS.md (memory: 4, engine: 10); a
    name nothing calls and no root will call is deleted, not allowlisted.
- **The donor (`backend/`) — while it still ships:**
  - `task test:backend` (or `go test -race ./...`) — all unit/integration tests pass using in-memory SQLite and fake LLM/engine stubs (zero live API calls).
  - `task lint:backend` (`golangci-lint run`, configured by `backend/.golangci.yml`) — zero lint errors.
  - `task budget:backend` — suite runtime budget (machine-qualified, see go-rules 4.3).
  - The backend engineering rules these enforce live in [`docs/development/go-rules.md`](docs/development/go-rules.md) — every rule states its rationale and enforcement; a rule without enforcement does not belong there.
- **Frontend (`frontend/`):**
  - `task check:frontend` (`pnpm check` / `svelte-check` + `pnpm build`, in `agent-jk/ui/` — the product's UI since 09) — zero TypeScript, Svelte 5 rune, or static build errors. `task build:ui` is the embed's input.
  - `task test:cli` — the terminal client's tests, its conformance-driven ones against the PRODUCT binary (they read wards).
- **Desktop (`desktop/`, if shell or build config changed):**
  - The Wails v3 shell has not landed yet; when it does, its build task
    (compiling with embedded `frontend/dist`) joins this list — added here
    only then, not before (reviewer finding: this bullet previously named a
    `task build:desktop` that does not exist).
- **Full repo (before opening a PR or closing an OpenSpec change):**
  - `task verify` — gates, codegen (+ contract-drift regenerate-and-compare), lint, the donor's tests (incl. real-LadybugDB suite), runtime budget, **`test:zh` + `test:shards` + `test:daemon` + `test:agent-jk` + `test:conformance` + `test:conformance:product` + `lint:*` + `build:daemon`/`build:agent-jk` + `hygiene` for the new tree**, and build end-to-end. A contract change runs with `CONTRACT_CHANGE=1` declared and the diff recorded in its change.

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
