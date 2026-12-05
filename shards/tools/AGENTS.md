# shards/tools

The tools shard: the built-in tools and MCP tools composed into one
`domain.Provider` and published on the `"tools"` slot. The first real
shard and the proof the plate works — it imports `zbot/zh` and itself,
nothing else, and a consumer obtains the tools through the slot without
importing this package.

- `core/` — the built-in tool provider (`clock.now`, `echo`) and
  `HasStableBuiltin`. Copied by reference from the donor's `tools/core`.
- `mcp/` — the MCP sub-provider: stdio servers kept connected, child
  processes owned and killed at Off. Needs a `"registry"` slot for the
  manifests. Copied from the donor's `mcpclient` (provider path only).
- `piece.go` — the Piece: composes builtins + sub-providers via
  `domain.Multi`, publishes on `"tools"`. The binding is a scope effect;
  undo is nil.

**Not here, on purpose:** `Retrieval`/`SourceIndex` (the engine's fetch
machinery — 05 copies them where their callers are); `wardtools` (a
product concern — agent-jk); anything skill-related (skills reach the
model through the engine: prompt injection and the `karta_skill` tool —
see the proposal's dated correction); the MCP probe path (the server's).

`core/boundary_test.go` enforces rule 6.2 on the full closure.
