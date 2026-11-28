# Design

## Context (measured by the research lanes — file:line in findings.md)

Today `App.svelte` owns the layout as component-local booleans
(`leftExpanded`, `rightExpanded`, one `drawer`), rendered as a CSS grid with
fixed tracks (260 / 44 rail / 300 right) and two breakpoints (768 / 1280):
below 768 both panels are modal drawers; 768–1279 the right panel is a
drawer; ≥1280 both dock. Nothing is persisted; closing the right panel
unmounts it (its Work-tab state and its own SSE view reset); the rail hides
labels and the ward disclosure while a ward can still report
`aria-expanded=true`; a docked collapse hides/unmounts the focused button
with no focus handoff (the drawers do restore); the Work/Context tabs have
roles but no roving tabindex/arrow keys; live dots pulse indefinitely
(WCAG 2.2.2). The right panel owns a second timeline (Chat owns another), so
closing Context stops only Context's view.

Binding specs (lane B): desktop-shell "Independently collapsible workspace
sidebars", "Responsive workspace" (375×812 overlay + focus return),
"Accessible overlays", "Karta product identity" (K in the collapsed rail),
"Daemon-independent local preview" (offline reload writes no browser
storage); chat-modes' sidebar grouping and context-panel requirements.
Settings draft lifecycle must not leak into layout preferences.

Platform patterns (web lane): Apple HIG — sidebars 220–320pt, user-resizable,
collapsible by toolbar button or View-menu command, persist collapsed state,
no universal shortcut; inspectors are contextual, user-shown/hidden, trailing
edge. WinUI NavigationView — Left/LeftCompact/LeftMinimal/Top with `Auto`
switching by width; compact shows icons until opened; minimal overlays the
content. VS Code — activity bar + primary sidebar + secondary sidebar +
panel, each toggled by button and keybinding (⌘B, ⌘⌥B, ⌘J), resizable
sashes with remembered sizes.

## Goals / Non-Goals

Goals: desktop-grade panels that keep every existing e2e contract; one
layout model; full keyboard parity; the a11y P1 closed; persistence designed
but gated. Non-Goals: Wails chrome, new navigation content, changing the
drawer model at narrow widths, hover-peek before the base lands (slice 2,
optional).

## The layout model — `app/layout.svelte.ts` (runes; app-owned per FSD)

```
$state    left:  { mode: 'expanded' | 'rail' | 'hidden', width: 260 }   // PREFERRED
          right: { mode: 'docked' | 'closed',       width: 320, tab: 'work' | 'context' }
          drawer: 'left' | 'right' | null                             // transient (<1280 / <768)
          viewport: { w, h }                                           // measured on the workspace root
$derived  effectiveLeft  = viewport.w < 768  ? 'drawer' : left.mode
          effectiveRight = viewport.w < 1280 ? (right.mode === 'closed' ? 'closed' : 'drawer') : right.mode
          leftWidth      = clamp(left.width, 200, 480);  railWidth = 48
          rightWidth     = clamp(right.width, 280, 560)
          centreFloor    = 360 → the right width also ≤ viewport.w − left − 360
```

Preferred values change only by user action (drag, keyboard, toggle); the
effective values follow the viewport and never write back. The grid uses the
effective values; `hidden` removes the left track (the header toggle
remains); the drawers keep today's `Modal.svelte` lifecycle (focus trap,
Escape, backdrop, focus return) and the single-drawer rule.

## Panels

| Panel | States | Resize | Toggle routes |
|---|---|---|---|
| Left sidebar (`nav` "Workspace navigation") | expanded 200–480 (260) · rail 48 · hidden | a separator on its trailing edge, docked only | header "Toggle left sidebar" (expanded ↔ rail, `aria-expanded`), the sidebar's own "Collapse left sidebar", ⇧⌘B hide/show, ⌘B toggle; in the rail, a ward icon expands the sidebar and opens that ward |
| Right panel (`aside` "Session context") | docked 280–560 (320) · closed · drawer (<1280) | a separator on its leading edge, docked only | header "Toggle right sidebar", the panel's "Close right sidebar", ⌘J; opening a research session still requests dock (as today) |

**Kept mounted, hidden when closed**: the right panel renders with
`hidden` + `inert` instead of unmounting, so the Work tab's state and the
panel's own timeline survive close/reopen. `hidden` removes it from the
accessibility tree, so the e2e contract "complementary 'Session context'
absent when closed" stays true.

