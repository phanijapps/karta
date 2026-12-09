# einohand-engine

## ADDED Requirements

### Requirement: The shell is the default path

A command whose first token is not `karta` SHALL execute as the inner
capability `shell` when that capability is in the run's inventory — the
product's ward shell: cwd-pinned to the run's working directory, a scrubbed
environment, the process group killed on timeout, bounded output with the
full text kept. Hooks SHALL match `shell`; the durable tool row and the
`tool_call` event SHALL carry it; the agent allowlist SHALL gate it. Without
the capability the refusal SHALL be the typed `not_offered` naming `shell`.
The run's working directory SHALL be the active ward's directory when the
session's host has one, else `~/.zbot/runs/<session>/`. (This replaces the
`ward_required` refusal of 19.)

#### Scenario: A plain command runs

- **WHEN** the model sends `ls /some/path` in a run offered `shell` and no
  ward is active
- **THEN** the command runs in the session's scratch directory, the tool row
  is named `shell`, and no `ward_required` refusal exists

#### Scenario: Inside a ward

- **WHEN** the session has entered a ward and the model sends a plain command
- **THEN** it runs with the ward's directory as its working directory

#### Scenario: Without the capability

- **WHEN** a product offers no `shell` capability and the model sends a plain
  command
- **THEN** the result is the typed `not_offered` refusal naming `shell`

### Requirement: `karta` is callable from scripts

On the first `shell` call of a run the engine SHALL open a per-run Unix
socket and the shell tool SHALL put a generated `karta` shim first on the
script's `PATH` — in the run directory, never in the person's ward — and a
`karta` shell function sourced through `BASH_ENV` (a login shell's profile
cannot reset it away); the client is the little `karta` binary the product
ships beside itself (no engine libraries: a script's output stays clean),
else the product binary in a hidden client mode — no capability is ever a
CLI process. A plane's call (Quick Chat's command tool, no run) SHALL open
no bridge and write no shim. Every inner call
SHALL go through the one dispatch path under the run's scope: hooks under the
inner name, the allowlist, the local-only rule. Each inner call SHALL be one
tool row (`tool_call_id` = `script:<n>`) and one `tool_call` frame whose
`ParentID` is the shell step's event; the model's window SHALL skip `script:`
rows. Exit codes: 0 a result (stdout carries the capability's output), 1 the
tool failed, 3 a typed refusal (`[code] text` on stderr), 4 the run ended.
`--json -` SHALL read the object from stdin and `--json @file` from a file,
resolved before the parser sees it.

#### Scenario: A script calls a verb

- **WHEN** a script runs `karta memory recall "x" | head -c 20` in a run
  offered `memory_recall`
- **THEN** the recall executes under its inner name with the hooks' decision
  recorded, a `script:` row and a nested frame exist, and only the printed
  bytes return to the model

#### Scenario: Policy holds inside scripts

- **WHEN** a script calls a verb a PreToolUse hook blocks, or one the agent's
  allowlist excludes
- **THEN** the call does not run and the script reads the typed refusal on
  stderr with exit 3

#### Scenario: After the run

- **WHEN** a `karta` call arrives after the run's terminal frame
- **THEN** the shim exits 4 and nothing runs

#### Scenario: In flight when the run ends

- **WHEN** a `karta` call is still running when the run ends
- **THEN** it stops, the daemon does not panic, and no row lands after the
  terminal frame

#### Scenario: A script fans out

- **WHEN** a script runs six `karta` calls in parallel
- **THEN** each is recorded under its own `script:<n>` id

### Requirement: Ward and MCP verbs

`karta ward list` (the ward index), `karta ward use NAME`, `karta ward
create NAME`, `karta ward ls PATH` (the active ward's files), `karta ward
read PATH` and `karta ward write PATH --json {…}` SHALL resolve to the ward
tools the product offers under their real names (`wards`, `ward_use`,
`ward_create`, `ward_list`, `read`, `write`). Help SHALL know every verb
this build offers, a family without a verb SHALL ask for one, and a family
this build does not offer SHALL say so in the present tense. `karta mcp call SERVER TOOL --json {…}` SHALL
resolve to the typed tool `mcp_<server>_<tool>` when the run offers it, and
`karta mcp tools SERVER` SHALL list that server's tools the run may use with
their descriptions, as help does. A verb for a capability the run lacks SHALL
be the typed `not_offered` refusal.

#### Scenario: Help reaches the verbs

- **WHEN** the model sends `karta help ward use`, `karta ward list --help`
  or `karta help mcp call`
- **THEN** each answers with the verb's arguments or the MCP call's shape —
  never "not available in this build"

#### Scenario: The local-only policy holds

- **WHEN** a run that did not start local-only sends `karta ward use` or
  `karta ward create` for a local-only ward or archetype
- **THEN** the enter is refused inside the hooks around the tool (the first
  engine's and the chat plane's rule), the ward tool does not run, and a
  local-only run enters

#### Scenario: No run directory, no shell

- **WHEN** a run has no run directory (a product wired none)
- **THEN** its plain commands fail with the error naming the run directory
  and no bridge opens

#### Scenario: Entering a ward

- **WHEN** the model sends `karta ward use homework` in a run offered
  `ward_use`
- **THEN** the session enters the ward, the binding is recorded, and the
  next plain command runs in the ward's directory

#### Scenario: An MCP call from a script

- **WHEN** a script runs `karta mcp call brave-mcp brave_web_search --json
  {"query":"x"}` in a run that offers that tool
- **THEN** the typed MCP tool executes under its name and its output reaches
  the script's stdout

### Requirement: Refusals name the present

The `bash` description SHALL lead with the shell — commands run in the
workdir, output is bounded and the full text kept — and name `karta …` and
`karta help` as the way to Karta's own capabilities. A verb that is not a
Karta command, or one this build does not offer, SHALL be refused with text
that says so and points at `karta help`; no change number SHALL reach the
model.

#### Scenario: An unknown verb

- **WHEN** the model sends `karta delegate scout -- x`
- **THEN** the refusal says `karta delegate` is not available in this build
  and names `karta help`, with no change number
