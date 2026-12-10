# 31 — prompt kinds for one engine

## Why
With one engine the engine-prefixed section keys are noise: `eino.tools` (typed tools — gone), `eino.protocol`, `eino.ward_step`, `eino.roster`; and `einohand.protocol`/`einohand.budget` say "einohand" where "the engine" is the only one. The owner edits these files; they should read as what they are.

## What
- The seeded kinds lose the eino-only lines (`eino.tools`, `eino.protocol`, `eino.ward_step`, `eino.roster`) and the prefix on the rest: `protocol: hand-research.md`, `budget: $budget`, `ward_step: $ward_step` (the engine's own verb). `quick_chat` keeps its lines minus the roster. The grammar has no engine prefix: a prefixed key is a typed load error.
- `migrateOneEngine` carries a home's kinds from the two-engine grammar line by line (eino's lines go, the `einohand.` ones lose their prefix, eino's shipped protocol yields to the engine's own with the budget beside it; an owner's other lines stay; a current file is never rewritten; a rewritten one keeps its mode) — one migration replacing 20's and 28's. The roster machinery (`WithRoster`, `RosterNames`, the marker, `RenderRoster`) leaves the kernel and the chat plane. `tools.md` and `research-protocol.md` stay on disk (owner files) and are simply unlisted.
- The `sysprompt` grammar's `engine.` prefix: kept (tested, harmless) — or removed here if trivially dead. Decision in design.

## Depends on
30-one-engine.

## Not in this change
`task_analysis`/`intent_analysis` (38), the `<skills>` rows (34).
