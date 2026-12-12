# 40a — delegation, the verb

## Why
A research run is told to delegate — the shipped and the owner's `role.md` say "delegate to specialist agents" — and cannot: delegation left with the eino engine (30) and never came back. On 2026-12-11 a research run on the owner's home probed `karta help agent` and `karta help delegate` four times, wrote a review brief for the adversarial reviewer into the ward, did the review itself, and reported "No subagent ran". `delegate` sits in `laterVerbs`; `delegation.max_depth` and `max_parallel_children` are parsed and read by nothing; the driver starts one root execution per session and has no fork point.

## What
- **The verb family.** `karta delegate run --agent NAME -- TASK` starts a specialist and returns its id; `karta delegate wait ID [--timeout SECONDS]` returns its answer; `status ID` its state; `cancel ID` ends it. The verbs are capabilities on the seam — hooks see them under `delegate_run` &c., an agent's `tools` allowlist may exclude them, the rows and frames carry the inner names — offered only to a research root while `delegation.max_depth` is above 0. A child, a Quick Chat send, a run under a zero cap: none is offered them.
- **A child is an execution in the parent's session.** Same session row, `parent_id` = the root's execution, the agent it ran under, its task. Its context is its agent's body and the task — never the parent's rows; the parent's own history stops at its execution's rows. It runs on the same loop, meter and context policy, with a small step budget and no checkpoint.
- **One lifetime.** The child runs while the parent goes on; a wait that times out leaves it be; cancelling or ending the parent cancels and joins its children, and every child's completion precedes the parent's terminal frame. A restart marks an unfinished child `interrupted`; it is never rerun.
- **On the Timeline.** `delegation_started` and `delegation_completed` (the existing kinds and payload) under the parent; the child's frames attributed to its execution and agent and nested under the delegation; the parent's stream carries them. The chat stream nests the child's steps under the call that started it.
- **Discovery.** A root that may delegate is told so in its prompt, and `karta help delegate` lists the agents it may delegate to.

## Depends on
30-one-engine (the one engine), 39-one-context-policy (the history is built once per run), 33-model-decided-budget (a child asks no one for more).
