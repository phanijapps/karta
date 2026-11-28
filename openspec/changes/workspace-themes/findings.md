# Findings — workspace-themes (research, 2026-11-28)

Two read-only lanes on the current tree (`5d39edb`): a token/colour audit
(lane A) and the constraints (lane B). Numbers are from greps on that tree.

## Lane A — the colour system today

| Priority | Finding (file:line / count) | Where it goes |
|---|---|---|
| P1 | **180 literal colours outside `tokens.css`**, 13 files: Chat.svelte 76, WorkSteps 32, ContextPanel 23, DelegationSlideout 15, Sidebar 11, Schedules 7, Agents 5, App 3, Skills 2, McpServers 2, ResizeMenu 1, Modal 1, Providers 1 | slice 1 migration (tasks 1.3) |
| P1 | **Dark-only fallbacks baked into `var()`**: `var(--ds-color-muted, #888)` ×28, `success, #22c55e` ×20, `border, #333` ×20, `primary, #6366f1` ×18, `primary, #3b82f6` ×11, `surface, #1e1e1e` ×10, `text, #eee` ×7, `hover, #2a2a2a` ×7, `field, #1a1a1a` ×6, `danger, #e5484d` ×6 — a missing token would silently render dark-on-light | slice 1 (`var(--x)`) |
| P2 | Raw roles without tokens: `#b3261e` danger (App.svelte confirm card), `#0008` dialog backdrop (Modal.svelte), `rgb(0 0 0 / .45)` overlay (App.svelte), `#fff` on-primary in several | new roles `overlay`; existing `danger`/`on-primary` |
| P2 | Two accent hues in fallbacks (`#6366f1` indigo, `#3b82f6` blue) that the tokens never deliver — `--ds-color-primary` is ink (`tokens.css:25,59`): components were designed for an accent the system does not have | the `accent` role (D-T6) |
| P2 | Input boundaries use the decorative divider token (`--ds-color-border` = `--neutral-94`, ≈1.2:1 on white) — fine for dividers, below 3:1 for the only boundary of an input | `border-strong` |
| gap | The token file mixes tiers: neutrals are primitives (`--neutral-*`), status colours are raw values inside the semantic block (`tokens.css:23,28–30,57,62–64`) | the three tiers (design §"token system") |
| gap | The component-token idiom exists locally: Chat's `--accent: var(--ds-color-primary)` (`Chat.svelte:545`) | generalize (tier 3) |
| gap | `theme-color` is a fixed `#171717` (`index.html:6`) regardless of scheme | the apply effect |
| good | Status colours are already OKLCH with distinct hues (danger 27°, success 152°, focus blue ≈ 262°) and already the roles the product renders — no `warning` ramp to carry | shared status ramps |
| contracts | e2e selectors to keep: "Switch to light theme"/"Switch to dark theme" (header toggle), the Settings dialog name, the nav `aria-current="page"` sections, the axe matrix (shell + Settings, both schemes, ≥ 24 px targets) — `shell.spec.ts:52–85,120–135` | kept by design; extended per theme |

## Lane B — constraints and architecture

| Finding | Disposition |
|---|---|
| `frontend-shell.md` "Reference-derived visual choices: zero-chroma neutral surfaces" (the Open WebUI reference) | Graphite IS that reference and stays the default; the other themes are opt-in — the doc is reworded, not the default changed |
| desktop-shell: "reloading … no localStorage, sessionStorage, IndexedDB, or cookies"; the constitution: persistent state under `~/.zbot` → no browser persistence | in-memory appearance store now; `ui-preferences` (contract-first) persists `appearance` with the layout — the handoff's next change |
| FSD: the appearance store is app-owned (like `layout.svelte.ts`); the registry/generator is `shared/styles` (no upward imports); Settings is a feature and receives the store as a prop or reads a passed-in `appearance` object | design §"scheme model" |
| Runes: `matchMedia` + a listener in an effect; the apply effect runs before paint (as today's `data-theme` effect); Graphite primitives inline in `:root` for first paint | design §risks 2 |
| Svelte scoped styles can hold tier-3 tokens on the component root (`--bubble-bg: var(--ds-color-primary)`) | design §"Tier 3" |
| Tests: `node --test` for the palette (erasable TS; OKLCH → sRGB → luminance is pure math); Playwright per theme × scheme for axe and computed styles; the ≥ 24 px check extended to the theme cards | tasks 1.1, 2.3 |
| Platform patterns (VS Code: two defaults + a live-preview picker; Slack/Notion: light/dark/system + a curated set) | design §"Settings → Appearance"; no arbitrary hue picker as the primary control |

## Web lane

Not run: the palette anchors in design.md are derived from the OKLCH ramp
rules (token-architecture, better-colors) and will be **measured** by the
unit test rather than researched; the contrast thresholds are WCAG 2.2
(1.4.3 text 4.5:1 / 7:1, 1.4.11 UI 3:1), the hue-distance rule is
better-colors' (≥ 15° OKLCH hue).
