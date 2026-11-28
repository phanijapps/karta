# Findings — rail-peek

## G1 — adversarial review of the plan (zbot-reviewer, read-only, 2026-11-28)

Reviewed proposal / design / tasks / the delta against
`Sidebar.svelte`, `layout.svelte.ts`, `session.svelte.ts`, `App.svelte`,
the pinned tests (`workspace-panels.spec.ts:154–197`, `:697–812`),
`tests/helpers.ts` and `frontend/AGENTS.md`. No P0. Three P1 plan
defects, fixed in the plan before apply; every P2 dispositioned.

| # | Sev | Finding (evidence) | Disposition |
|---|---|---|---|
| 1 | P1 | Escape on an open hover-peek let the icon's tooltip pop back — `tipKey` (`Sidebar.svelte:65–69`) un-yields with the pointer still on the icon; breaks `:748` | **Fixed in plan**: the table's Escape row emits `dismissTooltip` (the same `dismissed` mark); delta scenario "Escape dismisses the peek" gains the AND |
| 2 | P1 | "The 29 tests stay as written" was a timing bet: the tooltip spec's hover + two `boundingBox()` round-trips (:704–718) can outlive 400 ms; `page.clock` is not a drop-in because the spec needs the 120 ms graces to FIRE (:730, :758, :806) | **Fixed in plan**: option (a) — that spec installs `page.clock` and steps `runFor(130)` at those three points, never past the intent delay on the ward; proposal now says "assertions unchanged" (tasks 2.2) |
| 3 | P1 | The transience proof was vacuous: `tests/helpers.ts:34–46` stubs every preferences PUT inside the page, so the context route's `puts` stays empty even if the shell PUTs on every open | **Fixed in plan**: 2.5 asserts `window.__prefPuts === 0 && window.__keepalivePuts === 0` (the stub's counters, `:30–43`) |
| 4 | P2 | The "extended" window Escape listener was dead while a peek is open (`if (!tipKey) return;`, `:103–104`) | Fixed: guard `!tipKey && !peekWard` |
| 5 | P2 | Requirement and table disagreed on focus-on-icon | Fixed: close on pointer-leave unless `overPeek` or `focusInside`; focus on the icon alone does not hold it; → reopens — in the table and the "Focus leaving" scenario |
| 6 | P2 | → was a no-op in the open phase | Fixed: idempotent (focus the first control) |
| 7 | P2 | Empty ward had "first session row" but no row | Fixed: first focusable control; "Start its warden" first |
| 8 | P2 | Two grace timers for one pointer (icon → peek trips both) | Fixed: one shared `cancelLeave()` |
| 9 | P2 | The rail-drop reset (:115–117) never cleared timers; a late intent could open a peek with a stale rect | Fixed: the reset names phase, timers, `overPeek`, `focusInside`, `peekAt` |
| 10 | P2 | Overscroll chained from the peek into `.sessions` (`:275`), tripping the scroll-close | Fixed: `overscroll-behavior: contain` on the peek's rows; containing-block comment at the render site |
| 11 | P2 | "SAME markup" copied the native `title` (`:212`) — a browser tooltip over the peek | Fixed: the shared snippet renders `title` only in the expanded block |
| 12 | P2 | Escape scenario contradicted itself ("without the pointer or focus moving … focus returns") | Fixed: reworded |
| 13 | P2 | "No request is made" over-broad (Start its warden is a POST; a row activation loads the transcript) | Fixed: "opening, dismissing or closing it makes no request and saves nothing" |
| 14 | P2 | "Passing pointer" could stall between two `mouse.move` calls | Taken as a test note (tasks 2.1: one `mouse.move(…, { steps })` per crossing) |
| 15 | P2 | Budget ledger lost its first entry (20→25) | Fixed: line 1 of the script's ledger |
| 16 | P2 | 30→32 entry: unsourced attribution, runs sorted not ordered, "crept ~1–2 s", "floor" | Fixed: `internal/hook` 1.06 s is MEASURED (per-package run, the package postdates the 28→30 raise); ui-preferences's ~0.2 s cites its signoff; runs in order; "~1–3 s vs 28.2"; "1.035 s with -race"; seven runs 29.1–31.1 s |
| 17 | P2 | Rule 4.3 omitted that the gate runs WITHOUT -race (3.1's race run is unbudgeted) | Fixed in go-rules.md and the script's header — the very misconception behind the handoff's wrong diagnosis |
| 18 | P2 (advisory) | Headroom 1.1 s (now 0.9 s on the day's max) vs the previous raise's 1.8 s, which still failed twice | Recorded in the ledger with the next move (shed fixed cost, not another raise); 32 stays within the operator's sanctioned 1–2 s — 33 is the operator's call |
| 19 | P2 | The table is a state machine — make it the unit under test; share the row markup | Taken: `reduce(state, event)` in `rail-peek-rules.ts` unit-tested row by row; `{#snippet wardRow}` shared by both surfaces |
| 20 | P2 | `peekH` was avoidable state with a one-frame jump | Taken: `peekPlace(iconTop, iconBottom, viewportH)` — hang from the top or bottom-anchor, no measurement |
| 21 | P2 | Reflow risk at 320 / 200 % described an unreachable state (no rail below 768; `:816`, `:833` assert count 0) | Taken: dropped the width cap; 3.1 asserts the 768 px case |

Reviewer questions it could not run itself, answered by the parent with
command output: the per-package timings (`internal/hook` 1.063 s,
`mcpclient` 4.81–5.37 s, `provider` 4.86 s) and `task budget:backend`
after the edit (30.3 / 30.3 / 30.3 / 31.1 / 30.3 s — all OK at 32).
