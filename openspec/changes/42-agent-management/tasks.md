# Tasks

## 1. Contract-First API & Codegen

- [x] 1.1 Update `contracts/openapi.yaml` with `RegistryLoadError.kind` += `"agent"`, `AgentList` (`maxItems: 256`, optional `load_errors`), `AgentCreate`/`AgentUpdate`/`AgentDetail` (runtime-enforced fields only, `additionalProperties: false`, zero `any`), `POST /api/agents`, `GET /api/agents/{name}`, `PATCH /api/agents/{name}` (immutable name, full-replace), and `DELETE /api/agents/{name}` (`204`/`404`/`409`); run `CONTRACT_CHANGE=1 task codegen` and verify Redocly passes with zero errors and generated clients compile.

## 2. Single-Format YAML, Shared `noclobber`, & Legacy Migration

- [x] 2.1 Move atomic `InstallNoClobber` and `ReplaceFile` (+ `ErrExists`) into `engines/einohand/lib/noclobber` with unit tests, and update `engines/einohand/lib/registry/mutate_files.go` to delegate to it; verify `cd engines/einohand && CGO_ENABLED=1 GOWORK=off go test -race ./lib/noclobber/ ./lib/registry/`.
- [x] 2.2 Convert the 6 seeded agents in `engines/einohand/lib/config/seedassets/agents/` to `*.example.yaml`, retire `agents_v1`/`agents_v2` `.md` seed upgrades, and implement crash-restartable `migrateLegacyAgents` (`engines/einohand/lib/config/agent_migrate.go`) archiving converted `.md`/`.yml` originals into `~/.zbot/data/legacy-agents/`; update `config` seed tests and add migration + crash-recovery + conflict tests, verifying `cd engines/einohand && CGO_ENABLED=1 GOWORK=off go test -race ./lib/config/`.

## 3. Registry Agent Write Path & Validation (`engines/einohand/lib/registry`)

- [x] 3.1 Switch `loadAgents` in `engines/einohand/lib/registry/agents.go` to `.yaml` only (strict `KnownFields(true)`, trailing-doc rejection, 512 KiB file cap, `agentCapacity = 256`, loud `LoadError` for leftover `.md`/`.yml`, track `Snapshot.AgentConflicts`), harden `resolveAgentFolder` (fail closed on missing `homeDir`, reject `~/.zbot` ancestors `~`/`/`, fail closed on symlink errors and non-directories), and add `validateAgentSpec` + `validManagedAgentName` + `validWardName` + `ErrProtected`; verify `go test -race ./lib/registry/`.
- [x] 3.2 Implement `CreateAgent`, `UpdateAgent` (immutable name, full-replace, preserves legacy read-only keys, refuses system/conflicting agents with `ErrProtected`/`ErrDuplicateName`), `DeleteAgent`, and `agentFileSpec` (`Tools *[]string`, `MCPs *[]string`) in `engines/einohand/lib/registry/mutate_agent.go`; update `engines/einohand/lib/registry/AGENTS.md` and add `mutate_agent_test.go` covering round-trip `tools: []` & `mcps: []`, ancestor/symlink rejection, conflicts, capacity 256, and concurrent reload races; verify `cd engines/einohand && CGO_ENABLED=1 GOWORK=off go test -race ./lib/...`.

## 4. Engine Runtime Fidelity & WardTools Pre-MkdirAll Guard

- [x] 4.1 Fix runtime alignment in `engines/einohand/`: clamp `max_parallel` to daemon ceiling (16) in `delegation.go`, honor `spec.MCPs != nil` (`mcps: []` = zero MCPs) in `goal_engine.go`/`delegation_child.go`/`run_prepare.go`, pin ONE `AgentSpec` across `prepareRoot` → `resolve` → `drive`, strip dead `Delegation depth` line from `agents/verbs.go`, and retire false `reasoning_effort` warning in `daemon/boot/analyst.go`; verify `cd engines/einohand && CGO_ENABLED=1 GOWORK=off go test -race ./...`.
- [x] 4.2 Wire `SetHomeDir(home)` onto `wardtools.Host` in `agent-jk/wards_provider.go` and validate agent `folder` containment in `agent-jk/wardtools/shell.go` BEFORE and AFTER `os.MkdirAll` (failing closed when `homeDir == ""` or target resolves inside/ancestor-of `homeDir`); add tests in `agent-jk/wardtools/folder_test.go` and verify `cd agent-jk && CGO_ENABLED=1 GOWORK=off go test -race ./wardtools/...`.

## 5. Daemon HTTP Handlers (`daemon/server`)

- [x] 5.1 Implement `ListAgents` (with `load_errors`, capped at 256), `CreateAgent`, `GetAgent`, `UpdateAgent`, and `DeleteAgent` in `daemon/server/agent_handlers.go` (512 KiB `http.MaxBytesReader` + trailing-JSON rejection, server-side path validation), update `loadErrorsView` and `writeRegistryError` (`KindAgent` → `agent_limit`, `ErrProtected` → `409 system_agent`) in `daemon/server/registry_handlers.go`, and add `daemon/server/agent_handlers_test.go`; verify `cd daemon && CGO_ENABLED=1 GOWORK=off go test -race ./server/`.

## 6. Contract-Only CLI & Backend Conformance

- [x] 6.1 Extend `API` in `agent-jk/cmd/zbot/api.go` with `GetAgent`, `CreateAgent`, `UpdateAgent`, `DeleteAgent` (using generated `apiclient` only) and add `zbot agents show`, `create`, `update` (GET → merge flags → PATCH), and `delete` in `agent-jk/cmd/zbot/agents_cmd.go` (keeping all files ≤500 LOC and rule 5.5b intact) with unit tests in `agents_cmd_test.go`; verify `cd agent-jk && CGO_ENABLED=1 GOWORK=off go test -race ./cmd/zbot/...`.
- [x] 6.2 Add `agents.crud` (`DaemonOnly: true`) and `agents.dollar-lifecycle` (`DaemonOnly: true, ProductOnly: true`) in `daemon/apiconformance/` plus a CLI agent CRUD conformance test in `agent-jk/cmd/zbot/conformance_test.go`; verify `CONTRACT_CHANGE=1 task test:conformance test:conformance:product test:cli`.

## 7. Review and hardening

- [ ] 7.1 Run the read-only `zbot-reviewer` subagent over the entire `42-agent-management` diff against all constitution boundaries (Eino-free `lib/`, CLI rule 5.5b, contract-first rule 5.3, Rule 1 folder containment, LOC/hygiene gates) and fix every P0/P1 finding (and fix or document P2s).
- [ ] 7.2 Re-run `CONTRACT_CHANGE=1 task verify:backend` (which `task verify` delegates to) + real-binary CLI smoke test (`zbot agents create|show|update|list|delete` + `$<agent>` run) and confirm 100% green after the final edit.
