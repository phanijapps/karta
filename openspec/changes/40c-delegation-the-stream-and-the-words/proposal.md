# 40c — delegation, the stream and the words

## Why
40a and 40b brought delegation back and made its record whole; three things around it still spoke the old world's language. The events stream dropped `parent_id`, so a client could not nest a child's frames under their delegation although the contract always allowed it. The chat stream bound a child to its launch by agent name, so two children of one agent could nest under the wrong one, and an attributed root step could be swallowed by an open delegation; its command matcher did not know `read`. And the shipped `role.md` still told the run to call the retired engines' tools (`delegate_to_agent`, `respond`).

## What
- **The stream carries the parent.** A frame nested under another — a delegated child's frames under its `delegation_started` — carries `parent_id` live and replayed alike; a root frame carries none. No contract change: the field was always there.
- **The thread nests by id.** A `karta delegate …` bash call is named by its verb, `read` included; a child's steps bind to the launch whose result names its execution id before any agent-name match; an attributed root step is never another delegation's child.
- **The shipped role speaks the one engine.** It says `karta delegate run --agent NAME -- TASK`, `wait` and `karta help delegate`; no retired tool. A home whose copy is still the earlier shipped role gets the new one once (its own marker); an edited copy is never touched; a deleted one stays deleted; a fresh install seeds it directly.

## Depends on
40a-delegation-the-verb, 40b-delegation-the-record.
