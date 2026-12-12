# 41 — MCP HTTP servers in runs

## Why
A server configured with a URL (the streamable HTTP transport) imports, tests and enables cleanly, and no run ever gets its tools. The registry loads three manifest variants — stdio (`command`), streamable HTTP (`url`) and dual-transport — and the connection probe dials each declared transport; the runtime executor that gives a run its MCP tools manages only stdio servers (`shards/tools/mcp/executor_build.go` skips every spec without a command; its comment says "http transports … stay off v1"). Measured on the owner's home on 2026-12-12: `tavily-search` (`url:`) is enabled and its Settings test lists its tools; in a research run `karta mcp tools tavily-search` answers "(none — the server is not configured, or not offered to this run)", and the boot log carries no `mcp exec` line for it.

## What
- **Every declared transport runs.** The executor dials a URL server with the streamable HTTP transport, as the probe does; a dual-transport server (a command and a URL) runs over its command. The server is then managed exactly like a stdio one: its tools are offered to runs, a changed endpoint restarts it, a dead session re-dials on the next call with the same backoff, and every call keeps its deadline.
- **A URL's secrets stay secret.** A URL may carry a credential in its query (Tavily's key does): it is never written to a log or an error, and the server's restart identity hashes the endpoint without its query — a rotated key re-authorizes the same tools, a changed host or path is a new server.
- **Discovery and runs agree.** `karta mcp tools SERVER`, the research prompt's MCP section (36) and a `karta mcp call SERVER TOOL` all see a URL server's tools.

Backend only: no UI change (Settings already shows the transport kind), no contract change.

## Not in this change
- **The SSE transport.** The import treats `sse` as deprecated and maps it to the streamable HTTP URL; the executor does the same. A server that speaks only the retired SSE transport fails with the same typed connect failure the probe gives.
- **HTTP headers on a managed manifest.** The import warns they are unsupported; a URL server needing header authentication is out (a URL query, as Tavily's, is in).
- **`GET /api/mcps` returns a URL server's URL, query included, to local clients.** Pre-existing; recorded in `design.md` as a follow-up (it needs a contract change).

## Depends on
36-mcp-in-the-first-prompt (the prompt's MCP section reads the live inventory), 20-shell-by-default (the run bridge carries `karta mcp call` from scripts).
