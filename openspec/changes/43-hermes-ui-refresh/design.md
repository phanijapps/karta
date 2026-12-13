# Design

## Context

This design synthesizes the 3-advisor UX Council (`sol`, `terra`, `glm`; Pass 1 `1ba9e593` + Pass 2 `7ae9f69b`) over **Hermes Desktop 1.0 + Discord + Slack** inside Karta's existing Svelte 5 + Vite 8 + Tailwind v4 SPA (`agent-jk/ui/`), respecting FSD (`app → features → entities → shared`), three-tier OKLCH tokens, zero literal colours, WCAG 2.2 AA / 7:1 HC / WCAG 2.2.2 static indicators, WebKitGTK parity, zero browser storage (`ui.yaml`), and zero backend changes (`42-agent-management` endpoints already live).

## UX Synthesis: Keep vs. Reject

| Source | KEEP | REJECT |
|---|---|---|
| **Hermes Desktop 1.0** | Calm editorial centered canvas (`68ch`, `~1.6` line-height), top-level `/agents` Hub (directory + Create/Configure/Delete), clear workspace (`folder:`/`ward:`) & shared-memory indicators, local-first calm. | Sign-in/cloud machines, remote Bot Screen, literal palettes, unbudgeted CSS bloat. |
| **Discord** | Crisp left-edge active stripe (already in `Sidebar.svelte:400`), structured collapsible sidebar sections (`Chat`, `Agents`, `Ward Bots`, `Research`), compact bottom utility strip, instant `$` command autocomplete popover. | **Permanent two-column left rail** (breaks `layout-rules.ts` 360px center floor at 1280px, `rail-peek`, and `UiPreferences`), unread-count noise, social presence, pulsing dots. |
| **Slack** | Grouped consecutive same-sender turns (avatar/initials + name + timestamp), single compact inline activity summary + inspect-on-demand right Work/Context panel (no duplicate tool logs), rounded floating composer with consequential context chips. | Stacked multi-pane thread drawers, remote `<img>` avatars (`render.ts` forbids `img`), hardcoded avatar colours. |

## Goals / Non-Goals

**Goals:**
- Strict 3-stage separation: **Stage 1 (Styles & A11y only)** → **Stage 2 (Generic / Quick Chat)** → **Stage 3 (Agents Hub & Agent Chats)**.
- Zero new npm dependencies; fresh measured baseline (`pnpm build && scripts/ui-budget.sh sizes`) in Stage 1.1; CSS deduplication + dead `retrySynthesis` removal to protect the 480 kB JS / 116 kB CSS ceilings (any threshold adjustment requires measured proof and explicit owner approval, never an env override).
- Honest agent session semantics: no fragile `Agent: $<name>` title-matching heuristic.

**Non-Goals:**
- No backend / `contracts/openapi.yaml` changes (durable single-Bot-Chat session binding via `sessions.agent` is an explicit future owner decision, not faked via title heuristics).
- No removal of `DelegationHandoff.svelte` (actively mounted in `ContextPanel.svelte:435` and tested for historical replay in `delegation-tools.spec.ts`).

## Decisions

### D1 — Stage 1: Visual Tokens, CSS Deduplication & WCAG 2.2.2 Static Indicators (Strictly Visual)
- Keep Karta's existing **single resizable left surface** (`layout-rules.ts`: 48px rail / 200–480px expanded / hidden; single mobile drawer ≥375px; `⌘B`/`⌘J`; `WardPeek`). Do NOT add `/agents` route in Stage 1 (avoid shipping a dead destination).
- Extend `shared/styles/themes.ts` (`resolved()`) and `tokens.css` (both light and dark Graphite fallback blocks kept 1:1 with `tokens-fallback.test.ts`) with minimal, verified roles:
  - `--ds-color-surface-raised` (popovers/composer/elevated cards),
  - `--ds-color-border-subtle` (quiet hairline dividers),
  - `--ds-color-agent-badge` / `--ds-color-agent-badge-text` (high-contrast pill role derived from theme accent/ink; High Contrast 7:1).
  - Typography tokens: `--ds-font-mono`, `--ds-font-caption: 0.75rem`, `--ds-line-chat: 1.65`, `--ds-measure-chat: 68ch`.
- Explicitly add every new role pair (against background, sidebar, and surface across all 5 themes × 2 schemes) to `tests/unit/palette.test.ts`.
- Deduplicate repeated button/card/pill/section-label styles into narrow opt-in classes in `base.css` (keeping `.settings-content` selectors intact so Settings never regresses).
- Eliminate ALL THREE infinite animations violating WCAG 2.2.2: `Chat.svelte:800` (`.pulse`), `LiveNarration.svelte:70` (`.dot`), and `ContextMeter.svelte:122` (indeterminate bar) — replacing them with crisp static accessible status markers.

