# backend/ — Go Constitution

> The tree is `zh/` (harness) + `shards/` (capabilities) + `agent-jk/`
> (product). The ratified layout and its rules:
> [`docs/architecture/goal-repository-layout.md`](../docs/architecture/goal-repository-layout.md).
> `backend/` itself is vestigial and goes at the module split (slice 7).

Scope rules for all Go work in `backend/` (daemon `zbotd` + Bubbletea CLI
`zbot`), on top of the root constitution. Target stack: Go 1.26+,
`net/http` + `chi` + SSE; `zbot.db` (SQLite) for sessions/Timeline; alaya (LadybugDB: memory + knowledge graph) at `~/.zbot/data/alaya/`; local ONNX embeddings.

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

The tree has two zones (the `add-chitta` change made this explicit — archived under its former name; the capability is Alaya — Chitta → Khosha → Alaya, rename-chitta-khosha then rename-khosha-alaya):

- **Kernel** — everything under `backend/internal/`: domain seams,
  config, registry, eventbus, store, server, mcpclient, chat, tools,
  skillhub. Kernel packages never import the plugin zone; the
  composition root (`cmd/zbotd`) wires plugins.
- **Plugin zone** — capability packages directly under `backend/`, e.g.
  `backend/alaya` (memory + knowledge graph over its own LadybugDB at
  `~/.zbot/data/alaya/`). A plugin imports kernel seams downward and
  nothing imports it back. Relocating `internal/engine` into the zone
  (as `backend/engine`) is a planned follow-up; until then the eino
  adapter stays at `internal/engine/eino`.

```
compose                   (the socket plate — stdlib ONLY, like domain; purity_test.go enforces it.
                            Nothing in it knows about Karta. pieces/* and cmd/zbotd import it; never the reverse)
pieces/<name>             (a capability's compose jacket: imports compose + the ONE package it wraps, plus
                            the types that package's constructor takes (store, eventbus, registry, tools,
                            domain settings) — never another piece, never cmd/zbotd. If it needs to CALL a
                            third package rather than pass its type, it is two pieces)
domain                    (pure types & interfaces ONLY — zero internal imports)
  → config, registry, eventbus, uiprefs (a leaf: stdlib + yaml only; imported by
    server alone — go-rules 5.5a)
    → compaction, hooks, tools, wards
      → server, channels
apiclient                (generated leaf: stdlib + oapi-codegen/runtime — the CLIENT)

plugin zone (outside internal/):
alaya → domain, config, eventbus, tools  (kernel never imports alaya)
distiller → domain, alaya (public surface) + kernel seams via cmd adapters
cmd/zbotd → server + plugins + pieces    (composition root — the ONE process that owns ~/.zbot;
                                            mount.go is the mount list: the one front door that mounts pieces)
cmd/<client> → internal/apiclient only   (rule 5.5b: the CLI, adapters, tests included)

Zone rule extension (the `chitta-distillation` change, archived): a plugin-zone composition
component (distiller) may import other plugins' public surfaces and
kernel seams; nothing imports it but cmd. Kernel stays clean.
```

`cmd/zbotd` wires everything; it imports `server` and the plugin zone,
never bypassing the graph. Every other `cmd/` is a **client** (see
"Clients Are Contract-Only" below). A new package's placement in this graph
determines what it may import.

## Clients Are Contract-Only

The daemon is the single point of contact: web, desktop, the CLI and every
future adapter (A2A/A2C, a peer zbot) get the SAME behavior because there
is ONE implementation behind `contracts/openapi.yaml`. A client therefore:

- imports the backend module only through `internal/apiclient` — the
  generated typed client (`task codegen`; never hand-edited; rule 5.5b
  gates this per `cmd/`, `_test.go` included, the plugin zone included:
  `alaya` and `distiller` own data under `~/.zbot/` too);
- never opens the daemon's STATE under `~/.zbot/` itself — every package
  that does lives under `internal/` or the plugin zone, which a client
  cannot import; it gets everything through the contract, preferences
  included. The one exception is `zbot daemon start`'s own redirection:
  the detached daemon's stdout/stderr are appended to `<home>/zbotd.log`,
  a file the CLI creates and reads only to report a failed start (a piped
  child would die of SIGPIPE once the CLI exits); `--home` is passed as
  the daemon's flag AND as `ZBOT_HOME` — the daemon honors the flag
  itself since daemon-parity-2 (`server.SetHome`); the env stays as
  belt-and-braces;
