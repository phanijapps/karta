# agent-management Specification

## Purpose

Daemon-managed lifecycle for declarative agent definitions under `~/.zbot/agents/`: one canonical `.yaml` format, honest runtime-enforced configuration, atomic no-clobber mutations, safe one-time migration of legacy `.md`/`.yml` files, Rule 1 workspace containment, immediate registry publication, and per-file load-error visibility.

## ADDED Requirements

### Requirement: Single canonical YAML format and crash-restartable legacy migration

Live agent definitions under `~/.zbot/agents/` SHALL use **`.yaml` exclusively** (`.yaml` lowercase extension, `system_prompt` YAML scalar, decoded strictly via `KnownFields(true)` with no trailing YAML documents and raw size ≤ 512 KiB). Any leftover `.md`, `.yml`, or uppercase `.YAML` file in `~/.zbot/agents/` SHALL be reported as an explicit `LoadError` rather than silently skipped.

Bootstrap SHALL seed the default agent examples as `*.example.yaml` and SHALL run a crash-restartable one-time migrator (`migrateLegacyAgents`) converting any pre-existing `~/.zbot/agents/*.md` / `*.yml` / uppercase `*.YAML` files into `<stem>.yaml` via atomic no-clobber install (`noclobber.InstallNoClobber`) and archiving each converted source file outside `~/.zbot/agents/` under `~/.zbot/data/legacy-agents/` (never deleting user bytes and never overwriting existing archives). If a prior crash left `<stem>.yaml` with byte-identical converted content while the source remained, rerunning migration SHALL complete archival idempotently; if `<stem>.yaml` differs, migration SHALL leave both files untouched so the conflict surfaces as a `LoadError`.

#### Scenario: Created agent writes pure YAML and round-trips cleanly

- **WHEN** `POST /api/agents` creates an agent named `coder` with `folder`, `tools: []`, `mcps: []`, `max_steps`, `compaction`, and a multi-line `system_prompt`
- **THEN** `~/.zbot/agents/coder.yaml` is installed atomically, loads with zero errors, preserves `tools: []` (zero offered tools) and `mcps: []` (zero offered MCPs) on reload, and `$coder <prompt>` executes immediately with no daemon restart

#### Scenario: Legacy Markdown agent migrates without losing bytes

- **WHEN** bootstrap runs on an existing home containing `~/.zbot/agents/custom.md`
- **THEN** `~/.zbot/agents/custom.yaml` is created atomically, the original `custom.md` is archived under `~/.zbot/data/legacy-agents/`, and `custom` loads cleanly from `.yaml`

#### Scenario: Leftover Markdown file surfaces as loud LoadError

- **WHEN** an operator drops `~/.zbot/agents/stray.md` directly into an already-bootstrapped home
- **THEN** `GET /api/agents` omits `stray` from `agents` and reports `stray.md` in `load_errors` with `kind: "agent"`

### Requirement: Honest runtime-enforced write surface and strict validation

