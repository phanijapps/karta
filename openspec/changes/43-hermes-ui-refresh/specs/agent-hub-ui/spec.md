# agent-hub-ui Specification

## Purpose

Hermes Desktop 1.0-inspired local-first Agents Hub (`/agents`) and sidebar Agent Chat launcher in `agent-jk/ui/`, enabling users to create, configure, delete, and launch chats with declarative YAML agent definitions (`~/.zbot/agents/<name>.yaml`) over Karta's generated `/api/agents*` client.

## ADDED Requirements

### Requirement: Agents Hub lists definitions and surfaces per-file load errors

The `/agents` view (`features/agents/`) SHALL load agents and `load_errors` via `GET /api/agents` through `shared/api/client.ts` (zero hand-rolled feature fetch). Each card SHALL display `$<name>`, display name, description, workspace pill (`folder:…` or `ward:…`), optional model pin, step budget, and **Start Chat** / **Configure** / **Delete** actions, while non-empty `load_errors` render in a visible status banner naming each broken file.

#### Scenario: Agents directory shows workspaces and load errors

- **WHEN** the user opens `/agents` on a daemon with `$coder` (`folder: /work/app`), `$researcher` (`ward: markets`), and a broken `stray.md` load error
- **THEN** both agent cards render with their workspace pills and `stray.md` appears in the load-errors notice

### Requirement: Create, edit, and delete agents through the generated API client

The Agents Hub SHALL provide accessible **Create Agent** (`POST /api/agents`), **Configure Agent** (`GET` + full-replace `PATCH /api/agents/{name}` with immutable name), and confirmed **Delete Agent** (`DELETE /api/agents/{name}`, using WebKitGTK-safe `confirm-card` `align-content: start`) workflows exposing only runtime-enforced fields (`ward`/`folder` mutually exclusive, tri-state `tools` & `mcps` all/none/custom, `skills`, shared Alaya `memory_recall`, `compaction`, `max_steps`, `max_parallel`, `allowed_subagents`, monospace `system_prompt`). Typed daemon errors (`invalid_name`, `invalid_manifest`, `duplicate_name`, `system_agent`, `agent_limit`) SHALL render inline without losing user input.

#### Scenario: Create agent then immediately see it in the roster

- **WHEN** the user submits the Create Agent form with `name: coder`, `folder: /tmp/repo`, `tools: none`, and a system prompt
- **THEN** the UI calls `POST /api/agents` with `tools: []`, closes the editor on `201 Created`, and immediately shows `$coder` in both the Agents Hub and the Chats sidebar

#### Scenario: Edit preserves untouched fields and enforces immutable name

- **WHEN** the user opens Configure on `$coder`, edits `description`, and saves
- **THEN** the `name` field is read-only, `PATCH /api/agents/coder` submits the full updated payload preserving untouched fields, and the roster updates immediately

#### Scenario: Delete requires confirmation and removes the agent

- **WHEN** the user triggers Delete on `$coder` and confirms in the accessible alertdialog
- **THEN** `DELETE /api/agents/coder` runs and `$coder` disappears from the Agents Hub and Chats sidebar

### Requirement: Sidebar Agents roster launches explicit agent-scoped chats

The Chats sidebar SHALL show a collapsible **Agents** roster section beneath Quick Chat listing defined agents with their configured workspace hint. Activating an agent (or clicking **Start Chat** in `/agents`) SHALL open a fresh session with an honest agent context header (`$<name>`, configured workspace pill `folder:…` or `ward:…`, shared Alaya memory indicator, effective model notice, and **Configure** link) and dispatch sends explicitly under `$<name>` — without relying on fragile title-matching heuristics across restarts.

#### Scenario: Launch an agent-scoped chat from the sidebar

- **WHEN** the user activates `$coder` in the Chats sidebar and sends `list files`
- **THEN** a fresh session opens with `$coder`'s context header (`folder:…`, shared Alaya memory), sends `$coder list files` to the daemon, streams live tool/Work activity, and displays the reply separately from Quick Chat
