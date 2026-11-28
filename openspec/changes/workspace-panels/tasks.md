# Tasks

## 0. Decisions (operator) — D-U1…D-U6 in design.md

- [ ] 0.1 Confirm: in-memory first + gated daemon persistence (D-U1); the
  shortcut chords (D-U2); rail flyout in slice 2 or never (D-U3); defaults
  260/48/320, floors (D-U4); static live indicator (D-U5); right panel
  mounted-but-hidden (D-U6).

## 1. Slice 0 — layout model + a11y debt (no visible redesign)

- [ ] 1.1 `app/layout.svelte.ts` (runes): preferred mode/width per panel,
  effective mode/width from the measured viewport, the transient drawer;
  `App.svelte` consumes it; today's behaviour and DOM contracts unchanged.
  Verify: shell/branding/sessions specs green; a unit test of the derived
  rules (clamps, preferred≠effective).
- [ ] 1.2 A11y: static live indicators (WCAG 2.2.2); Work/Context tabs get
  the APG contract; `overscroll-behavior` + hover guards; the rail's ward
  disclosure is truthful; rail width 48; explicit rail names. Verify: axe
  matrix on rails/drawers/separators; keyboard tab-nav test; the internal
  "Collapse left sidebar" button covered (no spec did).
- [ ] 1.3 Focus recovery on docked collapse/close (both panels). Verify: a
  focus-after-collapse spec per panel.

## 2. Slice 1 — desktop panels

- [ ] 2.1 `shared/ui/SplitHandle.svelte` (pointer + keyboard + reset +
  ARIA value/bounds) wired on both edges; centre floor; clamps; reduced
  motion. Verify: drag/keyboard/reset/clamp specs; 320px and 200% zoom
  passes; axe.
- [ ] 2.2 Left width states: expanded/rail/hidden; the header toggle
  expanded↔rail; rail tooltips (focus + hover); ward icon expands + opens.
  Verify: rail specs (names, disclosure, Karta in rail).
- [ ] 2.3 Right panel: docked/closed mounted-but-hidden (`hidden` +
  `inert`), remembered tab, resizable. Verify: "complementary absent when
  closed" still holds; collapse-during-stream keeps the transcript.
- [ ] 2.4 Shortcuts ⌘B / ⇧⌘B / ⌘J (+Ctrl): composer-safe, ignored under
  modals. Verify: shortcut specs.
- [ ] 2.5 Phase gate (gpt-6.1-sol frontend + terra backend-free review);
  `pnpm check`, `pnpm build`, full Playwright; screenshots in the change.

## 3. Slice 2 — rail flyout (optional, after a soak; D-U3)

- [ ] 3.1 Hover/focus peek overlay from the rail (hover-capable only), with
  click and keyboard equivalents. Verify: peek specs; axe; reduced motion.

## 4. Slice 3 — persistence (gated; D-U1; contract-first)

- [ ] 4.1 `contracts/openapi.yaml`: `GET/PUT /api/ui/preferences`; `task
  codegen` (`CONTRACT_CHANGE=1`); daemon: `~/.zbot/config/ui.yaml`
  (strict decode, home-scoped, validated/versioned); handlers; shell:
  debounced PUT on user action, GET at startup, offline → defaults.
  Verify: contract tests; offline/reload spec; `task verify`.

## 5. Slice 4 — Wails chrome (later, separate change)

- [ ] 5.1 Window geometry, native menu commands for the toggles, drag
  regions — behind `shared/platform`; consumes `layout` effective modes.