- stops it through the contract: `POST /api/admin/shutdown` (202, then
  the SIGTERM path) behind the mutation guard and the `api_token` bearer
  when set; an EXPOSED bind refuses without a token (403 `token_required`).
  Derived caches live under the home — the embedding model at
  `<home>/data/cache/fastembed` (`alaya.EmbedModelDir`; the setup tool
  warms it); the tokenizer library's dir is pinned under the home by the
  LAUNCHER's `GO_TOKENIZER` (its init creates the dir before main runs —
  a directly launched `zbotd` leaves an empty `~/.cache/tokenizer`;
  vendoring that init is the follow-up — the one daemon-side gap still
  open, partially); `daemon-parity-2` closed the other three
  (`daemon.home-flag`, `daemon.extension-discovery`, `daemon.shutdown`) and the web replay gaps
- proves it: `cmd/zbot`'s tests run the client conformance suite
  (`internal/apiconformance`, opt-in `ZBOT_CONFORMANCE=1` — `task
  test:conformance`, in `task verify`): the manifest
  (`contracts/conformance-scenarios.json`) through the generated client
  against a real daemon in a throwaway home, then the commands end to
  end. Every manifest id has a Go scenario; web ids are tagged
  `@scenario:<id>` in Playwright titles (go-rules 5.6). The address
  fallback is the daemon's documented default bind, a constant in
  `cmd/zbot` — not a read of the contract (the generated client requires
  a caller-supplied base). Lifecycle
  commands (`zbot daemon start`) exec the daemon binary and read none of
  its files;
- reads `text/event-stream` from the response body with its own small
  decoder (the generated client returns SSE as a raw `*http.Response`, as
  `frontend/src/shared/sse/` does on the web); "no hand-rolled bindings"
  governs request/response shapes, not stream parsing;
- takes the daemon's address from config (`--address` / env), never from
  the contract's `servers:` entry — the same knob points a client at a
  peer;
- tests against `httptest` or a dev daemon — a client test cannot start
  `internal/server` in-process (the rule covers `_test.go`).

## The Second-Client Test

Anything a second client would have to **re-derive from raw events to match
the UI** is a contract gap: fix the contract (an `openspec` change to
`contracts/openapi.yaml` — a state-snapshot field or an event), never copy
the derivation. Precedent: `SessionState.intent_analysis_event` moved the
analysis-chip ordering into the contract after a reviewer chain kept
finding races. The conformance suite's manifest
(`contracts/conformance-scenarios.json`) lists the open gaps; CLOSED by
`contract-parity`, as the rule's worked examples: the warden marker
(`is_warden` is a field — clients tested the id), the sessions cursor
(pass `next_cursor` through — clients built `page*100`), the events 404
(a stream was opened for an unknown session), the sync send's 502 (typed
now; the contract called it the wrong schema), and — by
`web-replay-parity` — the replay boundary (a `replay_done` control
frame, not a quiet-timer guess), the transcript tail (`before_seq`, not
a page loop) and the provider mutation codes (a contract enum, not a
client's list). Still open: `analysis.precedence` — DEFERRED: the
documented D-P5 comparison; a monotonic seq on live frames is a wide
engine change for the lowest-value gap. The seam's repeat-by-id is a
STATED client obligation (the subscription precedes the replay; ids are
not persist-ordered, so the server cannot filter) — every client
dedupes. `daemon-parity-2` closed the
daemon-side gaps (`daemon.home-flag`, `daemon.extension-discovery`,
`daemon.shutdown`; `tokenizer.cache-location` partially — see "Clients
Are Contract-Only").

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
  (contract `UiPreferences`; the daemon's behavior is specified in
  `openspec/specs/api-contract`). A leaf imported by `server` alone, its
  file names in no other Go file (go-rules 5.5a): no agent reads or writes
  them — the agent's I/O boundary is its tool surface, and the shell
  interprets session events (auto-dock, auto-open), it never writes the
  layout. Missing or unparseable = no preferences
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
