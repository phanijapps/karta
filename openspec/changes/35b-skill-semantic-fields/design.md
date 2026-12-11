# 35b — design

## D1 — The writer is the registry's; the model is boot's
`registry.SemanticWriter` knows the index, the prompt, the answer and nothing about providers: `Pick func() (model, whyNot)` and `Ask func(ctx, model, prompt) (text, tokens, err)` are its seams (with `ReadFile` and `Logf`). Boot names the model — `modelrouting.CheapestConfigured` — and places the call through `providers.ChatClient` with the credential resolved per call (`ResolvedLookup`). No engine, no eino, no session, no event: this is maintenance, not an agent step.

## D2 — Once per skill version
An in-memory `attempted` set keyed by content hash, claimed under one lock; a changed hash is a new version. The index file is the durable cache across daemon starts (35's carry keeps the fields while the hash holds), so a restart costs nothing for a skill already described.

## D3 — Never on a request's path
`skillRowsFor` calls `Ensure(rows)`: a non-blocking check that some offered row lacks its meaning and was never asked about, then a background drain. One drain at a time — concurrent callers coalesce and their rows queue; the daemon's context stops it; a cancel is neither a failure nor a write.

## D4 — Rows seen after boot are merged
A skill installed since boot is added to the index by the drain that first sees it; an edited one replaces its older version (the same source and location, another hash) and starts empty.

## D5 — The choice, in order
`skills.semantic_model` when it names a configured model (the operator's word wins; one naming nothing configured falls through); else a local-tier model — free — with the smallest window (an unknown window last); else the lowest input price the model-metadata snapshot publishes for the provider's binding (a tie keeps name order). An embedding model never wins (it answers no chat); only the catalog entries of the configuration right now qualify (the fingerprint must match).

## D6 — The answer
Bare JSON, or a code fence with prose around it: `semantic_meaning` is required (cut to 400 runes); `usecases` is a list or one phrase (eight of 120 runes); anything else is a failure. No `max_tokens` is sent — providers name it differently — the bounds are the prompt, the timeout and the cut.
