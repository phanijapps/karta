# Design

## Context (measured — findings.md)

- The shell's preference stores: `app/layout.svelte.ts` — `left { mode:
  expanded|rail|hidden, lastShown: expanded|rail, width: 200–480 (260) }`,
  `right { mode: docked|closed, width: 280–560 (320), tab: work|context|null }`
  (plus view-scoped sets that are NOT preferences: `expandedSteps`,
  `autoOpened`); `app/appearance.svelte.ts` — `theme: graphite|violet|amber|
  teal|high-contrast`, `scheme: system|light|dark`. Both are `$state` with
  setters; the effective/derived values never leave the store.
- The daemon precedent: `distillation_handlers.go` — `GET/PUT /api/
  distillation`, `~/.zbot/config/distillation.json` via `ZBOT_HOME` (else
  `~/.zbot`), read fresh each call, PUT validates then writes temp + rename;
  tests drive the handlers with `httptest` over `t.TempDir()` as the home.
  The server's guard (`guard.go`) already requires JSON content type and a
  same-host Origin on mutations — the new PUT inherits it.
- The frontend client: `shared/api/client.ts` wraps `fetch` around the
  generated types (`getJSON`, typed PUT helpers); no hand-rolled shapes.
- Binding specs: desktop-shell "Offline preview" ("reloading resets UI
  state and no localStorage, sessionStorage, IndexedDB, or application
  cookies have been written") and "Theme preview" ("without a network
  request or persistent write") — both re-worded; `shell.spec.ts` "offline
  shell … no persistence" asserts the browser storages are empty — stays
  true and stays.

## Goals / Non-Goals

Goals: one daemon-owned file, one endpoint pair, typed by the contract;
the shell's preferred state round-trips (reload restores it when the daemon
answers; offline is today's behaviour); the measured viewport never
persists; a broken file never blocks startup; tests prove each. Non-Goals:
per-ward layouts, import/export, cross-machine sync, Wails chrome.

## The contract

```yaml
UiPreferences:
  type: object
  additionalProperties: false
  description: The daemon-owned `~/.zbot/config/ui.yaml` — the shell's
    PREFERRED layout and appearance (never measured widths). Every field
    is optional; absent means the shell's default.
  properties:
    layout:
      type: object
      additionalProperties: false
      properties:
        left_mode:        { type: string, enum: [expanded, rail, hidden] }
        left_width:       { type: integer, minimum: 200, maximum: 480 }
        left_last_shown:  { type: string, enum: [expanded, rail] }
        right_mode:       { type: string, enum: [docked, closed] }
        right_width:      { type: integer, minimum: 280, maximum: 560 }
        right_tab:        { type: string, enum: [work, context], nullable: true }
    appearance:
      type: object
      additionalProperties: false
      properties:
        theme:  { type: string, pattern: '^[a-z][a-z0-9-]{0,40}$' }   # the shell's registry decides
        scheme: { type: string, enum: [system, light, dark] }

/api/ui/preferences:
  get: 200 UiPreferences                      # absent file → {}
  put: 200 UiPreferences · 400 Error          # validated; written atomically
