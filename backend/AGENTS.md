# backend/ — Go Constitution

Scope rules for all Go work in `backend/` (daemon `zbotd` + Bubbletea CLI
`zbot`), on top of the root constitution. Target stack: Go 1.26+,
`net/http` + `chi` + SSE; `zbot.db` (SQLite) for sessions/Timeline; chitta (LadybugDB: memory + knowledge graph) at `~/.zbot/data/chitta/`; local ONNX embeddings.

## Engine Isolation Rule

**Only `internal/engine/eino/` may import `github.com/cloudwego/eino`** (and
its `eino-ext` modules). Every other package depends exclusively on the
`domain.AgentEngine` interface. Swapping engines means adding
`internal/engine/<new-engine>/` implementing `domain.AgentEngine` and flipping
`engine:` in `~/.zbot/config.yaml` — nothing else changes.

## Compaction Rule

Compaction logic lives in `internal/compaction/` and implements
`domain.Compactor` (`ShouldCompact`, `Compact`). It operates purely on
`domain.Message` and `domain.TokenBudget`. It is NEVER hardcoded inside an
engine adapter — including a framework's own summarization middleware
(engine-adk-spine G4); engines integrate it via a thin middleware adapter
(Eino: `internal/engine/eino/mw_compaction.go`, a `ChatModelAgentMiddleware`
`BeforeModel` hook) that leaves the policy to the service, raises
`PreCompact` through the hook runner itself (one emitting seam — the decision
is a `hook_decision` event with the run's attribution; a block skips the pass)
and emits a `CompactionTriggered` event (tokens before/after, strategy). The daemon wires the policy's summarizer model
(`compaction.summarizer`); adapters only bind it to the run's model.

## Downward Dependency Graph

The tree has two zones (the add-chitta change made this explicit):

- **Kernel** — everything under `backend/internal/`: domain seams,
  config, registry, eventbus, store, server, mcpclient, chat, tools,
  skillhub. Kernel packages never import the plugin zone; the
  composition root (`cmd/zbotd`) wires plugins.
- **Plugin zone** — capability packages directly under `backend/`, e.g.
  `backend/chitta` (memory + knowledge graph over its own LadybugDB at
  `~/.zbot/data/chitta/`). A plugin imports kernel seams downward and
  nothing imports it back. Relocating `internal/engine` into the zone
  (as `backend/engine`) is a planned follow-up; until then the eino
  adapter stays at `internal/engine/eino`.

```
domain                    (pure types & interfaces ONLY — zero internal imports)
  → config, registry, eventbus, uiprefs (a leaf: stdlib + yaml only)
    → compaction, hooks, tools, wards
      → server, channels

plugin zone (outside internal/):
chitta → domain, config, eventbus, tools  (kernel never imports chitta)
distiller → domain, chitta (public surface) + kernel seams via cmd adapters
cmd/* → server + plugins                   (composition root)

Zone rule extension (add-chitta-distillation): a plugin-zone composition
component (distiller) may import other plugins' public surfaces and
kernel seams; nothing imports it but cmd. Kernel stays clean.
```

`cmd/zbotd` and `cmd/zbot` wire everything; they import `server` and below,
never bypassing the graph. A new package's placement in this graph determines
what it may import.

## Testing Rule

Table-driven unit tests. In-memory SQLite (`:memory:`) for store tests. Fake
LLM/engine stubs for engine and middleware tests. **Never hit live APIs in
unit tests.** Every `domain.AgentEngine` implementation runs the shared
conformance suite (`internal/engine/contracttest`) against fakes AND the
real adapter — an engine swap that breaks the streaming contract fails
its own tests.

## Engineering Rules and Enforcement

The authoritative backend engineering rules live in
[`../docs/development/go-rules.md`](../docs/development/go-rules.md):
naming and file-size budgets, error/context discipline (including the
`ctx-ok:` marker convention for documented `context.Background()` sites),
concurrency ownership, test floors and the runtime budget, and review
gates. They are enforced mechanically — `backend/.golangci.yml` plus
`scripts/backend-gates.sh` wired into `task verify`, with the residual
judgment checks (rules keyed `[reviewer]`/`[test]` in that document)
owned by zbot-reviewer and the suites — so a rule change updates that
document and its enforcement in the same change. Known
defects whose fix is deferred are pinned by characterization tests that
name their owning follow-up, never left as silent comments.

## Other

- Domain layer (`internal/domain/`) stays pure: types and interfaces only,
  zero imports from other internal packages.
- The registry (`internal/registry/`) loads `~/.zbot/config/**` plus the top-level skills/hooks roots with `fsnotify`
  hot-reload; zero hardcoded agents, prompts, skills, hooks, or MCPs.
- Shell preferences (`internal/uiprefs`): `~/.zbot/config/ui.yaml` — the
  layout and appearance the user chose, behind `GET/PUT /api/ui/preferences`
  (contract `UiPreferences`). Missing or unparseable = no preferences
  (never an error for the shell); validated by field; written atomically;
  write order is clock-free — GET reserves the page an `epoch` (the counter
  file `config/ui.epoch`; the document is never written on a read), PUT
  carries `(epoch, seq)` and is 409 `stale_write` unless the pair beats the
  last accepted write (order within and across one shell's pages — not an
  ETag).
- Hook execution (`internal/hooks.Runner`, implementing `domain.HookRunner`)
  follows the exit-code contract: the manifest's `command` runs through
  `sh -c` in the manifest's directory with the `HookEvent` as JSON on stdin;
  exit 0 allow, exit 2 block (stderr → the agent as a recoverable error),
  any other non-zero exit or the timeout (`timeout_ms`, default 10 s,
  clamped 1–60 s) warn-and-continue; several matching hooks combine block >
  warn > allow with per-hook reasons. A hook failure is a DECISION, never a
  run failure. The `matcher` applies to the event's subject (tool name for
  Pre/PostToolUse, agent name for SubagentStop; ignored otherwise). Seams:
  Pre/PostToolUse in the engine's tool wrapper, SessionStart/End at the
  root run's edges (advisory), SubagentStop on the delegation fold-back
  (advisory), PreCompact in the compaction policy (block skips the pass).
  Every decision is a durable-first `hook_decision` event. Operator
  reference: docs/development/hooks.md (hook-runner).
