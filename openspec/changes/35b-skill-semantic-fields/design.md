# 35b — design

## D1 — The writer is the registry's; the model is boot's
`registry.SemanticWriter` knows the index, the prompt, the answer and nothing about providers: `Pick func() (model, whyNot)` and `Ask func(ctx, model, prompt) (text, tokens, err)` are its seams (with `ReadFile` and `Logf`). Boot names the model — `modelrouting.CheapestConfigured` — and places the call through `providers.ChatClient` with the credential resolved per call (`ResolvedLookup`). No engine, no eino, no session, no event: this is maintenance, not an agent step. Boot starts the first drain after `mountEngine` has restored the catalog (the pick reads it per drain); a model that qualifies only later — a first refresh, a new snapshot — is picked up by the drain a run's rows start.

## D2 — Once per skill version
An in-memory `attempted` set keyed by content hash, claimed under one lock; a changed hash is a new version. The index file is the durable cache across daemon starts (35's carry keeps the fields while the hash holds), so a restart costs nothing for a skill already described. A claim is kept through a failure of any kind — including a failed index write, whose fields are cleared so a later write cannot land them uncounted.

## D3 — Never on a request's path
`skillRowsFor` calls `Ensure(rows)`: a non-blocking check that some offered row lacks its meaning and was never asked about, then a background drain. One drain at a time — concurrent callers coalesce and their rows queue; the exit is one critical section with the queue check, so rows queued as a drain ends are seen by it or by the next one, never lost between; the daemon's context stops it (a writer built without one is no writer — go-rules 2.2: it starts no context of its own); a cancel is neither a failure nor a write. A person-only skill is never asked about; a shadowed one not while it is shadowed — nothing offers it.

## D4 — Rows seen after boot are merged
A skill installed since boot is added to the index by the drain that first sees it; an edited one replaces its older version (the same source and location, another hash) and starts empty.

## D5 — The choice, in order
`skills.semantic_model` when it names a configured model (the operator's word wins — a routed id may carry a slash, `openrouter/openai/gpt-4o`; one naming nothing configured falls through); else a local-tier model — free — with the smallest window (an unknown window last); else the lowest input price the model-metadata snapshot publishes (a tie keeps name order). An embedding model never wins (it answers no chat). Of the provider's binding, every vendor is asked for a price — a plan's endpoint may publish none while its sibling's entry does. Only the catalog entries of the providers configured right now qualify: an entry stamped by another configuration is stale; an unstamped one — every non-Ollama provider's listing — belongs to the provider it is listed under (round 1: requiring the stamp excluded every cloud provider, the owner's included).

## D6 — The answer
Every balanced `{…}` span of the answer — braces inside strings are not braces — is tried from the first to the last; of the objects carrying a `semantic_meaning` the LAST is the answer (a draft precedes it, "Actually:" introduces it; prose and thinking may hold braces of their own). `semantic_meaning` is required (cut to 400 runes); `usecases` is a list or one phrase (eight of 120 runes); nothing found is a failure. No `max_tokens` is sent — providers name it differently — the bounds are the prompt, the timeout and the cut.