```

`GET` returns `{}` when the file is missing or unparseable (the daemon
logs a parse failure at WARN with the path). `PUT` is full-replace (the
shell sends the whole document); out-of-range → 400 `invalid_body` naming
the field; the stored document is what was validated. No revision/ETag
(one operator, one daemon — last write wins; D-P1).

## The daemon

`internal/uiprefs`: `Path(home)`, `Load(home) (UiPreferences, error)` — a
missing file is `(zero, nil)`; a parse failure is `(zero, err)` surfaced as
`{}` by the handler; `Save(home, prefs)` — `MkdirAll(config, 0700)`, write
`ui.yaml.<pid>.tmp` with 0600, `fsync`, `rename` (atomic on the same
filesystem), never a partial file. YAML, human-readable, keys in the
contract's snake_case (`layout.left_mode: rail`), a header comment naming
the file ("Karta shell preferences — edited by the daemon; hand edits are
read on the next GET"). The handler (`ui_preferences_handlers.go`):
`GetUIPreferences` → `Load` → `writeJSON`; `PutUIPreferences` → decode the
generated type → validate (enum membership by the generated type's own
validation or explicit checks; widths in range) → `Save` → `writeJSON`
(the stored document). Validation lives in `uiprefs.Validate` so the
handler stays thin and the rule is unit-tested without HTTP.

The decision-identity fold-in (D-P5): `GetSessionState` already reads the
latest terminal analysis event (`LatestEventOfKind`); it now also returns
`intent_analysis_event: { id, execution_id, timestamp }` from that row.
The contract's `SessionState` gains the optional object.

## The shell

- `shared/api/client.ts`: `getUiPreferences()` and `putUiPreferences(prefs)`
  over the generated types (`getJSON` / a typed PUT), both returning
  `null` on failure (the shell treats "no answer" as "no preferences").
- **Load** (once, at App start, in parallel with the roster): `layout.load()`
  and `appearance.load()` apply every PRESENT field through the stores'
  existing setters (so clamps/last-shown rules apply); the derived values
  follow. Offline → nothing happens; the stores keep their defaults. The
  load races the user: a user action before the answer arrives wins (the
  apply is skipped for fields the user already changed — tracked per store
  as a `dirty` set).
- **Save**: each store exposes a `snapshot()` of its preferred state; a
  tiny `app/preferences.svelte.ts` coordinator `$effect`s over both
  snapshots and PUTs the merged document, debounced 400 ms and coalesced
  (one in-flight PUT; a change during a PUT schedules one more). `pagehide`
  flushes a pending PUT with `keepalive: true`. A failed PUT is silent
  (the preference is still in memory) — no banner: it is a convenience,
  not data.
- **Never persisted**: `viewport.w`, the derived widths, `drawer`,
  `right.expandedSteps`/`autoOpened` (view state). A test asserts the PUT
  body after a drag contains `left_width` = the PREFERENCE (clamped) and no
  viewport field.
- Theme: the registry validates on load — an unknown `theme` → Graphite.

## Risks

1. **The load overwrites a user action that raced it** → per-store dirty
   tracking; a spec fires a toggle before the mocked GET answers.
2. **A PUT storm while dragging** → the separator changes the preference on
   every pointer move; debounce 400 ms + coalescing keeps one PUT per
   gesture; a spec counts PUTs during a drag (≤ 2).
3. **A corrupt file** → defaults + a WARN; the shell never shows an error;
   a handler test feeds garbage and expects `{}`.
4. **Contract drift** → `task codegen` regenerates both clients;
   `task verify` compares.
5. **Scope**: the decision-identity fold-in is one task pair (backend
   field, frontend ordering) with its own tests — separable if D-P5 is
   declined.

## Decisions — recommended

- **D-P1** — one endpoint pair and one file for both stores; full-replace
  PUT; no revision/ETag (last write wins).
- **D-P2** — `~/.zbot/config/ui.yaml`, YAML, atomic temp + rename, 0600,
  human-editable (read on the next GET); missing/unparseable → defaults,
  never an error.
- **D-P3** — `theme` is a validated slug, not a contract enum (new themes
  do not need a contract change); the shell falls back to Graphite on an
  unknown slug.
- **D-P4** — save policy: on user action, debounced 400 ms + coalesced,
  `pagehide` flush with `keepalive`; failed PUTs silent; load applies only
  fields the user has not touched yet; measured widths never sent.
- **D-P5** — fold in `SessionState.intent_analysis_event` in this contract
  pass (recommended: one `CONTRACT_CHANGE` cycle; closes the workspace-
  panels residual and removes the 500 ms grace).
- **D-P6** — the spec re-wording: "the SHELL writes no browser storage;
  the daemon may remember preferences under `~/.zbot`".
