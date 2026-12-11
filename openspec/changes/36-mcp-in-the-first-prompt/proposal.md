# 36 — MCP servers in the first prompt (F5)

## Why
`karta mcp tools SERVER` and `karta mcp call SERVER TOOL` work, and nothing tells the model which servers exist: the one engine binds one tool definition per request (`bash`), a verb's description is in `karta help`, and the research kind had no MCP section — the model guessed. The owner: "as long as MCP can be used I am ok — don't boil the ocean."

## What
- The research kind gains `mcp: $mcp`: the configured, enabled servers, one line each — `name — purpose` — under a first line that says their tools are reached through `karta`, and a last line naming the two verbs (unchanged). No servers: no section.
- The purpose is the operator's new `description:` line in the server's manifest; without one, a summary of the tools the live roster offers under the server (`9 tools: brave_web_search, …`); a server whose tools are not offered says `no tools listed for this run`.
- A home whose research kind still carries the shipped dynamic tail gains the line once, at the end; an owner-shaped file is never written (the owner adds `- mcp: $mcp`).
- Not here: Quick Chat (it offers MCP tools as native tool definitions — unchanged), ward allowlists, results on disk, a semantic MCP index.

## Depends on
31-kinds-for-one-engine (the grammar and the carry), 35c (the `<skills>` pointer this follows).
