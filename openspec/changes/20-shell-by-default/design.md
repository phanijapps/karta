# Design

## D1 — The working directory
A run's working directory is the active ward's directory when the session's
host has one, else `~/.zbot/runs/<session>/` (created on first use,
daemon-owned, disposable). The shell tool decides it; the engine never
computes paths. The ward is entered with `karta ward use NAME` (or created
with `karta ward create NAME`) and left alone otherwise.

## D2 — `shell` is an inner capability like any other
A command whose first token is not `karta` is dispatched under the inner
name `shell` with `{"command", "timeout_seconds"}` when `shell` is in the
run's inventory; hooks match `shell`, the row and the frame carry it, the
allowlist gates it. Without the capability the refusal is `not_offered`
naming `shell`. The product supplies the capability through
`Deps.ToolsForSession`: the research plane's capabilities plus the session's
sticky ward host's tools — the ward index `wards` too (the model picks its
own ward under einohand), the ward tools and the shell. `ward_use` and
`ward_create` are wrapped with the local-only policy against
`Deps.WardHost` (the shared `modelrouting.NewWardGuard`, as the chat plane
applies it): a run that did not start local-only may not enter a local-only
ward (round 2, P1).

## D3 — The bridge
On the first `shell` call of a run the engine opens
`<rundir>/karta.sock` (0600; `Deps.RunDir(sessionID)` — required, a run
without one fails the shell call) and
puts the socket path on the call's context (`zh/domain.RunBridge`); the
shell tool reads it, writes `<rundir>/.karta/bin/karta` (`exec "$KARTA_BIN"
"$@"` — the `karta` client beside the product, else `__karta "$@"`), prepends
that directory to `PATH` and sets `KARTA_SOCKET`, `KARTA_BIN`. The product binary's `__karta` mode connects, sends
`{argv, cwd}` (resolving `--json -` from stdin and `--json @file` first),
prints the reply's stdout/stderr and exits with its code. The client is
`agent-jk/bin/karta` (`daemon/kartaclient`, stdlib only) when the product
ships it beside itself — `task build:agent-jk-hand` builds it — else the
product binary's `__karta` mode (which carries the engine libraries'
startup banner into the script's output: the reason for the little binary).
The shim and a `karta` shell function (`BASH_ENV`, so a login shell's
profile cannot reset `PATH` past it) live under `<rundir>/.karta/`, never
in the person's ward. A plane's call (Quick Chat's command tool: no run)
opens no bridge and writes no shim. The bridge's context is the run's,
uncancelled by any one step; `closeBridge` cancels it, and a call still in
flight answers exit 4 and records nothing. The engine serves
each connection in a goroutine: argv → one `Parse` (re-quoted) → the one
dispatch path under the run's scope. The bridge closes before the run's
terminal frame (a call after that exits 4; a call still in flight stops —
the tool never starts after the cancel, no post-hook frame follows, and
its record sits under the bridge's lock so `closeBridge` orders behind
it). The socket's name is the bridge's own (`karta-<nanos>.sock`): two
calls racing to open a run's bridge never unlink each other's.

## D4 — The record
Every inner call is one tool row (`tool_call_id` = `script:<n>`) and one
`tool_call` frame whose `ParentID` is the shell step's event id — allocated
when the shell call starts and used for its frame too. The model's window
skips `script:` rows: the record is the person's; the model reads the
script's output once. `zh/domain` gains the context keys only
(`WithRunScope`/`RunScopeFrom`, `WithRunBridge`/`RunBridgeFrom`) — stdlib,
no socket code in the kernel.

## D5 — The verbs
`ward list` → `wards` (the ward index — the model picks its ward under
einohand, so the research run offers it); `ward ls PATH` → `ward_list`
(the active ward's files); `ward use NAME` → `ward_use`; `ward create NAME
[--json {…}]` → `ward_create`; `ward read PATH` → `read`; `ward write PATH
--json {…}` → `write` — the product's names (round 1, P0). `mcp call SERVER TOOL [--json
{…}]` → the typed tool `mcp_<server>_<tool>` when it is in the inventory
(else `not_offered`); `mcp tools SERVER` lists that server's tools the run
may use — name and first sentence — as help does. A verb for a capability
the run lacks stays `not_offered`.

## D6 — The texts
The `bash` description: run commands in the workdir; output is bounded and
the full text kept; `karta …` reaches Karta's own capabilities and `karta
help` lists them; a shell command can be a script that calls `karta` — only
what it prints returns. Refusals: `karta X is not available in this build;
run karta help` — no change numbers.

## D7 — Session hosts on the hand build
`daemon/boot/wardhosts.go` (hand tag): one `WardHost` per session over the
ward provider, created lazily; transitions bind the session
(`SetSessionWard`) and emit `ward_entered`/`ward_created` durable-first;
`ensureWard` re-enters the bound ward (the research path already calls it);
`activeWardName` feeds the local-only policy. The kit hooks the shared
recipe expects are set.

## Known limits (round 1)

- `mcp call` resolves `mcp_<server>_<tool>` against the inventory by
  prefix; a server name containing `_` is split at the first one.
- A script-heavy run writes many `script:` rows; the research exchange's
  response replays 500 rows, so a long run's final row can fall outside
  it (the Timeline carries everything).
- The UI attaches tool rows to assistant call ids: `script:` rows and
  their `parent_id` nesting show live over SSE but not after reload —
  change 25's territory.
- The shell is unsandboxed (the recorded trust decision); the bridge
  socket is 0600 under the home or a private temp dir.
- A `--json` payload is bounded by the parser's argument size (4 KiB), so
  `--json @file` spares the quoting, not the size: a real document goes
  through the shell (`cat > file <<EOF`), not through a verb.
- `daemon/apiconformance/scenarios.go` sits at the 500-line budget; split
  it when next touched.

## Risks

- **The shell is unsandboxed** (the recorded trust decision): reads and
  writes anywhere. Hooks on `shell` see the whole script; the description
  steers writes to the working directory. A sandbox is a separate decision.
- **A script can outlive the step's timeout** — no: the process group is
  killed and the bridge closes with the run.
- **Parallel `karta` calls from one script** — separate connections; the
  scope is read-only per call; the hook runner and capabilities are
  concurrent-safe.
