# Proposal

## Why

The owner used einohand for a real task — *"build my personal wiki from my
Obsidian journal"* (`research-1796830777944429414-1`, 12 turns, 46 tool
calls). **32 of the 46 calls were refused**: `ls "/media/…/Journal"` came
back `ward_required` (a plain command needs an active ward), every attempt to
open that gate came back `not_available … arrives in change 20` (`karta ward
use/create`, `karta delegate`, `karta help plan/goal/status`), and the model
spent the session discovering "tools" instead of working. It ended honestly —
*"no shell, no delegation, no file verbs — that's the roster"* — with a script
for the owner to paste.

The owner's rule: **with bash, tools don't exist.** The shell is the way
work gets done; Karta's own capabilities are commands callable from inside
it; a ward is a place, not a permission. 19 gated plain commands behind a
ward and led the description with discovery; this change reverses both and
builds what the gate was waiting for.

## What Changes

- **A plain command runs.** It executes as the inner capability `shell`
  (the product's ward shell: cwd-pinned, scrubbed env, process-group kill,
  bounded output with the full text kept) in the run's working directory —
  the active ward if one was entered, else a per-session scratch directory
  `~/.zbot/runs/<session>/`. `ward_required` is gone. Hooks match `shell`;
  the row and the frame carry it.
- **`karta` is callable from inside scripts.** Each run gets a Unix socket
  and a generated `karta` shim first on `PATH`; every inner call goes through
  the one dispatch path under the run's scope — hooks, allowlist, local-only,
  rows and nested frames — and only what the script prints returns. Exit
  codes: 0 result · 1 the tool failed · 3 a refusal · 4 the run ended. The
  client is the little `karta` binary the product ships beside itself
  (else the product binary's hidden `__karta` mode): no capability is ever
  a CLI process. Quick Chat's shell runs in its run directory without a
  bridge.
- **The ward verbs**: `karta ward list` (the index), `karta ward use /
  create`, `karta ward ls` (the active ward's files), `karta ward read /
  write` — onto the ward tools the product already has, under their real
  names. Entering a ward
  changes the working directory, makes its `AGENTS.md` the task's guidance,
  and binds the session (restarts re-enter). The hand build keeps a sticky
  host per session, as the chat plane does.
- **The MCP verbs**: `karta mcp call SERVER TOOL --json {…}` and `karta mcp
  tools SERVER`, onto the daemon's live MCP executor — callable from
  scripts like any verb.
- **The description leads with the shell**, not discovery: run commands in
  the workdir; full output is kept, print what you need; `karta …` reaches
  Karta's own capabilities, `karta help` lists them.
- **Refusals stop advertising the future**: an unknown or unavailable verb
  says so and points at `karta help`; no change numbers reach the model.
- **`--json -` (stdin) and `--json @file`** — the shim resolves them before
  the parser sees the object, so scripts never fight quoting.
- **The ward step per engine**: the research kind's `ward_step` becomes
  `eino.ward_step` (`ward_use(name=…)`) and `einohand.ward_step` (`karta
  ward use NAME`).

**Not in this change.** Skill search (`karta skill search/show`); delegation
from scripts (22); a sandbox (the shell stays unsandboxed by the recorded
trust decision; hooks on `shell` can block patterns); dropping the analyst
on the hand build (28, after `karta ward list` exists).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `einohand-engine`: a plain command runs as `shell` in the working
  directory; `karta` is callable from scripts through a per-run bridge with
  the run's policy and record; the ward and MCP verbs; refusals name the
  present, not the future.
- `system-prompt`: the research kind's ward step is engine-specific.
- `ward-hosting`: the hand build binds a session's ward and re-enters it.

## Impact

`engines/einohand` (bridge, verbs, dispatch, records, description),
`agent-jk/wardtools` (the shell's scratch dir, env and shim),
`agent-jk`/`daemon/boot` (the hand build's session hosts, tools-for-session,
run dirs; the `__karta` route), `daemon/kartaclient` + `agent-jk/cmd/karta`
(the run bridge's client — a stdlib-only package and the little binary the
hand product ships beside itself), `daemon/chat` (the window skips script
rows), `shards/engine/config` (the seeded research kind and the ward-step
migration), `shards/engine/intent` (the hand ward step), `shards/engine/
modelrouting` (the shared ward guard), `zh/domain` (run scope and bridge
context keys), `Taskfile.yml` (the client binary), conformance
`research.shell-by-default` and `chat.shell-by-default`. No contract
change, no UI change.
