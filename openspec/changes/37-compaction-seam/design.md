# 37 — design

## D1 — The seam lives in the shard the engine already asks
`shards/engine/compaction` holds `CheckRequest`; the interface, the request shape and the registry join it there. The engine imports the shard's types and keeps none of its own; the composition root wires a mapping (`Deps.ContextPolicyFor`), nil = the input guard over `InputBudget`.

## D2 — The request is what the guard measured
`Request{Model, Limit, Bytes}`: the model id, the input ceiling (0 = unknown) and the serialized messages plus the tool definitions — never a token guess. Every send asks, known limit or not: the policy decides what an unknown limit means (the guard: nothing to refuse).

## D3 — One method, three callers
`Engine.checkRequest(provider, modelID, limit, msgs, tools)` is the only place a request is refused before the provider; the main loop, the checkpoint and the finish request call it. The refusal text and the `agent_step` event it emits are unchanged.

## D4 — Mapping by qualified name, read at boot
`PoliciesFromConfig` reads `compaction.freehand_models` in sorted order; a model gets the policy named for it when that policy is in `KnownPolicies()`; a name that is not yet a policy is logged once naming the key, the model and the name, and the guard applies — the owner's later policies join `KnownPolicies()` without another config change.

## D5 — Later
A policy with `Compact(history)`; the choice made per model at runtime (a model asking for it, a meter threshold); the chat plane's history window. None of it is here: the seam is what makes it a policy away.
