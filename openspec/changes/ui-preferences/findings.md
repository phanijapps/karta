# Findings — ui-preferences (research, 2026-11-28)

One read-only lane on the current tree (`1e24edf`) — the daemon precedent
and the shell's stores — plus the constraint check.

## Lane A — what exists

| Finding (file:line) | Where it goes |
|---|---|
| The daemon already owns settings files this way: `distillation_handlers.go` — `distillationPath()` = `$ZBOT_HOME` (else `~/.zbot`) + `config/distillation.json`; GET reads fresh (a missing file → defaults), PUT decodes the generated `apigen.DistillationSettings`, validates against the configured providers, writes temp + `rename`; tests over `t.TempDir()` as the home with `httptest` (`distillation_handlers_test.go:17–55`) | the pattern to copy for `ui.yaml` |
| The contract style for such a pair: `/api/distillation` — `get` 200 schema, `put` requestBody + 200 + 400 `Error` (`contracts/openapi.yaml:1451–1481`); schemas are `additionalProperties: false` with `maxLength`/`enum` (`DistillationSettings:2425`) | the `UiPreferences` schema |
| The server's guard (`guard.go`, `server/AGENTS.md`): mutations need a JSON content type and a same-host Origin on the loopback bind — inherited by every new PUT | nothing to add |
| The frontend client wraps `fetch` around the generated types (`client.ts:951–966` for distillation: typed GET/PUT helpers that throw on `!res.ok`) | two more helpers, returning `null` on failure |
| The shell's preference stores: `layout.svelte.ts` (`left.{mode,lastShown,width}`, `right.{mode,width,tab}`; `expandedSteps`/`autoOpened` are view state) and `appearance.svelte.ts` (`theme`, `scheme`) — plain `$state` with setters, defaults 260/48/320/Graphite/System | `load()` / `snapshot()` per store |
| The measured viewport lives in `layout.setViewport` → `viewportW` → `$derived` widths only (workspace-panels rule) | the PUT body must never carry it (a test) |
| e2e contracts to keep: `shell.spec.ts` "offline shell … no persistence" asserts `localStorage/sessionStorage/indexedDB/cookies` empty — the shell still writes no browser storage | unchanged |
| Specs to re-word: desktop-shell "Offline preview" ("reloading resets UI state and no … storage … written"), "Theme preview" ("without a network request or persistent write"); workspace-themes' "A theme applies everywhere without persistence" ("until a daemon-owned preference exists") | D-P6 |

## Lane B — constraints

| Finding | Disposition |
|---|---|
| Constitution: all persistent state under `~/.zbot`; contract-first; `CONTRACT_CHANGE=1` + `task codegen` before handlers | design §contract; tasks 1.1 → 1.3 |
| Local-first: no cloud, no remote state | a local file only |
| Channel-agnostic core: `internal/uiprefs` imports nothing above `domain`-level concerns (it needs only `os`/`yaml`); the handler imports `uiprefs` + `apigen` | go-rules dependency graph holds |
| Eventbus: a preference write is not an agent step/tool call/compaction — no emission obligation (and the server package is not an engine seam) | none |
| Backend engineering gates (`scripts/backend-gates.sh`): 500-LOC files, banned generic names, `ctx-ok:` markers on contexts, the test floor, AGENTS.md per package | `internal/uiprefs/AGENTS.md`; handlers small |
| The e2e suite runs with the daemon mocked; "reload restores" needs a stateful mock (a PUT stores, the next GET returns it) | tasks 2.2 |
| Decision-identity residual (workspace-panels signoff §6): the state response does not name its terminal event → the client orders by event time with a 500 ms grace | D-P5 folds `SessionState.intent_analysis_event` into this contract pass |

## Not researched

No web lane: the pattern (a daemon-owned preferences file behind a typed
GET/PUT) is the repo's own; YAML/atomic-write mechanics are standard.
