# Session Handoff — Karta, 2026-11-28 (next: ui-preferences, then rail-peek / desktop)

> Written at the end of the 2026-11-28 session that implemented and
> archived `workspace-panels` AND `workspace-themes`. Everything the next session needs to continue
> cold. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8 = the context budget as
> landed), `docs/architecture/intent-analysis-enhancement-plan.md` (the
> analyst: S1 done, S2–S4 open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change.** Twelve changes archived since the 11-26
handoff; the two newest are `workspace-panels` and `workspace-themes`
(`openspec/changes/archive/2026-11-28-{workspace-panels,workspace-themes}/`
— proposal, design, tasks, findings with the gate rounds, signoff, evidence
screenshots). `origin/feature/provider-plane-and-model-catalog` is at
`6dd7638` + this session's commits (NOT pushed — the operator pushes).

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

## 2. Operator decisions (binding)

Product/engine unchanged (analyst = one validated decision; sub-agents share
the root's tool plane; nested delegation off; the nudge opt-in; honesty
contract upgrades unmodified copies; D1–D9 of engine-adk-spine;
`compaction.summarizer: ollama/glm-5.3-flash:cloud` set).
UI — **workspace-panels D-U1…D-U7 as implemented**: slices 0–1 only;
persistence → `ui-preferences` (contract-first), hover-peek → `rail-peek`
after a soak, Wails chrome → the `desktop/` change; the shortcuts and the
sizing policy as in design.md; rail = wards only; static live dots; one
shared stream; global tab preference; `aria-expanded` = expanded or drawer.

## 3. Open items (prioritized)

1. **`ui-preferences`** — daemon-owned persistence of `{ layout, appearance:
   { theme, scheme } }` (`~/.zbot/config/ui.yaml`, `GET/PUT
   /api/ui/preferences`, contract-first, `CONTRACT_CHANGE=1`); re-word the
   desktop-shell offline scenario to "the SHELL writes no browser storage".
   The stores' preferred state is the thing to persist (`layout.left/right`
   in `app/layout.svelte.ts`; `appearance.theme/scheme` in
   `app/appearance.svelte.ts` — the store already has the shape).
2. **The decision-identity contract follow-up** (workspace-panels signoff
   §6): `SessionState.intent_analysis_event = { id, execution_id,
   timestamp }`; then the client compares identities directly and the
   500 ms grace disappears (`entities/session/session.svelte.ts`,
   `loadAnalysis` + the `onFrame` effect). Tiny contract addition,
   `CONTRACT_CHANGE=1`.
3. **`rail-peek`**, then the **`desktop/`** Wails shell change.
4. Small: the chat's analysis chip clips at the 360 px centre floor
   (chat-surface follow-up); the 6 px separator's WCAG 2.5.8 status is not
   machine-checked (axe tags exclude 2.2); the `task verify` backend budget
   gate (rule 4.3, 30 s) is load-flaky on this box (31.3–30.2 s under
   ambient load; the Go suite is untouched) — re-run on a quiet box or
   revisit the machine-qualified constant.
5. Then: soak on `adk`, delete the legacy loop (closes F-26); S2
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
session: what shipped (workspace-panels — the layout model, the panels,
the shared session stream), the binding decisions, the open items, the
house rules, and the file map.

Then propose `ui-preferences` (openspec propose): daemon-owned
persistence of the layout AND appearance preferences —
~/.zbot/config/ui.yaml, GET/PUT /api/ui/preferences, contract-first
(CONTRACT_CHANGE=1, task codegen), persisting the layout store's preferred
state (frontend/src/app/layout.svelte.ts) and the appearance store's
theme/scheme (frontend/src/app/appearance.svelte.ts); re-word the
desktop-shell offline scenario to "the SHELL writes no browser storage".
Fold in the decision-identity follow-up (SessionState.intent_analysis_event)
if the operator agrees to one contract pass for both.

Decisions already taken (workspace-panels design.md "Decisions") are not
re-asked. Stage files explicitly — never `git add -A`. Push only when I say.
```
