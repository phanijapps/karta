# Tasks

## 0. Decisions (operator) — D-P1…D-P6 in design.md

- [ ] 0.1 Decide.

## 1. Slice 1 — contract + daemon

- [ ] 1.1 `contracts/openapi.yaml`: `UiPreferences` schema, `GET/PUT
  /api/ui/preferences` (CONTRACT_CHANGE=1); if D-P5: `SessionState.
  intent_analysis_event`. `task codegen` (apigen + TS client), zero drift.
- [ ] 1.2 `internal/uiprefs`: `Load` (missing → zero, parse error → err),
  `Save` (atomic, 0600), `Validate` (enums, widths, slug), the YAML shape
  with its header comment; `AGENTS.md`. Verify: unit tests over a temp
  home (round-trip, missing, garbage, range rejects, atomicity — no
  `.tmp` left, previous file intact after a failed write).
- [ ] 1.3 `server/ui_preferences_handlers.go`: GET → `{}` on missing/
  parse failure (WARN logged), PUT → 400 `invalid_body` naming the field,
  200 with the stored document. Verify: handler tests (httptest, temp
  home) mirroring `distillation_handlers_test.go`; `routes` mounted via
  the generated glue; `server/AGENTS.md` updated.
- [ ] 1.4 (D-P5) `GetSessionState` returns `intent_analysis_event` from
  the latest terminal row. Verify: a handler test asserting the three
  fields.

## 2. Slice 2 — the shell

- [ ] 2.1 `shared/api/client.ts`: `getUiPreferences` / `putUiPreferences`
  over the generated types (`null` on failure). Verify: unit (node:test)
  of the body shaping? — the client is `fetch`-bound; covered by e2e.
- [ ] 2.2 `app/preferences.svelte.ts` coordinator + `layout.load()` /
  `appearance.load()` / `snapshot()` with per-store dirty tracking;
  debounce 400 ms + coalescing; `pagehide` keepalive flush; unknown theme
  → Graphite. Verify: e2e — reload restores (mode, width, tab, theme,
  scheme) when the daemon answers; defaults + zero PUTs offline; a toggle
  before the GET answers is not overwritten; a drag sends the clamped
  preference and ≤ 2 PUTs per gesture; the PUT body carries no viewport
  field; `shell.spec.ts` "no persistence" still asserts empty browser
  storage.
- [ ] 2.3 (D-P5) `entities/session`: decisions ordered by
  `intent_analysis_event` identity (event id / execution id / timestamp),
  the grace removed; the fake-stream specs from workspace-themes'
  sibling (workspace-panels' ordering specs) adapted: a partial replay
  never replaces the snapshot's decision, a decision newer than the
  snapshot lands, a failed state request is still not a snapshot.

## 3. Docs, gate, closure

- [ ] 3.1 Docs: desktop-shell offline + theme-preview scenarios re-worded
  (D-P6); `docs/product/product-context.md`, `docs/architecture/
  frontend-shell.md` (persistence daemon-owned), `backend/AGENTS.md`
  (uiprefs), operator note on `ui.yaml`. Phase gate (terra on the
  contract/daemon, sol on the shell).
- [ ] 3.2 Final zbot-reviewer pass; `CONTRACT_CHANGE=1 task verify` (dev
  stack stopped); archive + scenario audit.

## Follow-ups (NOT this change)

- Per-ward layouts; import/export of `ui.yaml`; the Wails chrome reading
  the same file.
