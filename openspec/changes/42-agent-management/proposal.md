# Proposal

## Why

Karta runs declarative agent definitions from `~/.zbot/agents/` directly on `einohand` via `$<agent>` commands, each owning its own ward or local folder while sharing common Alaya memory — yet `/api/agents` is still read-only (`GET /api/agents`), and `~/.zbot/agents/` still carries two competing file formats (`.md` frontmatter and `.yaml`) plus six legacy `eino`-era fields that `einohand` no longer enforces. Standardizing on **one canonical format (`.yaml`)** and exposing honest, contract-first Agent CRUD unlocks full agent management from the `zbot` CLI and the upcoming Hermes-style desktop UI with zero dual-format ambiguity or lying API knobs.

## What Changes

- **Single canonical format — `.yaml` only (`~/.zbot/agents/<name>.yaml`):**
  - Agents are stored as strict YAML documents using `system_prompt: |` block scalars (`gopkg.in/yaml.v3`, uniform with `config.yaml`, `mcps/*.yaml`, `hooks/*.yaml`, `schedules/*.yaml`, `prompts/kinds/*.yaml`, and `ui.yaml`).
  - Convert the 6 seeded agent examples in `engines/einohand/lib/config/seedassets/agents/` to `*.example.yaml` (removing dead `eino`-only keys) and retire legacy `agents_v1`/`agents_v2` `.md` seed upgrades.
  - Add a crash-restartable one-time bootstrap migrator (`migrateLegacyAgents`) that converts existing `~/.zbot/agents/*.md` / `*.yml` / uppercase `*.YAML` files into `<stem>.yaml` via shared `noclobber.InstallNoClobber`, archiving converted originals outside `agents/` under `~/.zbot/data/legacy-agents/` (never deleting user bytes; leaving conflicts/broken files intact).
  - `loadAgents` loads `.yaml` only, caps at `agentCapacity = 256` and `512 KiB` per file, rejects trailing YAML documents and duplicate/unknown keys, and reports any leftover `.md`/`.yml` file as a loud `LoadError`.
- **Contract-first Agent Management API (`contracts/openapi.yaml` + codegen):**
  - Add `"agent"` to `RegistryLoadError.kind`, cap `AgentList.agents` at `maxItems: 256`, and add optional `load_errors` (`maxItems: 64`) on `AgentList`.
  - Add `POST /api/agents` (`createAgent`, `201 Created`), `GET /api/agents/{name}` (`getAgent`, `200 OK`), `PATCH /api/agents/{name}` (`updateAgent`, `200 OK`, full-replace PUT-over-PATCH matching `updateSkill`/`updateMcp`, immutable `name`), and `DELETE /api/agents/{name}` (`deleteAgent`, `204 No Content`, `409` on system/ambiguous agents).
  - Expose **only runtime-enforced fields** on `AgentCreate`/`AgentUpdate` (`display_name`, `description`, `system_prompt`, `model`, `ward`, `folder`, `prompt_kind`, `tools`, `mcps`, `skills`, `memory_recall`, `memory_recall_limit`, `compaction`, `max_steps`, `max_parallel` 0..16, `allowed_subagents`), excluding dead `eino`-era fields while preserving any legacy keys already on disk during updates.
- **Registry write path & engine/workspace hardening:**
  - Move atomic `InstallNoClobber` / `ReplaceFile` into `engines/einohand/lib/noclobber` for shared use by `config` and `registry`.
  - Implement `CreateAgent`, `UpdateAgent`, and `DeleteAgent` in `engines/einohand/lib/registry/mutate_agent.go` using a dedicated `agentFileSpec` with `*[]string` pointers for `tools` and `mcps` (preserving `nil` = all vs `[]` = none across YAML reload!).
  - Harden `resolveAgentFolder` (reject both `insideDir(home, target)` and `insideDir(target, home)`, fail closed on missing `homeDir`/symlink errors/non-directories) and wire `SetHomeDir` into `agent-jk/wardtools/shell.go` before `os.MkdirAll`.
  - Fix `engines/einohand/` runtime fidelity: clamp `max_parallel` to daemon ceiling (16), enforce `mcps: []` = zero MCPs, pin ONE resolved `AgentSpec` across `prepareRoot` → `resolve` → `drive`, and remove false `Delegation depth` output / effort warnings.
- **Contract-only CLI & Backend Conformance:**
  - Add `zbot agents create`, `zbot agents show`, `zbot agents update` (GET → apply flags → PATCH), and `zbot agents delete` over generated `apiclient` (rule 5.5b).
  - Add `agents.crud` (`DaemonOnly: true`) and `agents.dollar-lifecycle` (`DaemonOnly: true, ProductOnly: true`) backend conformance scenarios plus CLI conformance coverage without breaking UI manifest tests.

## Capabilities

### New Capabilities
- `agent-management`: Single-format (`.yaml`) daemon-managed CRUD lifecycle for declarative agent definitions under `~/.zbot/agents/` with honest runtime-enforced schemas, tri-state `tools`/`mcps` serialization, crash-restartable legacy `.md` migration, Rule 1 folder containment, and per-file `load_errors`.

### Modified Capabilities
- `cli`: Add contract-only `zbot agents create`, `zbot agents show`, `zbot agents update`, and `zbot agents delete` commands backed by the generated API client.

## Impact

- **Contracts & Codegen:** `contracts/openapi.yaml` + regenerated `apigen`, `apiclient`, `schema.d.ts`.
- **Engine & Libraries:** `engines/einohand/lib/{noclobber,config,registry}/`, `engines/einohand/{goal_engine.go,run_prepare.go,delegation.go,delegation_child.go,agents/verbs.go}`.
- **Daemon & Product:** `daemon/server/{agent_handlers.go,registry_handlers.go,providers_handlers.go}`, `daemon/boot/analyst.go`, `daemon/apiconformance/`, `agent-jk/{wards_provider.go,wardtools/,cmd/zbot/}`.
- **UI/Desktop:** No UI feature edits (schema regenerates cleanly; verified via `CONTRACT_CHANGE=1 task verify:backend`).
