# Design

## Context

Following the hostile 3-advisor council review (`sol`, `terra`, `glm`), `42-agent-management` standardizes `~/.zbot/agents/` onto **one canonical format (`.yaml`)**, trims the write API strictly to runtime-enforced `einohand` knobs, fixes four pre-existing engine/security gaps uncovered during audit, and aligns mutation semantics with pinned `oapi-codegen v2.8.2` and Karta's existing `skill-management` / `mcp-management` architecture.

## Goals / Non-Goals

**Goals:**
- Pure `.yaml` agent storage (`~/.zbot/agents/<name>.yaml`) with `yaml.v3` strict decoding (`KnownFields(true)`, no trailing documents, ≤ 512 KiB).
- Crash-restartable one-time bootstrap migration of legacy `.md`/`.yml` agent files to `.yaml` (archiving originals under `~/.zbot/data/legacy-agents/`).
- Honest OpenAPI CRUD (`POST /api/agents`, `GET /api/agents/{name}`, `PATCH /api/agents/{name}`, `DELETE /api/agents/{name}`, `RegistryLoadError.kind += "agent"`, `AgentList.load_errors`).
- Exact preservation of `tools: []` and `mcps: []` vs `nil` across YAML round-trips (`*[]string` in `agentFileSpec`).
- Hardened Rule 1 folder containment (both load-time and pre-`MkdirAll` in `wardtools/shell.go`) and `http.MaxBytesReader` + trailing-JSON rejection in handlers.
- Full CLI lifecycle (`zbot agents list|show|create|update|delete`) and real-daemon conformance (`DaemonOnly`/`ProductOnly` + CLI conformance).

**Non-Goals:**
- No agent rename in v1 (immutable `name`; avoids two-file split-brain).
- No UI / Svelte / Wails forms (deferred to Hermes-style desktop UI refresh).
- No OS kernel sandboxing claim for `bash` (folder containment is a workspace guard, not an OS container).

## Decisions

### D1 — Pure `.yaml` format, `noclobber` shared primitive, and legacy `.md` migration
- Move `InstallNoClobber` and `ReplaceFile` into **`engines/einohand/lib/noclobber/`** so both `config` (bootstrap migrator) and `registry` (`mutate_mcp`, `mutate_skill`, `mutate_agent`) share one atomic implementation without violating package layering (`config` sits below `registry`).
- Convert the 6 embedded seeds in `engines/einohand/lib/config/seedassets/agents/` to `*.example.yaml` (removing dead `eino`-only keys) and retire `agents_v1`/`agents_v2` `.md` upgrade code (removing 2 `panic()` calls from `seedassets.go`).
- Add `migrateLegacyAgents(ctx, paths)` in `engines/einohand/lib/config/agent_migrate.go`:
  - Scans `<home>/agents/` for `.md`, `.yml`, or uppercase `.YAML`/`.YML` files.
  - Parses frontmatter+body (for `.md`) or YAML (for `.yml`/`.YAML`) into canonical `agentYAML` bytes using `yaml.Marshal`.
  - If `<stem>.yaml` does not exist: writes via `noclobber.InstallNoClobber`, then archives the original to `<home>/data/legacy-agents/<filename>` (timestamp-suffixed if archive exists, never overwriting).
  - If `<stem>.yaml` already exists with **byte-identical** contents (interrupted prior run after write, before archive): proceeds directly to archive the source.
  - If `<stem>.yaml` exists with **different** contents (or parse fails): leaves both untouched so `loadAgents` surfaces a loud `LoadError`.
- In `engines/einohand/lib/registry/agents.go`:
  - `loadAgents` loads `.yaml` only (strict `KnownFields(true)`, `dec.Decode(&yaml.Node{}) == io.EOF` trailing-doc check, regular file ≤ 512 KiB, `agentCapacity = 256`).
  - Any leftover `.md` / `.yml` / uppercase `.YAML` emits a clear `LoadError` naming the file.
  - Track duplicate declared agent names in `snap.AgentConflicts map[string][]string` so `PATCH`/`DELETE` refuse ambiguous duplicates with `409 duplicate_name` instead of silently exposing a shadowed file.

### D2 — Honest writable fields & `*[]string` tri-state serialization
- Dedicated `agentFileSpec` struct in `engines/einohand/lib/registry/mutate_agent.go` uses `Tools *[]string` and `MCPs *[]string` (`yaml:"...,omitempty"`): `nil` omits the key (meaning all permitted); non-nil empty `&[]string{}` serializes explicit `tools: []` / `mcps: []` (meaning zero permitted!).
- On `AgentSpec`: add `MCPsSet bool` (or keep `MCPs []string` with `nil` vs non-nil empty slice — identical to `Tools []string`!) and fix `engines/einohand/{goal_engine.go,delegation_child.go,run_prepare.go}` to check `spec.MCPs != nil` (instead of `len(spec.MCPs) > 0`) so `mcps: []` grants **zero** MCP servers!
- Fix `engines/einohand/delegation.go` to clamp `max_parallel` (`min(cfg.MaxChildren, in.req.maxParallel)`) and cap `AgentSpec.MaxParallel` at `16` (matching `config.yaml`).
- Pin ONE `AgentSpec` resolved once per `RunGoal` across `prepareRoot` → `bindRootModel` → `resolve` → `drive`.
- Remove false `Delegation depth` line from `engines/einohand/agents/verbs.go` and retire the dead `reasoning_effort` boot warning in `daemon/boot/analyst.go`.
- `UpdateAgent` preserves the 6 legacy read-only fields (`Prompt`, `RequireToolUse`, `RequiredToolGroups`, `MaxOutputTokens`, `ReasoningEffort`, `MaxDepth`) from `cur` when rewriting disk.