### D2 — Stage 2: Generic / Quick Chat, `$<agent>` Autocomplete & Honest Live Activity
- **Prune retired `retrySynthesis`:** Remove `retrySynthesis` from `shared/api/client.ts`, `Chat.svelte`, and `session.svelte.ts`, plus the 3 mock-only tests in `run-legibility.spec.ts:696-769` (`daemon/server/synthesis.go` permanently returns `503`). Keep `DelegationHandoff.svelte` intact for historical replay.
- **API client additions (`shared/api/client.ts`):** Add `cancelSession(sessionId)` (already in `schema.d.ts:1176`), `listAgentsWithErrors()` (preserving existing `listAgents(): Promise<AgentEntry[]>` signature for compat), `getAgent(name)`, `createAgent(body)`, `updateAgent(name, body)`, and `deleteAgent(name)`.
- **Shared agent store (`src/entities/agent/agents.svelte.ts`):** Runes store (`agents`, `loadErrors`, `loaded`, `refresh`, `byName`) shared by `Sidebar`, `Chat` (`$` autocomplete), and Stage 3 `features/agents/` (strictly downward FSD imports).
- **`$<agent>` ARIA combobox/listbox (`src/features/chat-stream/dollar-autocomplete.ts` + unit tests):**
  - Triggers on leading `$[a-zA-Z0-9_-]*` before whitespace; intercepts `ArrowDown`/`ArrowUp`/`Enter`/`Tab`/`Escape` before `send()`; uses `aria-activedescendant` and keeps textarea focus.
  - Lift `overflow: hidden` on `.composer-region` (`Chat.svelte:895`) so the popover renders cleanly above the composer.
- **Honest live `$<agent>` UX & model selection:**
  - Plain Quick Chat keeps streaming `chat_delta` tokens and idle `EventSource === 0` (`workspace-panels.spec.ts:276`).
  - During an active `$<agent>` send in Quick Chat: lazily attach `timeline` SSE for the duration of the send (tolerating/retrying initial 404 on a fresh home; detaching in `finally`), render static `Running $<agent>…` + live steps in `LiveNarration` / `Work`, expose Stop/Cancel (`cancelSession`), default the request `model` to `agent.model` when pinned (with explicit override indicator, never silently altering the user's global model selection UI), and reconcile from transcript on transport failure instead of blindly re-POSTing.
- **Editorial transcript & copyable code:** Group consecutive same-sender turns with one sender/timestamp header, keep inline activity to a single compact summary row expanding in Work, and attach one-click Copy buttons to `<pre>` code blocks via a post-DOMPurify Svelte action (`use:codeCopy`) keeping `FORBID_TAGS: ['button']` in `shared/markdown/render.ts`.

### D3 — Stage 3: Agents Hub (`/agents`) & Honest Agent Chats
- **New FSD feature `src/features/agents/`:**
  - `agent-form-rules.ts` (unit-tested in `tests/unit/`): builds `AgentCreate`/`AgentUpdate`, maps tri-state `tools` & `mcps` (`all` → `undefined`, `none` → `[]`, `custom` → string list), enforces `ward` vs `folder` mutual exclusion.
  - `AgentsHub.svelte` + `AgentForm.svelte`: mounted at `/agents` (suppressing header ModelPicker, Clear/Delete, and right ContextPanel like `/memory`), showing agent cards + `load_errors` banner + Create / Configure (read-only `name`, full-replace `PATCH`, inline typed errors for `invalid_name`, `invalid_manifest`, `duplicate_name`, `system_agent`, `agent_limit`) + confirmed Delete `<dialog class="confirm-card">` (with WebKitGTK `align-content: start`).
  - `Settings → Agents` (`features/settings/Agents.svelte`) becomes a clean pointer calling an App `onopenAgents` callback (no duplicate form, zero cross-feature import).
- **Sidebar Agents roster & launching Agent Chats (no fragile title heuristics):**
  - Add a collapsible **Agents** section beneath Quick Chat in `Sidebar.svelte`.
  - Clicking an agent in the sidebar (or **Start Chat** in `/agents`) starts a fresh session (`POST /api/sessions`) with an in-memory agent scope (`activeAgent`), displaying an honest context header (`$<name>` · configured `folder:` or `ward:` · `Shared Memory` · `Configure`) and dispatching sends explicitly under `$<name>` (via `POST /api/chat/send` or `POST /api/goals` so daemon ward/agent-pin routing applies cleanly). No fragile `Agent: $<name>` title matching across restarts; if durable canonical per-agent Bot Chats are wanted later, a separate contract-first `sessions.agent` change adds real backend identity cleanly.

## Risks / Trade-offs

- **Tight bundle margin (`480 kB JS / 116 kB CSS`):** Measured after Stage 1.1 and every stage; CSS deduplication + dead `retrySynthesis` removal run first; any ceiling revision requires explicit owner approval + dated measurements.
- **No durable single-Bot-Chat rehydration in Stage 3 (zero-backend-change scope):** Deliberately honest — avoids ward-bound session relocation bugs and duplicate-title collisions until an optional follow-up `sessions.agent` contract change is approved.
- **Existing Playwright suite (~30 specs):** Run full `pnpm test` + `task test:desktop` after each relevant stage to catch selector, focus, or WebKitGTK confirm-card regressions immediately.
