# 40a — design

## D1 — The verb, not a second tool
The owner's rule since 18 is one model-facing tool definition (`bash`); a `delegate_*` tool would be on every request of every run and break the property product conformance checks. The verbs ride the one tool like every other capability, and the weakness of verbs — the model finds them only through `karta help` — is answered the way 35c answered it for skill search: a standing line in the prompt of a root that may delegate, and `karta help delegate` listing the agents. A tool returns if runs measurably fail to delegate with the verb.

## D2 — A child is an execution, not a session
`store.StartChildExecution` inserts an `executions` row with the parent's `session_id`, `parent_id`, the agent and the task, stamped with the daemon's lifetime. One session's Timeline holds the whole run; the Context panel's card, the execution-state surface and the orphan sweep read it like any other execution. The public `RunGoal` is not the entry (it reopens the root row): `startChild` builds the child's `driveInput` and starts the same `drive` loop on it.

## D3 — Context isolation, both ways
The child's system prompt is its agent's body plus a footer that says its final message is returned verbatim; its first row is the task. `Engine.history` now keeps only the run's own execution's rows: the child never reads the parent's, and the parent's next turn never reads the child's — only the answer `wait` returned, as a tool row of the parent's own. Without this filter every delegated child's task and tool output would have entered the parent's next request.

## D4 — One lifetime, two clocks
The child's context is its parent run's (`WithoutCancel(parent)`, `AfterFunc` propagating the parent's end) — never the bash call's: `run` returns at once, a `wait` is bounded by its `--timeout` and by the call itself and never cancels, and the parent's exit sequence closes admission, cancels what still runs and joins every child before its terminal frame. A supervisor goroutine forwards the child's frames to the parent's channel and records `delegation_completed` once the child's exit sequence closed. The children cap (`delegation.max_parallel_children`) refuses a further launch as `busy` rather than queueing it.

## D5 — The seam, and typed refusals
`delegateVerbs` in the dispatcher turns the words into the verbs' arguments; `runInner` executes them under the inner names, so hooks, allowlists and the durable rows apply as to any capability. What the model can get wrong comes back as a refusal it can read: an unknown or undescribed agent (the list of the agents it may use), a child id that is not this run's, a missing task or id, a run that may not delegate (`not_available`), a run at its cap (`busy`).

## D6 — Bounds, and what v1 leaves out
A child: 8 steps, 20 model calls, no checkpoint (it answers at its bound), the parent's resolved model (an agent's `model` pin is ignored in v1), its agent's `tools` allowlist intersected with the parent's effective inventory, never a delegate verb. `wait` returns at most 8 KiB of the answer. Left for 40b: `karta delegate read ID` paging, launch-occurrence dedupe. Left for 40c: `parent_id` over SSE and id-based grouping in the UI, the shipped prompts' dead `delegate_to_agent` text, nesting children under a raised cap.

**Alternatives.** A synchronous `karta agent run` (the parent blocks; the child is bounded by the bash call) — simpler, and it cannot run a review in the background while the parent works. A detached process (FreeHand has no sub-agent tool) — no Karta-owned lifetime, no events, no cancellation.
