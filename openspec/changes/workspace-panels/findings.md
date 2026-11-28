# Findings — workspace-panels (research, 2026-11-28)

Two read-only research lanes (zbot-reviewer on gpt-6.1-sol) + a web lane.

## Lane A — current-UI audit (better-layout / accessibility / ui / interface)

| Priority | Finding (file:line) | Where it goes |
|---|---|---|
| P1 | Live dots pulse indefinitely (WCAG 2.2.2) — `Sidebar.svelte:84,164–165`, `ContextPanel.svelte:222,369–370` | slice 0 (static indicators) |
| P2 | Docked collapse/close strands focus — `Sidebar.svelte:48,179`, `App.svelte:39,62` (only the drawers restore: `Modal.svelte:12`) | slice 0 (focus recovery) |
| P2 | Work/Context tabs lack the APG contract (no roving tabindex/arrows/ids) — `ContextPanel.svelte:219–231,293` | slice 0 |
| P2 | The rail hides ward sessions + chevron while `aria-expanded` can be true — `Sidebar.svelte:74,88–107,170` | slice 0 (truthful disclosure) |
| P2 | No scroll containment; unconditional hover — `Sidebar.svelte:147,151,172,176`, `ContextPanel.svelte:391`, `base.css:8` | slice 0 |
| gap | 44px rail cannot fit a ward icon (28) + gap (8) + running dot (8) in 34px — `Sidebar.svelte:83–84,150,156,164,178–181` | slice 1 (rail 48) |
| gap | No resizing, peek, compact/auto mode or remembered widths; right-panel view resets on remount — `App.svelte:15–40,62–64`, `ContextPanel.svelte:19–23` | slices 1, 3 |
| contracts | e2e selectors to keep: nav "Workspace navigation"; header "Toggle left/right sidebar" + left `aria-expanded`; `complementary` "Session context" absent when closed; drawer dialogs; tab/tabpanel Work/Context; list "Sessions"; `.ward-row` + `aria-expanded`; `.session.child` + `aria-current`; "Karta" in the nav — `shell.spec.ts:96–115`, `sessions.spec.ts:94–160,389–409`, `run-legibility.spec.ts:96,183–188`, `delegation-tools.spec.ts:89–144`, `markdown.spec.ts:97–99`, `branding.spec.ts:26`, `wards.spec.ts:66` | kept by design; new tests added |

## Lane B — constraints and architecture

| Finding | Disposition in the plan |
|---|---|
| Binding specs: desktop-shell (independent collapse; 375×812 overlay + focus return; K in the rail; offline reload writes no browser storage) and chat-modes (sidebar grouping; context panel content) | deltas keep every scenario; persistence re-worded as daemon-owned, gated |
| Persistence requires a spec + contract change: no localStorage (desktop-shell:65–73), all persistent state under `~/.zbot` (constitution) → daemon config (`~/.zbot/config/ui.yaml`) + `GET/PUT /api/ui/preferences`, contract-first, `CONTRACT_CHANGE=1` | slice 3, gated (D-U1); supervisor confirmed the framing |
| State belongs in `app/layout.svelte.ts` (FSD: shell layout is app-owned); only the resize primitive in `shared/ui` | design §"layout model" |
| The right panel owns a second SSE timeline; unmounting it on close resets its view; Chat's stream survives | right panel mounted-but-hidden (D-U6) |
| Wails: target architecture only; `desktop/` absent; keep everything pure web behind `shared/platform` | slice 4 separate |
| Runes/measurement guardrails: `ResizeObserver` on the stable root, clamps in `$derived`, no measured writes to preferred state; disconnect on teardown | design §risks |
| Tests: per-spec `page.route` mocks; axe matrix exists (shell + Settings, both themes, ≥24px targets); add rails/drawers/separators/320px/zoom/reduced-motion | tasks 1.2, 2.1 |
| Docs stale: product-context/frontend-shell say "no SSE" while Chat/ContextPanel stream | fix in this change's docs task |

## Web lane — platform patterns

Apple HIG sidebars (220–320pt, resizable, collapsible by toolbar button or View-menu command, persist collapsed state, no universal shortcut); inspector guidelines (contextual, trailing, user-shown/hidden); WinUI NavigationView (`Left`/`LeftCompact`/`LeftMinimal`/`Auto` by width — compact shows icons until opened, minimal overlays); VS Code (activity bar + primary/secondary sidebars + panel; ⌘B / ⌘⌥B / ⌘J; resizable sashes with remembered sizes); "a sidebar is a set of width states with rules for switching between them" (240–280px expanded default).

## G1 — adversarial review of the plan (zbot-reviewer on gpt-6.1-sol, 2026-11-28): PLAN-NEEDS-FIXES → fixed in the plan

| ID | Sev | Objection | Disposition |
|---|---|---|---|
| F1 | P1 | The sizing rules failed their guarantees: at 768 a 480px left left 288px to the centre; at 1280 collapsing the left grew the right past its preference. | **Fixed**: the sizing policy caps EACH panel by the window minus the other's EFFECTIVE width minus the floor; collapsing never grows the other past its preference; a capped panel returns to its preference when allowed; worked numbers in design.md and a unit-test task; a spec scenario "The centre keeps its floor at every width". |
| F2 | P1 | The state model omitted transitions (hidden restoration, drawer precedence, breakpoint cleanup, three-valued aria). | **Fixed**: a transition table + the boolean `aria-expanded` mapping (D-U7). |
| F3 | P1 | "Mounted-but-hidden" had no architecture across dock/drawer and fought the Modal lifecycle. | **Fixed by replacing it**: state lives above the view (layout store + the session entity's stream); the panel view keeps mounting/unmounting as today. |
| F4 | P2 | The two timelines are two CONNECTIONS with an unbounded `seen` set; permanent mounting would have prolonged both. | **Fixed**: one shared session stream (one EventSource per active session); `seen` bounded; connection-count and collapse-during-stream tests. |
| F5 | P2 | 48px still did not fit icon+gap+dot with current padding. | **Fixed**: a 24px icon box with the dot as an overlaid badge (38px inner ≥ 24); separators overlay the edge (no track). |
| F6 | P2 | "Modified chords are safe" is not a shortcut policy. | **Fixed**: exact chords, `preventDefault`, guards (`defaultPrevented`, `isComposing`, `repeat`, open dialogs, editable targets), tests for draft/caret/selection and browser-default suppression. |
| F7 | P2 | The right tab had two owners. | **Fixed**: `right.tab` is the user's global preference; effective = preference ?? session-type default. |
| F8 | P2 | The delta recopied a stale scenario (the context panel as a placeholder). | **Fixed**: the placeholder scenario now names only unfinished destinations; a "live context panel" scenario added. |
| F9 | P2 | Persistence was an endpoint sketch, not an acceptance contract. | **Fixed**: persistence removed from this change → the `ui-preferences` proposal. |
| F10 | P2 | Slices/gate misleading ("no visible redesign"; audited-before-built; a "later change" task; a missing docs task; `task verify` only under persistence). | **Fixed**: slice 0 renamed ("small visible changes"), separator audit moved to slice 1, follow-ups listed outside the tasks, docs task 1.5 added, an unconditional closure task (reviewer + `task verify` + archive). |
| — | decisions | Width priority, rail semantics, aria mapping, `inert` baseline (moot — dropped with mounted-but-hidden), discoverability, scope boundary. | D-U3, D-U4, D-U7 added; discoverability = tooltips on the toggles until native menus; scope = D-U1. |
