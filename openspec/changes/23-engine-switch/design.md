# Design

## Context (read at `main` `99a786c`)

- **The composer names the eino engine in 22 places across 8 files**
  (`daemon/boot/boot.go, catalog.go, evidence_review.go, intentwiring.go,
  mount.go, researchpath.go, session_eviction.go, session_state_wiring.go`):
  15 the concrete type, 19 the evidence-review types, `New` ×3, and one
  each of `RunOptions`, `LoopADK`, `LocalModelFallback`,
  `RestrictedModelAdmission`, `EvidenceReviewer`. It calls twenty setters
  that einohand does not have (`SetCapabilities`, `SetWardProvider`,
  `SetDepthCap`, `SetParallelLimit`, `SetLoop`, `SetResolvedCloudModel`,
  `SetPinnedModelPolicy`, `SetModelProposalValidator`, `SetHookRunner`,
  `SetSessionState`, `SetHistoryAdmission`, `SetEvidenceReviewer`,
  `SetCompactorFactory`, `SetLocalModelFallback`,
  `SetRestrictedModelAdmission`, `SetMCPTools`, `SetMCPAdmission`,
  `ActiveWardName` …).
- **The seam is already the slot's type** (18): `mount.go` creates
  `compose.NewSlot[domain.AgentEngine]`; the intent and recovery pieces
  read the seam; the wrapper takes any `AgentEngine`.
- **einohand's `Deps`** (19): `Providers`, `Store`, `Bus`, `Tools`
  (a `domain.Provider`), `Snapshot`, `Hooks`, `InputBudget`, `MaxSteps`,
  `SystemPrompt`, `NewModel`. It has no setters.
- **Build tags are precedent** in the tree (`agent-jk/wardtools/*_unix.go`,
  `desktop`'s `DESKTOP_TAGS`, the UI's `embedui`); `task build:agent-jk`
  already builds with `-tags embedui`.
- **The product binary carries no einohand code today** (`strings … |
  grep -c 'einohand: '` → 0).

## Goals / Non-Goals

**Goals.**

1. The product and the headless daemon each build in two flavours: `eino`
   (the default, byte-for-byte today's behaviour) and `einohand`
   (`-tags einohand`), one engine per binary, neither containing the other.
2. The shared recipe speaks only `domain.AgentEngine` and the seam slot;
   every eino-typed line lives in `engine_eino.go`.
3. Gates, lint, tests and the conformance suite run under both tags.

**Non-Goals.** Any change to either engine; the UI projection of a command
(24: a contract field); the einohand shell and skills (20); the context
view (21); threads and feeds (22); a runtime switch; both engines in one
binary.

## Decisions

### D1. One tagged wiring file per engine; the shared recipe speaks the seam

`daemon/boot/engine_eino.go` (`//go:build !einohand`) carries everything
that names `einoengine.*`: `mountEngine` (today's `enginepiece.Deps` +
Configure callback, verbatim), `catalogAndRouting`, `sessionState` and
`compactor` wiring, the evidence reviewer, the model-proposal validator,
and the three recipes' eino-typed parts. `engine_einohand.go`
(`//go:build einohand`) mounts `einohand.New(Deps{…})` on the seam slot and
returns nil extras. Both expose the same three functions to `boot.go`:
`mountEngine(ctx, m, inputs) (domain.AgentEngine, error)`,
`engineExtras{}` (a struct of optional hooks the shared recipes call when
non-nil: `modelProposalValidator`, `sessionState`, `recovery`, `evidence`), and
`progressiveSkills(cfg) bool`.

*Alternative:* a runtime switch with both engines compiled in. *Rejected:*
the owner's decision — build time, `eino` never bloated. *Alternative:* an
engine registry/factory. *Rejected:* one binary would still carry both.

### D2. What einohand gets, and what it does not

Inputs it takes: the provider store, the store, the bus, the research
capability plane as its `Tools` provider (so `memory_*` / `knowledge_*`
reach it through the same plane), the roster snapshot (agent allowlists
and prompts), the hook runner, the input budget, the model builder. It
does not get: wards (the shell arrives in 20 — a ward-less goal run is a
valid state), session-state feeds (22), the plan tools (22), the evidence
reviewer and synthesis retry (the routes answer `unavailable`, as the
first engine's own "not mounted" states do), MCP admission and history
(receipts are eino's inner workings).

### D3. Both builds are measured

`task build:agent-jk-hand` / `build:daemon-hand`; `gates` vets `daemon`
under both tags; `lint:daemon` and `test:daemon` run twice; `verify` runs
`test:conformance:product` and `test:conformance:product-hand`. The
hygiene ratchet's lint row covers the tagged file (lint under the tag).
The UI is untouched.

### D4. A conformance scenario proves the one-schema run on the hand build

The product conformance suite's research path gets a deterministic
fake-model scenario (it drives the real binary) asserting analysis → a
`tool_call` under an inner name or `bash` → completion, and no raw
command in the generated-client transcript. Under the eino build the same
scenario must still pass with its typed tools (the scenario asserts the
engine-neutral facts: a tool_call frame, a completion, no command text).

## Risks / Trade-offs

1. **Two builds to keep green** — the cost of "one engine per binary";
   the oracle runs both.
2. **The hand product is early**: refusals read as `bash` cards; the
   ward shell, skills, the view and threads are 20–22. Stated in the
   proposal; `eino` stays the window's build until the owner switches.

## Migration Plan

None: the default build is unchanged; the hand build is new.

## Open Questions

None beyond the proposal's two defaults.
