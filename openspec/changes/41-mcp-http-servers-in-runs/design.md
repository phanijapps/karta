# 41 — design

## D1 — One roster, two dials
`NewExecutorFromSource` keeps every enabled server that declares a command or a URL. `start` picks the transport once, from the spec: a command when there is one (the import's rule — "the fields win", and a dual-transport server's command is the one the operator named), else `mcp.StreamableClientTransport{Endpoint: url}` — the dial the probe already makes (`daemon/mcpprobe/probe.go`). Everything after the handshake is shared: `ListTools`, the generation, the backoff, the dead-session re-dial.

**Alternatives.** Trying both transports as the probe does — doubles the cost of every failed start and makes which transport a run used depend on timing. A process bridge (`npx mcp-remote <url>`) as a hidden command — spawns a Node process per server, and needs `npx` on the host; it remains the operator's manual workaround, not the engine's.

## D2 — Identity without the secret
`specGeneration` (the digest that authorizes a server's tools across restarts and re-dials) adds the endpoint as `scheme://host/path` — never the query, never userinfo. A rotated key keeps the same generation: the tools did not change. A changed host or path is a different server. `sameServerSpec` keeps comparing the full spec in memory (a changed key is still a spec change that restarts the session, so the new key is used). `WithCapabilities` and the liveness checks require a command OR a URL where they required a command.

## D3 — Redaction at the edge
Errors from an HTTP transport echo the endpoint — the Tavily key with it. One helper, `scrubEndpoint(spec, err)`, runs a single-pass replacer over an error's text before it reaches a log line, a `tool_failed` result or an event payload: the URL as configured or quoted becomes its label (no query, no userinfo); the query and the userinfo go wherever they appear, a redirect to another host included; a long query value or a password is redacted on its own. One pass, most specific first: nothing is re-matched inside a replacement, and a short value (`v=1`) never rewrites the text around it. The start-failure log and the call path's re-dial both pass through it; a command-dialled server's error is never touched (review round 1, P1-2).

**Alternatives.** Redacting at the logger — the error text is also what the model reads in a tool row; the seam is where the error is produced. Refusing URLs with a query — Tavily's manifest format puts the key there.

## D3b — The network's waits are bounded
The SDK's streamable client detaches the dial's context, and (by default) opens a standalone SSE stream after the handshake with its own retries — a stalling endpoint could hold a start past `DefaultDeadline`, and with it a Settings mutation or a run's `Tools()`, indefinitely (review round 1, P1-3). A URL server is therefore dialled with no standalone SSE stream (`DisableStandaloneSSE`: server-initiated notices are not relied on — the next call is the probe, as for stdio; its list-changed handler is not registered either, since the handler would start the SDK's own detached listener), no SDK-internal retries (`MaxRetries: -1`: the executor owns the backoff), and an HTTP client whose waits are bounded with one owner (`urlClientMu`): the dial and the handshake by the start's deadline, the first byte of a response by a CALL's deadline — never the start's (review round 2, P1-1: a ten-second first-byte bound would cut off every slow hosted search), and never `http.Client.Timeout`, which would cut a long call. Every request the SDK makes for a start or a call carries that operation's own context as well; the bounds stand for the requests it makes on its own.

## D4 — Liveness of a network server
An HTTP session dies differently from a process: a 5xx, a timeout, an expired session id. The call path already treats a failed `CallTool` as a dead session — dropped under the lock, re-dialed on the next call — and the start path backs off; both are kept as they are. No health poll: the next call is the probe, as for stdio.

## D5 — What a client sees
`GET /api/mcps` lists the URL as configured, query included (the registry has always returned manifests as they are). Recorded as a follow-up: hiding a URL's query from the API and the Settings UI needs a contract change and a decision on how the probe re-reads the key.

## D6 — Verification
Unit tests in `shards/tools/mcp` against a streamable HTTP MCP server started by the test (`mcp.NewStreamableHTTPHandler` over `httptest.Server`) — the SDK's own server side, no network. One product conformance scenario drives the real binary: a URL server added through the API, a research run calling it over `karta mcp call`, the tool's output in the transcript. Then the owner's home: `tavily-search` in a research run, with the daemon log checked for the key.
