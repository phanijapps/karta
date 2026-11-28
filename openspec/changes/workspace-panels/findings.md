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