`AgentCreate` (`POST /api/agents`) and `AgentUpdate` (`PATCH /api/agents/{name}`) SHALL expose only fields enforced by `einohand` at runtime:
- Identity & metadata: `name` (create only; immutable after creation, `^[a-z][a-z0-9-]{0,63}$`, ASCII lowercase letter first so `$<name>` never collides with currency/numbers, not reserved Windows name, not system agent), `display_name`, `description` (non-empty enables delegation eligibility), `system_prompt` (≤ 262,144 bytes).
- Workspace (mutually exclusive): `ward` (non-empty plain non-hidden directory name matching `agent-jk/wards` rules, ≤ 255 bytes, no `/`, `\`, `\x00`, or control chars) or `folder` (absolute or `~/`, resolved with live & dangling symlinks, strictly outside Karta home AND not an ancestor containing Karta home such as `~` or `/`, failing closed on symlink/stat errors or non-directory targets). `agent-jk/wardtools/shell.go` SHALL also re-check containment against the daemon home BEFORE `os.MkdirAll` (documented as a workspace boundary, not a kernel OS sandbox).
- Root & child workflow controls: `model` (root fallback pin), `prompt_kind` (`^[a-z][a-z0-9_]*$`, root), `tools` (`nil` = all eligible capabilities; `[]` = zero capabilities), `mcps` (`nil` = all MCP servers; `[]` = zero MCP servers), `skills` (`bool`, default true), `memory_recall` (`bool`, default true, root), `memory_recall_limit` (0..64, root), `compaction` (`"" | "default" | "none" | "clear" | "input-guard"`), `max_steps` (0..96; initial root budget, lower bound for child), `max_parallel` (0..16, clamped to `min(daemon_cap, agent_max_parallel)`), `allowed_subagents` (root delegation allowlist).

Dead legacy `eino` fields (`prompt`, `require_tool_use`, `required_tool_groups`, `max_output_tokens`, `reasoning_effort`, per-agent `max_depth`) SHALL NOT be writable through `POST` or `PATCH`, and `PATCH` SHALL preserve any legacy keys already present on disk. `POST` and `PATCH` SHALL cap raw HTTP request bodies at 512 KiB and reject trailing JSON tokens.

#### Scenario: Empty tools and empty mcps stay closed after reload

- **WHEN** an agent is created with `tools: []` and `mcps: []`
- **THEN** `~/.zbot/agents/<name>.yaml` persists explicit `tools: []` and `mcps: []`, and after a cold registry reload the agent's runtime inventory receives zero tools and zero MCP servers

#### Scenario: Home ancestor folder rejected

- **WHEN** `POST /api/agents` supplies `folder: "~"` or `folder: "/"` or a symlink pointing inside `~/.zbot`
- **THEN** the daemon rejects the request with `400 invalid_manifest` and writes no file

#### Scenario: `max_parallel` clamps to daemon ceiling

- **WHEN** an agent sets `max_parallel: 10` while `config.yaml` sets `delegation.max_parallel_children: 4`
- **THEN** the run's delegator enforces a concurrency limit of 4, never 10

### Requirement: Immediate CRUD, immutable names, and conflict safety

All agent mutations SHALL serialize under `reloadMu` and publish through `reloadKindLocked(KindAgent)` before returning the HTTP response.
- `POST /api/agents`: installs `<name>.yaml` via `noclobber.InstallNoClobber`, rejecting duplicates (in snapshot or on disk) with `409 duplicate_name` and capacity past `agentCapacity = 256` with `409 agent_limit`.
- `GET /api/agents/{name}`: returns `200 OK` (`AgentDetail`) without mutating disk, or `404 not_found`.
- `PATCH /api/agents/{name}`: immutable `name`, full-replace (PUT-over-PATCH matching `updateSkill`/`updateMcp`) of writable fields at `cur.Path` via `noclobber.ReplaceFile`, preserving legacy read-only fields, refusing system agents with `409 system_agent` and ambiguous duplicate-name declarations with `409 duplicate_name`.
- `DELETE /api/agents/{name}`: removes `cur.Path`, refuses system agents with `409 system_agent` and ambiguous duplicate-name declarations with `409 duplicate_name`, and returns `204 No Content`. In-flight runs complete under their pinned `AgentSpec` snapshot; subsequent `$<name>` / delegation admissions refuse immediately.

#### Scenario: Create, detail, update, and delete lifecycle

- **WHEN** a client executes `POST /api/agents` → `GET /api/agents/{name}` → `PATCH /api/agents/{name}` → `DELETE /api/agents/{name}`
- **THEN** responses are `201`, `200`, `200`, `204`, each reflected immediately in `GET /api/agents` and `$<name>` resolution with zero restart

#### Scenario: Ambiguous duplicate declaration refused on update and delete

- **WHEN** two hand-edited YAML files both declare `name: dup`
- **THEN** `PATCH /api/agents/dup` and `DELETE /api/agents/dup` fail with `409 duplicate_name` naming the conflicting files rather than silently exposing a shadowed definition

#### Scenario: System agent mutation refused with 409

- **WHEN** a client calls `PATCH` or `DELETE` on a system agent name
- **THEN** the daemon returns `409 system_agent` and leaves disk untouched
