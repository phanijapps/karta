# Tasks

## 0. Decisions (operator) — D-T1…D-T6 in design.md

- [ ] 0.1 Decide: scope (D-T1), the theme set (D-T2), the runtime-registry
  architecture (D-T3), measured contrast per theme × scheme (D-T4),
  Appearance first + System/Light/Dark (D-T5), colour meaning (D-T6).

## 1. Slice 1 — the token system (no visible change beyond fixed fallbacks)

- [ ] 1.1 `shared/styles/palette.ts` (OKLCH ramp generation: one hue per
  ramp, vividness mid-ramp, fine steps at the light end; role → step per
  scheme; relative-luminance contrast) + `shared/styles/themes.ts` (the five
  themes: id, label, description, neutral/accent anchors). Verify:
  `tests/unit/palette.test.ts` — every semantic pair per theme × scheme
  (AA; High Contrast 7:1 text), status accents ≥ 15° from the theme hue.
- [ ] 1.2 `shared/styles/tokens.css` → three tiers: `--t-*` primitives
  (Graphite inline in `:root` as first-paint defaults), `--ds-color-*`
  semantics once per scheme (`:root` / `[data-scheme='dark']`), the new
  roles (`accent`, `accent-soft`, `on-accent`, `border-strong`, `overlay`,
  `shadow`). Verify: shell/branding specs green; computed styles match
  Graphite's current values exactly (a spec pins the resolved colours of
  background/text/border/primary in both schemes).
- [ ] 1.3 Migrate every literal colour by file (Chat 76, WorkSteps 32,
  ContextPanel 23, DelegationSlideout 15, Sidebar 11, Schedules 7, Agents 5,
  App 3, Skills/McpServers/ResizeMenu/Modal/Providers): `var(--x, #f)` →
  `var(--x)`; raw values → roles; component tokens (`--bubble-bg`,
  `--accent`, `--step-live`) on component roots. Verify: a unit test that
  greps `src/` for literal colours outside `tokens.css`/`themes.ts` → zero;
  screenshots per theme.

## 2. Slice 2 — the appearance store, Settings → Appearance, the header

- [ ] 2.1 `app/appearance.svelte.ts` (runes: `theme`, `scheme`, `resolved`,
  the `matchMedia` listener, the apply effect incl. `meta[theme-color]`);
  App's scheme effect moves onto it; the header toggle flips `resolved` and
  sets `scheme` (the names "Switch to light theme"/"Switch to dark theme"
  kept). Verify: specs for System-follows-media, toggle-sets-explicit.
- [ ] 2.2 Settings → Appearance (first section): the scheme radiogroup
  (System / Light / Dark), the theme radiogroup (five cards from the
  registry with live swatches; roving tabindex, arrows wrap, Home/End,
  `aria-checked`; instant apply), "Reset to defaults". Verify: keyboard
  spec; the e2e contracts (nav `aria-current`, dialog name) untouched.
- [ ] 2.3 Axe per theme × scheme (shell + Settings, light and dark, both
  themes' extremes), 320 px / 200 %, the ≥ 24 px target check on the cards.
  Verify: the matrix spec.

## 3. Docs, gate, closure

- [ ] 3.1 Docs: `frontend-shell.md` (the token system, the theme set, the
  appearance store, the "zero-chroma" reference reworded as Graphite =
  the reference look), `frontend/AGENTS.md` (the three tiers, no literal
  colours, the registry as the only place primitives change),
  `product-context.md` (Appearance). Phase gate (gpt-6.1-sol + terra on the
  store).
- [ ] 3.2 Final zbot-reviewer pass; `task verify` (dev stack stopped);
  archive + scenario audit; screenshots of every theme (light + dark) in
  findings.md.

## Follow-ups (NOT this change)

- `ui-preferences` — daemon-owned persistence of `{ layout, appearance:
  { theme, scheme } }` (contract-first, `CONTRACT_CHANGE=1`), replacing the
  in-memory store's defaults on load.
- User-defined themes (an accent hue picker constrained by the ≥ 15° rule
  and the contrast test) — only if the curated set proves insufficient.