**Rail (48px)**: icon buttons with explicit `aria-label`s (ward name +
session count), focus-accessible tooltips (`title` + a `role=tooltip`
shown on focus/hover under `@media (hover: hover)` for hover), the running
dot fits beside the icon (the 44px track could not), `aria-expanded` is
truthful: in the rail a ward button's activation expands the sidebar and
opens the ward (no hidden disclosure state). "Karta" stays accessible in
the rail (branding spec).

## Separators — `shared/ui/SplitHandle.svelte`

`role="separator"`, `aria-orientation="vertical"`, `aria-controls` the
panel id, `aria-valuenow/valuemin/valuemax` = the panel width in px,
`aria-label` ("Resize left sidebar"), `tabindex=0`, 6px hit area with a
1px line (grows to 3px on hover/focus), pointer capture during drag,
keyboard: ←/→ ±16px (shift ±4), Home/End = min/max, Enter or double-click
= default width; the value announcements come from `aria-valnow` changes;
`prefers-reduced-motion` disables the width transition. Touch: the handle
works with touch drag; the drawers have no handle.

## Shortcuts (window `keydown`, ignored when the target is editable and the
key has no modifier)

⌘B / Ctrl+B → left expanded ↔ rail · ⇧⌘B / Ctrl+Shift+B → left hidden ↔
previous · ⌘J / Ctrl+J → right docked ↔ closed. Shown in the toggles'
tooltips. Not while a modal is open.

## Focus recovery

Before a docked panel collapses/closes, if focus is inside it, move focus
to the header toggle (`tick()` after the class change). The rail's hidden
buttons leave the tab order; the rail's visible ones keep names.

## A11y debt (slice 0)

Live dots → static indicators with `aria-label="working"`; the status text
already rides polite live regions on completion (Chat) — nothing the user
needs runs on a timer. Work/Context tabs → APG tabs (roving tabindex,
←/→ wrap, `aria-controls`/`id`, `aria-selected`, activation follows focus).
Scrollers get `overscroll-behavior: contain`; hover-only styles wrapped in
`@media (hover: hover)`.

## Persistence (slice 3, gated — operator decision D-U1)

No browser storage (desktop-shell spec + constitution rule 1). Proposed:
`~/.zbot/config/ui.yaml` written by the daemon (`ui: {left: {mode, width},
right: {mode, width, tab}}`), strict-decoded like the rest of the config
tree, exposed by `GET/PUT /api/ui/preferences` (contract first, codegen,
handlers; `CONTRACT_CHANGE=1`); the shell PUTs debounced on user action and
GETs at startup; offline → defaults, never a write to browser storage; the
desktop-shell scenario "reloading resets UI state and no localStorage…" is
amended to say the SHELL writes nothing to browser storage and that
daemon-backed preferences restore layout only when the daemon answers.
Settings draft lifecycle is untouched (layout is not a Settings section).

## Risks

1. **Breaking the e2e DOM contracts** — mitigated by keeping names/roles
   (lane A's table), running the full suite per slice, and adding the
   missing internal-collapse test.
2. **Observer ↔ width feedback loops** — measure the workspace root only
   (`ResizeObserver` in `$effect`), clamp in `$derived`, never write
   measured widths into preferred state.
3. **Hidden-but-mounted right panel** doubles the SSE views (Chat +
   Context) — already the case when open; bounded at 200 events; verified
   by a collapse-during-stream test.
4. **Hover-peek** (slice 2) can become the only route to sessions — it is
   additive: every rail action is a click/focus route first.
5. **Shortcut collisions** with the composer (Enter/Escape) — none of the
   chosen chords are modifier-free; the composer's bindings are untouched.
6. **Scope creep into Wails** — native chrome is a separate slice behind
   `shared/platform`; this change stays pure web so the browser build and
   the future shell share it.

## Decisions (defaults taken; say otherwise to change)

- **D-U1 persistence**: ship slices 0–1 in-memory now; slice 3 daemon-owned
  `ui.yaml` + `GET/PUT /api/ui/preferences` (contract change) — or skip
  persistence.
- **D-U2 shortcuts**: ⌘/Ctrl+B, ⇧⌘/Ctrl+Shift+B, ⌘/Ctrl+J (VS Code's
  vocabulary).
- **D-U3 rail flyout / hover-peek**: build in slice 2 after a soak, or stop
  at click-to-expand.
- **D-U4 defaults**: left 260 (200–480), rail 48, right 320 (280–560),
  centre floor 360.
- **D-U5 live indicator**: static dot (recommended, WCAG 2.2.2) vs a
  time-capped pulse.
- **D-U6 right panel**: mounted-but-hidden when closed (recommended) vs
  unmount (today).
