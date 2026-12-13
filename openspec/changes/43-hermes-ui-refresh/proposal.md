# Proposal

## Why

Karta's backend on `zbot-nirvana` now runs one clean engine (`einohand`), single-format `.yaml` agent definitions (`~/.zbot/agents/<name>.yaml`) with full `/api/agents*` CRUD (`42-agent-management`), per-agent wards or local folders sharing common Alaya memory, and `$<agent>` dispatch — while `agent-jk/ui/` still reflects older Open WebUI styling, read-only `Settings → Agents` showing `.md` examples, dead `retrySynthesis` UI (the backend permanently returns `503`), and three infinite live animations violating WCAG 2.2.2. Refreshing the existing Svelte 5 UI with a **council-vetted Hermes Desktop 1.0 + Discord + Slack synthesis** (local-first, zero sign-in) in three strict incremental stages — **Stage 1: UI Styles → Stage 2: Generic / Quick Chat → Stage 3: Agents Hub & Agent Chats** — upgrades visual craft and agent workflows without rewriting the shell or touching backend contracts.

## What Changes

Delivered in three strictly bounded, independently green frontend stages inside `agent-jk/ui/` (Svelte 5 runes only, FSD `app → features → entities → shared`, generated `schema.d.ts` client only, zero new npm dependencies, zero backend changes):

1. **Stage 1 — UI Styles & Shell Foundation (Strictly Visual & A11y — No New Routes):**
   - Measure fresh baseline (`pnpm install --frozen-lockfile`, `pnpm check`, `pnpm test:unit`, `pnpm build`, `scripts/ui-budget.sh sizes`).
   - Preserve Karta's **single resizable left surface** (expanded 200–480px ↔ 48px icon rail ↔ hidden; single mobile drawer ≥375px — rejecting Discord's permanent two-column rail to protect `layout-rules.ts` 360px center floor, `rail-peek`, and `UiPreferences`).
   - Evolve Karta's three-tier OKLCH token registry (`shared/styles/themes.ts` + `tokens.css` Graphite fallback, zero literal colours, explicitly tested in `palette.test.ts` for WCAG 2.2 AA and 7:1 High Contrast) toward Hermes Desktop 1.0's calm editorial palette + Discord's crisp left-edge active cue & section rhythm, while deduplicating duplicated component CSS into narrow shared primitives in `base.css`.
   - Fix all three existing WCAG 2.2.2 infinite animations (`Chat.svelte` `.pulse`, `LiveNarration.svelte` `.dot`, `ContextMeter.svelte` indeterminate bar) into static accessible status markers.

2. **Stage 2 — Generic / Quick Chat:**
   - Remove retired `retrySynthesis` UI/state/client code and its 3 mock-only Playwright tests (`run-legibility.spec.ts`) — reclaiming JS/CSS budget while keeping `DelegationHandoff.svelte` intact for historical replay compatibility.
   - Add typed `/api/agents*` and `cancelSession` wrappers in `shared/api/client.ts` (preserving `listAgents()` compatibility) and a shared runes agent store in `entities/agent/agents.svelte.ts`.
   - Polish `Chat.svelte`, `WorkSteps.svelte`, `LiveNarration.svelte`, and `ContextPanel.svelte` with Slack's grouped turn rhythm (sender + timestamp), compact single-row tool activity summaries expanding in Work (no duplicate JSON walls), copyable code blocks via a post-DOMPurify Svelte action (preserving `FORBID_TAGS: ['button']`), and an accessible ARIA combobox/listbox **`$` agent command autocomplete** (lifting `.composer-region` overflow clipping).
   - For `$<agent>` runs in Quick Chat: keep idle `EventSource === 0`, lazily attach the Timeline SSE only while active (handling fresh-home initial 404 cleanly and detaching in `finally`), show static `Running $<agent>…` + live Work steps + Stop/Cancel, default `model` to `agent.model` when pinned (unless overridden), and reconcile from transcript on transport drop instead of blindly re-POSTing.

3. **Stage 3 — Agents Hub & Agent Chats:**
   - Add a dedicated **`features/agents/`** FSD feature mounted at top-level `/agents` in `App.svelte` and `Sidebar.svelte` (expanded + collapsed rail with tooltip, suppressing header ModelPicker/ContextPanel like `/memory`): Hermes-inspired agent directory showing `$<name>`, workspace pills (`folder:` / `ward:`), model pin, step budget, tools/MCP summary, visible `load_errors` banner, and full Create / Configure (immutable `name`, honest runtime-enforced fields only, tri-state `tools` & `mcps`) / confirmed Delete workflows over `42-agent-management`.
   - Add a collapsible **Agents** roster section beneath Quick Chat in `Sidebar.svelte`: clicking an agent opens an explicit new session targeting that agent (with an agent context header `$<name>` / configured workspace pill / shared Alaya memory indicator / Configure shortcut, dispatching with `$<name>` / explicit agent — without fragile `Agent: $<name>` title matching; durable cross-restart canonical single-Bot-Chat identity is explicitly deferred to an optional follow-up contract change).
   - Replace `Settings → Agents` with a clean pointer opening `/agents` via an App callback (zero cross-feature imports).

## Capabilities

### New Capabilities
- `agent-hub-ui`: Top-level Hermes-inspired Agents Hub (`/agents`) and sidebar Agents launcher in `agent-jk/ui/` — listing YAML agents + `load_errors`, creating/editing/deleting agents via `/api/agents*`, and starting agent-targeted chats cleanly without fragile title heuristics.

### Modified Capabilities
- `desktop-shell`: Evolve the shell visual language to a Hermes Desktop 1.0 + Discord + Slack synthesis over Karta's single resizable left panel and three-tier OKLCH token registry, fix WCAG 2.2.2 static live indicators, and add `/agents` as a top-level navigation destination (Stage 3).
- `simple-chat`: Enhance Generic / Quick Chat with grouped turn rhythm, copyable code blocks, `$<agent>` ARIA autocomplete + lazy live Timeline activity + `cancelSession`, and removal of retired `retrySynthesis` UI.

## Impact

- **Frontend (`agent-jk/ui/`):** `src/shared/styles/{themes.ts,tokens.css,base.css}`, `src/shared/api/client.ts`, `src/entities/agent/agents.svelte.ts`, `src/app/{App.svelte,Sidebar.svelte,ContextPanel.svelte}`, `src/features/chat-stream/`, new `src/features/agents/`, `src/features/settings/Agents.svelte`, unit tests (`tests/unit/`), and Playwright specs (`tests/*.spec.ts`).
- **Backend (`contracts/openapi.yaml`, `daemon/`, `engines/`):** **Zero backend changes** — consumes the shipped `42-agent-management` and `zbot-nirvana` contracts.
- **Verification:** `task check:frontend` (incl. `scripts/ui-budget.sh sizes`), `pnpm test` (unit + Playwright + axe + zero page errors), `task build:agent-jk` (`-tags embedui`), and `task test:desktop` (WebKitGTK parity).
