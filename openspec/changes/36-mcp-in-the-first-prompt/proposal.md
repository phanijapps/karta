# 36 — MCP servers in the first prompt (F5)

## Why
`karta mcp tools/call` work, but nothing tells the model which servers exist; it guesses. Minimal, by the owner's "don't boil the ocean".

## What
- One line per configured server in the first prompt (`name — purpose`, the purpose from the server's config description); verbs unchanged.
- Ward allowlists, results-on-disk, a semantic MCP index: future.
