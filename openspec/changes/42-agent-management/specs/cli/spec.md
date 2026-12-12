# cli Delta Specification

## ADDED Requirements

### Requirement: Agent management CLI commands

`zbot agents` SHALL provide contract-only management subcommands alongside `zbot agents list`, using only the generated `apiclient` (`rule 5.5b`, zero `registry` imports):
- `zbot agents show <name>` — calls `GET /api/agents/{name}` and prints metadata plus the `system_prompt` body.
- `zbot agents create <name>` — calls `POST /api/agents` with flags for `--display-name`, `--description`, `--ward`, `--folder`, `--model`, `--prompt`, `--prompt-file`, `--prompt-kind`, `--max-steps`, `--max-parallel`, `--tools` / `--no-tools`, `--mcps` / `--no-mcps`, `--allowed-subagents`, `--compaction`, `--no-memory-recall`, `--memory-recall-limit`, `--no-skills`; `--prompt` and `--prompt-file` are mutually exclusive.
- `zbot agents update <name>` — fetches current `AgentDetail` via `GET /api/agents/{name}`, applies only the flags explicitly set by the user (including `--clear-ward`, `--clear-folder`, `--clear-model`, `--clear-prompt-kind`, `--all-tools`, `--no-tools`, `--all-mcps`, `--no-mcps`), and submits full-replace `PATCH /api/agents/{name}` so untouched fields are never wiped.
- `zbot agents delete <name>` — calls `DELETE /api/agents/{name}` and confirms removal.

#### Scenario: Full CLI agent lifecycle against real daemon

- **WHEN** an operator runs `zbot agents create` → `zbot agents show` → `zbot send "$<name> ..."` → `zbot agents update` → `zbot agents delete`
- **THEN** each command succeeds (exit 0) using only the generated API client, the update preserves untouched fields, and the deleted agent is immediately refused on subsequent sends

#### Scenario: CLI remains contract-only

- **WHEN** `task gates` runs after adding the agent CLI commands
- **THEN** rule 5.5b passes with zero imports in `agent-jk/cmd/zbot` outside `zbot/daemon/apiclient` and `zbot/agent-jk/cmd/zbot`
