# 37 — the compaction seam (F3)

## Why
Compaction policies are a backlog item; the owner wants the choice made per model at runtime later. Today the hand loop only has the input guard, inline.

## What
- A `ContextPolicy` the hand loop consults before each send: `Check(request) error` and, later, `Compact(history)`. The input guard moves behind it unchanged; a registry maps a model to a policy (`compaction.freehand_models` in config, read but unused until a policy exists).
- No behaviour change; the seam is tested by routing one model to a second (fake) policy.