### D3 — PUT-over-PATCH full-replace (oapi-codegen v2.8.2 compatible) & CLI merge
- Because pinned `oapi-codegen v2.8.2` generates plain `*T` with `json:",omitempty"` (unable to distinguish omitted from `null` or serialize `null` in `apiclient`), `PATCH /api/agents/{name}` uses full-replace PUT-over-PATCH semantics matching `updateSkill` and `updateMcp` (with `name` immutable).
- CLI `zbot agents update <name>` fetches current `AgentDetail` via `GET /api/agents/{name}`, applies only flags explicitly passed by the operator (`cmd.Flags().Changed(...)`), and sends the complete `AgentUpdate` payload via `PATCH`.

### D4 — Hardened Rule 1 folder containment & JSON body limits
- `resolveAgentFolder(raw, homeDir)`:
  - Fail closed when `homeDir == ""` and `raw != ""`.
  - Resolve symlinks (including dangling symlinks) on both `homeDir` and `target`; fail closed on any resolution/stat error.
  - Reject BOTH `insideDir(realHome, realTarget)` AND `insideDir(realTarget, realHome)` (blocks `~/.zbot`, `~`, `/`, and any ancestor containing `~/.zbot`).
  - If `target` exists on disk and is not a directory (regular file, FIFO, socket), reject with `invalid_manifest`.
- Wire `SetHomeDir(home)` onto `wardtools.Host` in `agent-jk/wards_provider.go`; in `agent-jk/wardtools/shell.go`, validate `folder` containment against `homeDir` **before** calling `os.MkdirAll` (and re-check after), failing closed when `homeDir == ""`.
- Ward name validation: non-empty, ≤ 255 chars, no `/`, `\`, `\x00`, or ASCII control chars, not `.`/`..`, not leading `.` (preserving existing valid ward names like `"My Ward"` while blocking traversal).
- In `daemon/server/agent_handlers.go`: wrap `r.Body` with `http.MaxBytesReader(w, r.Body, 512<<10)` and reject trailing JSON tokens after the first JSON object.

### D5 — OpenAPI, error matrix & conformance
- `contracts/openapi.yaml`:
  - `RegistryLoadError.kind` enum: `[mcp, skill, agent]`.
  - `AgentList`: `agents` (`maxItems: 256`), optional `load_errors` (`maxItems: 64`).
  - `AgentCreate`, `AgentUpdate`, `AgentDetail` (strict `additionalProperties: false`, zero `any`).
  - `POST /api/agents` (`201`, `400`, `409`), `GET /api/agents/{name}` (`200`, `404`), `PATCH /api/agents/{name}` (`200`, `400`, `404`, `409`), `DELETE /api/agents/{name}` (`204`, `404`, `409`).
- Error mapping in `writeRegistryError`: `ErrInvalidName` → `400 invalid_name`, `ErrInvalidManifest` → `400 invalid_manifest`, `ErrNotFound` → `404 not_found`, `ErrDuplicateName` → `409 duplicate_name`, `ErrProtected` → `409 system_agent`, `ErrCapacity` (`KindAgent`) → `409 agent_limit`, `ErrUnconfigured` → `500 unconfigured`, `ErrIO` → `500 io_error`.
- Conformance:
  - `agents.crud` (`DaemonOnly: true` in `daemon/apiconformance/`) — tests `POST`/`GET`/`PATCH`/`DELETE`/`load_errors`/conflicts against BOTH `zbotd` and `agent-jk` (zero provider/vault dependency).
  - `agents.dollar-lifecycle` (`DaemonOnly: true, ProductOnly: true`) — tests creating a folder-bound agent via API, executing `$<agent>` against a loopback mock model, and deleting it.
  - CLI conformance test in `agent-jk/cmd/zbot/conformance_test.go` driving `zbot agents create|show|update|list|delete` against the real product binary.

## Risks / Trade-offs

- **No rename in v1:** Users rename by creating a new agent and deleting the old one; eliminates split-brain partial-rename failure states completely.
- **Best-effort runtime `folder` recheck:** Revalidating before and after `os.MkdirAll` closes load-to-use drift, but unsandboxed `bash` is still documented as a workspace guard, not an OS container.
- **Existing `seedassets_test.go` / `config_test.go` updates:** Retiring `agents_v1`/`agents_v2` upgrades requires updating the 2 historical seed-upgrade tests to test the new `migrateLegacyAgents` `.md`→`.yaml` migration instead.
