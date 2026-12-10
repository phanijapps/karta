# 31 — design

## D1 — No engine prefixes
`sysprompt`'s key grammar is `name[!]`. `Section.Engine`, the renderer's engine and the "skip for another engine" rule are gone; a prefixed key is a typed load error naming the line — so a home whose kind still carries one fails at boot with the line in hand, unless the migration (D3) carried it first.

## D2 — The shipped kinds
`research`: `role!`, `soul`, `os`, `method`, `protocol: hand-research.md`, `budget: $budget`, `context: $recall`, `task_analysis: $task_analysis`, `ward_step: $ward_step`, `skills: $skills`. `quick_chat`: `role!`, `soul`, `os`, `method`, `context: $recall`. The wrapper supplies `ward_step` with the engine's own verb (`karta ward use …`, the old `KartaWardStep`, now `WardStep`); eino's `WardStep` is gone. The roster machinery is gone whole — `WithRoster`, `RosterNames`, `ToolRosterMarker`, `RenderRoster` and the chat plane's registry seam.

## D3 — The migration is line by line
`migrateOneEngine` runs over the three kinds on every boot: eino's lines go (`eino.tools`, `eino.roster`, `eino.ward_step`, and the shipped `protocol`/`eino.protocol: research-protocol.md`); `einohand.*` loses its prefix; a key lands once — when two lines would share one the engine's own wins, in place; the shipped header's engine sentence is dropped by content; then — the research kind only — the engine's protocol comes back after the last static section before the first dynamic one (a run of comments kept above it) and the budget after the protocol, wherever it sits. Any other engine-prefixed key is left for the parser to refuse by name. A file in which nothing moved is never written; a rewritten one keeps its mode, crash-atomically. This replaces 20's and 28's exact-shape migrations (superset) and covers an owner's selection that 27 translated with prefixed lines.

## D4 — Not in this change
`tools.md` / `research-protocol.md` keep seeding (owner files, listed by no kind; the 15 upgrade machinery stays) — 38 retires the seeds with the analyst's prompt seeds (its `tools.md`/`research-protocol.md` lines are eino's protocol, contradicting `hand-research.md` if an owner re-lists one). `task_analysis` stays until 38. `Capability.Title/Prompt/Descriptions` and their two helper methods (`Describes`/`Description`, deleted) — the roster's sources — have no production reader now; they go with 38's seed retirement or the skill index (34), whichever first.
