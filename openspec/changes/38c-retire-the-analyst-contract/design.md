# 38c — design

## D1 — Retired rows stay, and never replay
The replay (`dbSessionEventsPage`, paged by the store cursor — the last row read, delivered or skipped — while `replay_done` names the last frame delivered) skips the four `analysis_*` kinds and the legacy `intent_analysis` one: an older home's rows are its history, kept in the database, never sent. The state reads no analysis; a research session's original intent is its goal and whether an analysis was recorded (`analysis_availability`), as before.

## D2 — The wire carries no payload
`TimelineEvent.IntentAnalysis` and the SSE frame's `intent_analysis` are gone from the contract; the daemon's `sseEvent` has no such field, so nothing can leak one. The domain type stays (the store's row and the wrapper's advisory text for a session analyzed earlier).

## D3 — Run details, not Task Analysis
The chip and its popover were the analyst's; their telemetry half was not. The chip now reads "Run details"; the popover keeps the run's model, the original research purpose, the goal plan and the provisional progress. The context panel loses the analyst's trail and the "skills in use" list (it was the analysis's recommendation). The session entity loses its decision-ordering machinery (identity, stamps, epochs) — nothing orders decisions any more.

## D4 — The tests that went with the surface
Seven decision-ordering specs and one stale-decision spec had no subject left; the specs that used the chip's text as a "session loaded" signal now read "Run details"; the conformance tag `events.opens` stays on its test, retitled. No new UI tests (the owner's rule).
