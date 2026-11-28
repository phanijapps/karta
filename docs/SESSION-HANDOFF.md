# Session Handoff — Karta, 2026-11-28 (next: rail-peek, then the desktop/ change)

> Written at the end of the 2026-11-28 session that implemented and
> archived `workspace-panels`, `workspace-themes` AND `ui-preferences`. Everything the next session needs to continue
> cold. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8 = the context budget as
> landed), `docs/architecture/intent-analysis-enhancement-plan.md` (the
> analyst: S1 done, S2–S4 open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change.** Thirteen changes archived since the 11-26
handoff; the three newest are `workspace-panels`, `workspace-themes` and
`ui-preferences`
(`openspec/changes/archive/2026-11-28-{workspace-panels,workspace-themes,ui-preferences}/`
— proposal, design, tasks, findings with the gate rounds, signoff).
`origin/feature/provider-plane-and-model-catalog` is at `6dd7638` + this
session's commits (NOT pushed — the operator pushes).

What this session shipped — **`workspace-panels`** (frontend only, no
contract change):
- **The layout model** — `app/layout-rules.ts` (pure sizing arithmetic,
  11 unit tests under `node --test`) + `app/layout.svelte.ts` (the runes
  store: preferred modes/widths, the transient drawer, the measured
  viewport, the transition table). Left: expanded 200–480 · rail 48 (wards
  only, overlaid running badge, hoverable tooltips) · hidden; right: docked
  280–560 · closed; drawers below 768/1280. Separators
  (`shared/ui/SplitHandle.svelte`, APG splitter) + click-only resize menus
  (`shared/ui/ResizeMenu.svelte`, WCAG 2.5.7). Shortcuts ⌘/Ctrl+B,
  ⇧⌘/Ctrl+Shift+B, ⌘/Ctrl+J (exact chords). Focus recovery to the header
  toggles. A11y debt cleared (static indicators everywhere, APG tabs,
  truthful rail; a pre-existing invisible "Collapse left sidebar" button
  fixed — its `collapse` class was a Tailwind utility).
- **One shared session stream** owned by `entities/session` (Chat and the
  Context panel are views): the timeline bounds its dedupe
  (`shared/sse/recent-ids.ts`), buffers each connection's replay and
  publishes at a quiet boundary (≤ 2 s), and feeds every frame to the
  entity (`onFrame`), which applies terminal analysis decisions ordered by
  event time; the state snapshot is watermarked by its request time less a
  500 ms grace. **One accepted limitation with a contract-first follow-up**
  (signoff §6): the state response does not name its terminal event
  (`SessionState.intent_analysis_event = { id, execution_id, timestamp }`
  would close it). Ten reviewer rounds proved the contract is the place.
- Tests: `pnpm test` = 15 unit + 138 Playwright (29 in
  `tests/workspace-panels.spec.ts`, incl. a fake-`EventSource` harness that
  drives replayed/live frames and held state responses). Docs:
  `docs/architecture/frontend-shell.md`, `docs/product/product-context.md`,
  `frontend/AGENTS.md` updated to the live shell.

What this session also shipped — **`workspace-themes`** (frontend only):
- **A measured three-tier token system** — `shared/styles/palette.ts`
  (OKLCH maths, WCAG contrast, colour identity) + `shared/styles/themes.ts`
  (the registry: Graphite default, Violet, Amber, Teal, High Contrast;
  neutral ramp + accent per theme, shared status ramps; `resolved()` maps
  roles per theme × scheme; D-T6: primary = ink for Graphite/HC, the accent
  otherwise). `tokens.css` = Graphite's resolved map for first paint,
  kept equal to the registry by a test. **Every literal colour is gone**
  (180 → roles; `tests/unit/no-literal-colours.test.ts` fails the suite on
  hex/`rgb()`/`oklch()`/named colours outside the three tier-1 files).
  `palette.test.ts` measures every semantic pair per theme × scheme (AA;
  HC 7:1; accents ≥ 15° from the status hues). Text uses `*-text` roles;
  graphic roles are for glyphs/borders/fills only.
- **Appearance** — `app/appearance.svelte.ts` (theme + System/Light/Dark;
  writes the registry onto `<html>` before paint; `meta[theme-color]`);
  Settings → Appearance is the FIRST section (an APG radio-group picker with
  live swatches, all four arrows, Home/End, instant apply, reset); the
  header sun/moon flips the shown variant and makes it explicit. **In
  memory until `ui-preferences`.**
- Tests: `pnpm test` = 47 unit + 153 Playwright (15 in
  `tests/workspace-themes.spec.ts`: the axe matrix audits SEVEN states per
  theme × scheme — Settings on Appearance, Providers/MCP unreachable, a
  `.form-error`, the populated shell, hovered controls — plus System/
  toggle/reset/theme-color/reload and 320 px/200 %). Evidence: 20
  screenshots in the archived change. Specs that relied on Providers being
  the default Settings section now click it.

What this session also shipped — **`ui-preferences`** (contract + daemon +
shell):
- **The daemon remembers the shell**: `~/.zbot/config/ui.yaml` (the
  preferred layout + appearance, atomic, 0600) + `~/.zbot/config/ui.epoch`
  (the write-order counter) behind `GET/PUT /api/ui/preferences` (contract
  `UiPreferences`; `CONTRACT_CHANGE=1`; Go `internal/uiprefs` + a handler
  pair; TS from the generated operation body). Write order is CLOCK-FREE
  (nine reviewer rounds proved no wall-clock stamp can define "last write"):
  GET reserves the page a monotonic `epoch`, PUT carries `(epoch, seq)`, the
  daemon accepts only a greater pair (409 `stale_write`) — a page's own
  writes keep their order (the pagehide flush beats an older PUT the daemon
  already received) and a page loaded later always outranks an older page.
  GET never writes the document (hand edits and broken files survive reads;
  a malformed counter is a 500, never a silent reset). `SessionState.
  intent_analysis_event` landed in the same pass — decisions order by
  identity then nanosecond event time, no grace (the workspace-panels
  residual is closed).
- **The shell** (`app/preferences.svelte.ts`): loads once (explicit
  `touched` sets — a toggle returned to its default is still the user's),
  saves the PREFERRED state on change — trailing 400 ms debounce, coalesced
  behind a PUT in flight, undone changes never sent, a reversal behind a PUT
  still sent (also by the pagehide keepalive flush), failed PUTs silent,
  offline nothing attempted. Operator doc:
  `docs/development/ui-preferences.md`.
- Tests: 50 unit, 165 Playwright (11 in `tests/ui-preferences.spec.ts`).
  **Harness rule**: `tests/helpers.ts` gives every spec a hermetic
  preferences daemon — the keepalive PUT is stubbed INSIDE the page
  (Chromium's post-pagehide keepalive fetches bypass every network-level
  route) — after the suite wrote test residue into the operator's real
  `ui.yaml` through the dev proxy.

## 2. Operator decisions (binding)

Product/engine unchanged (analyst = one validated decision; sub-agents share
the root's tool plane; nested delegation off; the nudge opt-in; honesty
contract upgrades unmodified copies; D1–D9 of engine-adk-spine;
`compaction.summarizer: ollama/glm-5.3-flash:cloud` set).
UI — **workspace-panels D-U1…D-U7 as implemented** (persistence now landed
as `ui-preferences`; hover-peek → `rail-peek` after a soak; Wails chrome →
the `desktop/` change; the shortcuts and the sizing policy as in design.md;
rail = wards only; static live dots; one shared stream; global tab
preference; `aria-expanded` = expanded or drawer), **workspace-themes
D-T1–D-T6** (Graphite default + Violet/Amber/Teal/High Contrast; three-tier
tokens; Appearance first; shared status colours; D-T3 materialised as the
registry + `resolved()` — recorded as an amendment), **ui-preferences
D-P1–D-P6 with D-P1 amended**: the clock-free `(epoch, seq)` write order
(design.md "Amendment at implementation") — "last write wins" is defined by
the daemon's reservation counter, never a clock.

## 3. Open items (prioritized)

1. **`rail-peek`** (hover/focus flyout from the rail, click + keyboard
   equivalents), then the **`desktop/`** Wails shell change.
2. **The `task verify` backend budget gate (rule 4.3, 30 s) is at its edge
   and the operator owns the call**: `internal/uiprefs` adds ~1 s of
   `-race` package floor (29.4 s on a quiet box, 30.1–30.8 s under ambient
   load). Raise the constant by 1–2 s with a note in
   `scripts/backend-gates.sh` (the ledger's pattern), or fold `uiprefs`
   into an existing package. Three signoffs now record this.
3. Small: the chat's analysis chip clips at the 360 px centre floor
   (chat-surface follow-up); the 6 px separator's WCAG 2.5.8 status is not
   machine-checked (axe tags exclude 2.2).
4. Then: soak on `adk`, delete the legacy loop (closes F-26); S2
   `intent-contract-v2`, the routing sibling (D7–D9); the receipts regex
   false positive; the operator's `research-agent.example.md` `tools: []`.

## 4. House rules (learned the hard way, again)

- `task verify` with the dev stack STOPPED (`for p in $(pgrep -f "[a]ir -c|
  [t]mp/air/zbotd|[v]ite.js"); do kill $p; done`; `task` is `~/go/bin/task`).
  The backend budget gate is machine-qualified and load-sensitive. Restart:
  `cd backend && setsid nohup env CGO_ENABLED=1 ~/go/bin/air -c .air.toml
  > /tmp/air.log 2>&1 < /dev/null &` and `cd frontend && setsid nohup pnpm
  dev > /tmp/vite.log 2>&1 < /dev/null &`. **The stack is RUNNING now** (restarted after verify)
  (stopped for `task verify`).
- `backend/zbotd` is a TRACKED 40 MB build artifact: never commit a rebuild.
- **Stage explicitly** — never `git add -A`. Push when the operator says.
- Frontend: colours are a three-tier system — primitives ONLY in
  `shared/styles/themes.ts`, roles (`--ds-color-*`) in components, text on
  `*-text` roles; `tests/unit/no-literal-colours.test.ts` fails the suite
  on any literal (hex, rgb(), oklch(), named colours in values). A new
  colour is a new ROLE in the registry (+ a measured pair in
  `palette.test.ts`), never a value in a component. Playwright specs must
  mock the ward roster (`/api/wards`, `/api/sessions`) themselves — a spec
  that leans on the running daemon passes locally and fails under
  `task verify` (stack stopped).
- `pnpm test` runs `node --test tests/unit/*.test.ts` first —
  erasable TypeScript only (no parameter properties/enums; Node's type
  stripping). Playwright matches routes in REVERSE registration order (the
  catch-all goes FIRST). Never give a class a Tailwind utility's name
  (`collapse`, `hidden`, `container`…) — Tailwind 4 scans class attributes.
  Reading an object `$derived` (`layout.view`) through an effect's callback
  re-runs the effect on ANY change of that object — `untrack` the callback.
  Measure a separator's box only after the 160 ms width transition settled
  (poll the width). A route-mocked SSE body ends → the EventSource
  RECONNECTS after ~3 s (the route is served again) — use it to deliver a
  second batch, or the fake-`EventSource` harness for full control.
- Reviewers are read-only, no git, no command runner: diffs to
  `/tmp/*.diff`, cite current files, and SUPPLY command output when asked.
  Gates: terra (backend/state) + sol (frontend); the final DoD pass catches
  stale wording, counts, dead code and docs that contradict the code —
  expect 2–3 passes. A reviewer chain that keeps finding deeper races is a
  signal that the fix belongs in the contract — decide, record, stop.
- `openspec archive -y` prints the "archived as" line; then audit the synced
  specs' `### Requirement`/`#### Scenario` headers (MODIFIED deltas keep
  every original scenario).
- Live verification: `frontend/tests/_live/karta-live.mjs` (real run; costs
  tokens) and `karta-shots.mjs`; `workspace-shots.mjs` (mocked, no run) for
  the shell's evidence screenshots.

## 5. Key files

```
openspec/changes/archive/2026-11-28-workspace-panels/{proposal,design,tasks,findings,signoff}.md + evidence/*.png
frontend/src/app/{layout-rules.ts,layout.svelte.ts,App,Sidebar,ContextPanel}.svelte/.ts   # the shell
frontend/src/shared/ui/{SplitHandle,ResizeMenu}.svelte, sizing.ts                          # the resize primitives
frontend/src/shared/styles/{tokens.css,palette.ts,themes.ts}; frontend/src/app/appearance.svelte.ts   # the theme system
frontend/src/app/preferences.svelte.ts; backend/internal/uiprefs; backend/internal/server/ui_preferences_handlers.go; frontend/tests/helpers.ts; docs/development/ui-preferences.md   # the daemon-owned preferences
frontend/src/features/settings/Appearance.svelte; frontend/tests/workspace-themes.spec.ts; tests/unit/{palette,no-literal-colours,tokens-fallback}.test.ts
frontend/src/entities/session/session.svelte.ts   # the shared timeline + decision ordering (beginRun/analysisEpoch/analysisAt)
frontend/src/shared/sse/{timeline.svelte.ts,recent-ids.ts}   # bounded dedupe, replay buffer, onFrame
frontend/tests/{workspace-panels.spec.ts,unit/*.test.ts}; frontend/tests/_live/workspace-shots.mjs
docs/architecture/frontend-shell.md; docs/product/product-context.md; frontend/AGENTS.md
backend/internal/engine/eino/{adkrun,hooks,contextbudget,mw_*}.go; backend/internal/compaction; backend/internal/hooks
docs/development/hooks.md; docs/architecture/run-quality-research.md §8
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: what shipped (three changes: workspace-panels — the layout model,
the panels, the shared session stream; workspace-themes — the measured
token system, five themes, Settings → Appearance; ui-preferences — the
daemon-owned layout/appearance file behind GET/PUT /api/ui/preferences with
the clock-free (epoch, seq) write order, plus SessionState.intent_analysis_event),
the binding decisions, the open items, the house rules, and the file map.

First: decide the backend budget gate (rule 4.3, 30 s) — it is at its edge
because `internal/uiprefs` adds ~1 s of -race package floor (signoff §4 of
openspec/changes/archive/2026-11-28-ui-preferences/): raise it by 1–2 s
with a note in scripts/backend-gates.sh, or fold the package.

Then propose `rail-peek` (openspec propose): a hover/focus flyout from the
48px ward rail (click and keyboard equivalents — the rail's ward icon
already expands + opens), after a soak on slice 1.

Decisions already taken (workspace-panels D-U1…D-U7, workspace-themes
D-T1–D-T6, ui-preferences D-P1–D-P6 with the D-P1 amendment) are not
re-asked. Stage files explicitly — never `git add -A`. Push only when I say.
```
