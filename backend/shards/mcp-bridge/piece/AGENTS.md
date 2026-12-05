# mcpbridgepiece

The MCP retrieval plane as a compose piece: configured stdio MCP servers
kept connected so their tools run LIVE in root runs and quick chat.

**This piece owns real OS resources.** Each managed server is a child
process the MCP SDK spawned. Until this piece existed they lived until the
daemon exited — the plane was wired with a daemon-lifetime context and had
no Off.

- **On**: build the executor over the live registry's MCP manifests
  (stdio only; http transports and disabled servers stay off v1), refresh
  (connect + list tools), publish on the `"mcp"` slot. The executor's
  `BaseCtx` is the piece's own lifetime ctx, which the plate cancels at
  unload — replacing the daemon's `context.WithoutCancel`.
- **Off**: `Executor.Close` — terminate every session, and with it every
  child process. Idempotent. (`Close` was added to `mcpclient` for this;
  the executor already tracked every session and just never closed them
  together.)
- **Needs**: the registry slot. No Configure seam — the executor's
  construction is small and IS the recipe.

The root binds the published executor to the engine (`SetMCPTools`,
`SetMCPAdmission`) and the chat plane after mount — consumers, not lifecycle.

Tests build the real stdio echo server, mount the piece against a real
manifest on disk, observe the child process through `/proc`, and assert it
is **gone after unmount** — the plate's most concrete lifecycle proof.
