# Proposal

## Why

Karta will ship as a desktop app (the Wails v3 shell is target architecture,
not landed), and its shell still behaves like a fixed web page: the left
sidebar is 260px or a 44px rail, the right panel a fixed 300px or a modal
drawer, nothing is resizable, no widths or modes are remembered, there are no
shortcuts, and collapsing a docked panel strands focus (`App.svelte:15–40`,
`Sidebar.svelte:48,179`, `ContextPanel.svelte:219–231` — research lanes A/B,
2026-11-28). Desktop apps — VS Code, macOS HIG sidebars/inspectors, WinUI's
NavigationView — converge on one model: **a panel is a set of width states
with rules for switching between them** (expanded / icon rail / hidden), user
-resizable with a protected centre, toggleable by button, shortcut and menu,
and remembered. The a11y audit also found one P1 (indefinite blinking live
dots, WCAG 2.2.2) and a tab widget without its keyboard contract.

## What Changes

- **One app-owned layout model** (`app/layout.svelte.ts`, runes): per panel a
  preferred mode and width (`$state`), the effective mode and clamped width
  (`$derived`) from the viewport, and one transient drawer. Preferred ≠
  effective: a small window never overwrites the desktop preference.
- **Left sidebar width states**: expanded (default 260, resizable 200–480),
  icon rail (48px — the current 44 cannot fit a ward icon + its running
  dot), hidden; the rail gets explicit names, focus-accessible tooltips and
  a truthful ward disclosure (a ward icon expands the sidebar).
- **Right panel**: docked (default 320, resizable 280–560) or closed; it
  stays mounted but hidden when closed, so the Work tab's state and its
  stream survive a close/reopen; its tab is remembered.
- **Resizable separators** (`shared/ui/SplitHandle.svelte`): pointer drag and
  keyboard (arrows, Home/End, double-click/Enter to reset), `role=separator`
  with value/bounds, a protected centre floor (360px), clamps, visible
  focus, reduced-motion-safe transitions.
- **Shortcuts**: ⌘/Ctrl+B toggles the left sidebar (expanded ↔ rail),
  ⇧⌘/Ctrl+Shift+B hides/shows it, ⌘/Ctrl+J toggles the right panel —
  never while a modifier-free keystroke would reach the composer.
- **Focus recovery** when a docked panel collapses or closes: focus moves to
  the header toggle (the drawers already restore).
- **A11y debt cleared**: live dots become static indicators (the status
  rides `aria-label` + the existing live regions; WCAG 2.2.2), the Work/
  Context tabs get the APG tab contract (roving tabindex, arrows, ids),
  scroll containment and hover-capability guards on the panel scrollers.
- **Persistence is GATED** (desktop-shell spec: "reloading … no
  localStorage, sessionStorage, IndexedDB, or cookies"; constitution: all
  persistent state under `~/.zbot`): slices 0–1 ship in-memory; slice 3 adds
  daemon-owned preferences (`~/.zbot/config/ui.yaml`) behind a contract-first
  `GET/PUT /api/ui/preferences` and amends the desktop-shell scenario to
  "the SHELL writes no browser storage; offline restores defaults".
- **Out of scope**: Wails chrome (window geometry, native menus, drag
  regions — a later `desktop/` slice behind `shared/platform`), new
  navigation content, the chat surface, mobile-only redesign (the drawers
  stay).

## Capabilities

### Modified Capabilities
- `desktop-shell`: resizable, remembered-in-memory panels with width
  states and shortcuts; the no-browser-storage scenario clarified for
  daemon-backed preferences (slice 3).

## Impact

Frontend only for slices 0–2 (`app/`, `shared/ui/`, `app/ContextPanel.svelte`,
tests); slice 3 adds a contract (`CONTRACT_CHANGE=1`), two handlers, a
config-tree writer and a settings-less PUT from the shell. The e2e DOM/ARIA
contracts the specs rely on (nav "Workspace navigation", the two header
toggle names, `complementary` "Session context" absent when closed, drawer
dialog names, tab/tabpanel names, the Sessions list/ward rows) are kept by
design; the new tests cover resize, clamps, shortcuts, focus, rail states,
320px/200%/reduced motion and axe on the new controls.
