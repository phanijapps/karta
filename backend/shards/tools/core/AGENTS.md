# tools

Karta's tool seam: small named units with a description, a parameters
schema, and an exec function. The chat and engine layers consume tools
exclusively through `Provider` implementations; skills, MCP servers,
and subagent tools register additional providers later without consumer
changes. This package ships the two builtins (clock.now, echo) —
primitive functions of the daemon, not registry content.

- `MCPOrigin` in a result is host-only metadata for the exact live MCP
  process and tool; it is never model-facing provenance.
- `NativeFetch` is host-only dispatch metadata: the engine overwrites it
  after matching the actual tool against the run-owned retriever. A tool's
  self-reported value is never trusted.
- `ControlOrigin` is stamped by the engine from the dispatched concrete
  builtin, never accepted from the tool result itself. `HasStableBuiltin`
  recognizes only the builtins provider and immutable compositions; it is
  an identity check, not authorization for the builtin's input data.
- `WardRead` and `WardReadIdentity` are host-only dispatch metadata identifying
  the actual ward read tool and the run's host before IO. They do not mean the
  call succeeded or authorize reuse; the engine records an approved receipt
  only after a successful result and hook approval.
- `Tool` interface: `Def()` (name/description/params) + `Exec(ctx, args)`.
- `Provider` interface: `Tools()` returns the offerable set.
- `Execute` runs by name across a provider; unknown tools return a
  typed error result the model can see (never panic, never secrets).
- Pure stdlib; no internal imports below it in the graph.
- `Retrieval` is a goal-scoped, GET-only HTTP(S) tool with a total
  deadline, a shared per-host attempt limit, bounded redirects and a 1 MiB
  response cap. It returns source text (including raw HTML), not verified
  facts. It retries only transient network errors and selected gateway
  failures; rate limits and other HTTP failures are not retried.
