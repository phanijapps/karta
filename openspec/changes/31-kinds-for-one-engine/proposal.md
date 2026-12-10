# 31 — prompt kinds for one engine

## Why
With one engine the engine-prefixed section keys are noise: `eino.tools` (typed tools — gone), `eino.protocol`, `eino.ward_step`, `eino.roster`; and `einohand.protocol`/`einohand.budget` say "einohand" where "the engine" is the only one. The owner edits these files; they should read as what they are.

## What
- The seeded kinds lose the eino-only lines (`eino.tools`, `eino.protocol`, `eino.ward_step`, `eino.roster`) and the prefix on the rest: `protocol: hand-research.md`, `budget: $budget`, `ward_step: $karta_ward_step`. `quick_chat` keeps its lines minus the roster.
- `migrateResearchKind` (content-matched, mode kept) carries a home's shipped kind forward once; an owner's edit is never touched. `tools.md` and `research-protocol.md` stay on disk (owner files) and are simply unlisted.
- The `sysprompt` grammar's `engine.` prefix: kept (tested, harmless) — or removed here if trivially dead. Decision in design.

## Depends on
30-one-engine.

## Not in this change
`task_analysis`/`intent_analysis` (38), the `<skills>` rows (34).
