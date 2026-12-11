# 37 — the compaction seam (F3)

## Why
Compaction policies are a backlog item; the owner wants the choice made per model at runtime later. Today the hand loop has one policy, inline: the input guard (`CheckRequest`, a byte estimate against the model's input limit) called at three places. A policy added later would have to be threaded through all three by hand.

## What
- `compaction.ContextPolicy` — `Check(Request) error` today; `Compact(history)` joins with the first policy that has one. The input guard moves behind it unchanged as `InputGuard`.
- `compaction.Policies`: a model (`provider/model-id`) → its policy; every other model gets the default (the input guard). `KnownPolicies()` is the set `compaction.freehand_models` may name — today the input guard alone.
- `compaction.freehand_models` in config (`provider/model-id: policy`): read at boot; a name that is no policy yet is said once and the guard applies. Keys and names are validated.
- The loop asks the policy before every send — the main request and the two tool-free ones (checkpoint, finish) — through one method; `nil` wiring is the guard.
- No behaviour change: the seam is tested by routing one model to a second (fake) policy.

## Depends on
19-einohand (the guard), 33 (the tool-free requests).
