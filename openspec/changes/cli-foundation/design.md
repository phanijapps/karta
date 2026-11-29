# Design

> Planning artifact. Decisions D-L1–D-L8 are RECOMMENDED; the operator
> takes them before apply, then they are recorded here as taken.

## Context (measured — file:line)

**What exists.** `internal/apiclient` (generated: `NewClientWithResponses`,
80 typed methods, SSE operations as a raw `*http.Response`; AGENTS.md).
Rule 5.5b (`scripts/backend-gates.sh:160–166`) allow-lists the EXACT
string `"zbot/backend/internal/apiclient"` — a sub-package
(`…/apiclient/sse`) or the suite (`…/apiconformance`) would be flagged.
`backend/AGENTS.md` "Clients Are Contract-Only" + "The Second-Client
Test". The LadybugDB suite skips unless `CHITTA_DRIVER=ladybug`
(`chitta/ladybug_e2e_test.go:15–19`) and runs in `task verify` as
`test:chitta:ladybug` — the precedent for an opt-in suite. The daemon
takes its address from `config.yaml` `server.address`
(`internal/config/config.go:66`; `cmd/zbotd/main.go:321,372`), its home
from `--home`/`ZBOT_HOME` (`main.go:52`), and bootstraps the ward vault
at an OS-aware default OUTSIDE the home (`wards.Bootstrap`, `main.go:186`;
constitution rule 1(b)) — a throwaway home alone does not keep the suite
out of the operator's Documents. SSE frames: `event: <kind>\ndata:
<json>\n\n` (`internal/server/chat_handlers.go:304`); the web client reads
them through `EventSource` by event kind (`shared/sse/timeline.svelte.ts:
104–122`). The brief names the stack: Bubbletea + Lipgloss + Cobra; none
is in `go.mod`. The web client's derivations a second client would copy:
`frontend/src/shared/api/client.ts:20–31, 80–85` (`MutationFailure`,
`ModelsFailureReason = … | "unknown" | "daemon"`).

**What the suite must prove.** That the same scenarios pass through the
Go client that pass through the TS client — mechanically. Playwright
already covers the web side; nothing covers a second transport.

## Goals / Non-Goals

**Goals:** the conformance suite as the definition of "same behavior",
run in `task verify`, against the real daemon, never touching the
operator's files; `cmd/zbot` on the generated client with the observe and
lifecycle commands; 5.5b widened by exactly what those need; every gap the
second-client test finds written down with its fix. **Non-Goals:** the
TUI; `send`; `prefs set`; `daemon stop`; any `contracts/openapi.yaml`
change (the gap list proposes some — a contract-first change of its own).

## Decisions — RECOMMENDED (operator to take)

- **D-L1 Scope = the foundation slice:** the suite + manifest + SSE
  decoder + `cmd/zbot` skeleton + `daemon start|status`, `health`,
  `sessions list|show|watch`, `wards list`, `prefs get`. Plain text, no
  Lipgloss. The TUI is slice 1 (Bubbletea/Lipgloss then).
- **D-L2 The suite runs the REAL daemon, black-box.** `TestMain` builds
  `./cmd/zbotd` into a temp dir (never the tracked `backend/zbotd`
  artifact — it may be stale), writes a `config.yaml` with
  `server.address: 127.0.0.1:<a port the test reserves and releases>` and
  `wards.vault_root: <temp>`, sets `ZBOT_HOME=<temp>`, starts the process,
  waits for `/healthz`, stops it at the end. Skipped unless
  `ZBOT_CONFORMANCE=1` (the budget gate never sees it); `task
  test:conformance` runs it in `task verify` after `budget:backend`.
  *Why not* in-process handlers (`httptest` + `internal/server`): the
  suite would import the server — exactly the coupling rule 5.5b keeps
  out of clients, and a client sees a process, not a function.
- **D-L3 Where the transport pieces live.** The `text/event-stream`
  decoder is `internal/apiclient/sse` (hand-written, unit-tested on
  recorded frames: multi-line data, keep-alives, a truncated tail). The
  suite is `internal/apiconformance` (a `Daemon` fixture, the `Driver`
  interface, the `GoClientDriver`, the scenarios). Rule 5.5b's allow-list
  becomes a tuple: `"zbot/backend/internal/apiclient/…"` any file;
  `"zbot/backend/internal/apiconformance"` only in `_test.go`. The general
  rule stays "a cmd reaches the module through the generated client
  only"; the suite is test infrastructure, as `contracttest` is for
  engines (go-rules 4.1 exempts it from the test floor; `apiconformance`
  IS tests).
- **D-L4 The manifest is `contracts/conformance-scenarios.yaml`** — next
  to the protocol it describes: `scenarios: [{ id, title, endpoints }]`
  and `gaps: [{ id, what the web client derives, proposed fix }]`.
  Two-sided coverage as tests: the Go suite asserts every id has a
  scenario; `frontend/tests/unit/conformance-coverage.test.ts` asserts
  every id appears as `@scenario:<id>` in some Playwright test title
  (grep of `tests/*.spec.ts`) and every tag names an id. Slice 0 tags the
  ids its scenarios cover; adding a tag to a title is one edit.
  *Why tags in titles:* zero harness change; the runner shows them.
- **D-L5 Initial scenarios (12):** `health` · `wards.list` ·
  `sessions.list` · `sessions.create` · `sessions.get` ·
  `sessions.state` · `transcript.paging` (after_seq / next_cursor /
  truncated) · `preferences.get-reserves` (an epoch, no seq, the document
  unchanged) · `preferences.put-409` · `models.list` ·
  `chat.send.no-provider` (the contract `Error` shape) ·
  `events.opens` (the stream opens and stays open until cancelled).
  Initial gaps (3): `models.failure-reason` (TS derives `"unknown" |
  "daemon"`; fix: a `reason` field in the contract `Error`),
  `provider.mutation-failure` (`MutationFailure`; fix likewise),
  `daemon.shutdown` (no endpoint; the UI cannot stop the daemon either;
  fix: an admin endpoint, later).
- **D-L6 Lifecycle.** `daemon start` resolves `zbotd` by `--daemon` else
  `PATH`, execs it with `--home` (the daemon's own flag; the CLI reads
  none of its files), detached by default (`Setsid`), `--foreground`
  attached; it prints the address once `/healthz` answers (or times out
  with the daemon's last stderr). `daemon status` = `health`. No `stop`.
- **D-L7 Dependencies:** `github.com/spf13/cobra` now. Bubbletea and
  Lipgloss with the TUI slice — not before.
- **D-L8 Errors and exit codes:** a contract `Error` prints `code:
  message`, exit 1; a transport failure prints `daemon unreachable at
  <address>: <err>`, exit 1; usage, exit 2 (Cobra's default). `watch`
  ends with the stream or on SIGINT (exit 130).

## Risks / Trade-offs

1. **[The suite's cost in `task verify`]** — a `go build` of the daemon
   (~2 s warm) + a process start (~0.3 s) + 12 scenarios. → acceptable
   in verify, invisible to the budget gate (opt-in).
2. **[A stale `backend/zbotd` artifact]** — the tracked binary is a
   commit hazard (house rule) and could be stale. → the fixture builds
   into a temp dir and never reads `backend/zbotd`.
3. **[Port selection race]** — reserve-then-release can lose the port. →
   retry the fixture start up to 3 times on a fresh port.
4. **[The vault default]** — the daemon would bootstrap the operator's
   Documents/wards. → the fixture's config pins `wards.vault_root`; the
   "never touches the operator's home" scenario asserts it (the temp
   vault exists; the real one's mtime unchanged).
5. **[The decoder's edge cases]** — multi-line `data:`, comment lines,
   a frame cut mid-write. → unit tests on recorded frames; the decoder
   emits complete frames only.
6. **[`watch` on a quiet session never ends]** — by design; Ctrl-C. In
   tests, a context timeout.
7. **[Scope creep: the TUI]** — out; slice 1.

## Migration Plan

Additive: a new cmd, a new test package, a widened allow-list, a manifest
file, a Taskfile task. Rollback = revert. The TUI slice builds on D-L3/
D-L4 unchanged.
