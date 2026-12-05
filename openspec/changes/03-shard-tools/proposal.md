# Proposal

## Why

The first real shard, and the proof the compose plane works: `tools` is
copied into a module that imports `zh/domain` and nothing else, mounts
on the plate, and publishes its tool provider on a slot. It is the
cleanest shard to start with — the donor's `tools/core` depends only on
`domain` — so the first end-to-end mount is proven here before the
engine's weight arrives.

## What Changes

- New module `zbot/shard/tools` at `shards/tools/`: `core` (the built-in
  tools and the tool set), `skills` (the skill-loading tool provider),
  `mcp` (the MCP client + bridge as a provider of tools). Copied from
  `backend/shards/tools/core`, `skillhub`'s skill-loading half, and
  `shards/mcp-bridge/mcpclient` — **only the code a tool provider
  needs**; the HTTP/settings surfaces of skillhub stay in the old tree
  until a harness proposal copies them.
- A `Piece` that publishes `domain.Provider` on a `"tools"` slot.
- **The seam that matters**: the shard's code SHALL NOT import the
  engine, memory, or wards. Anything the donor reached into (ward
  tools, `wardtools`) is **not copied** — ward tools are a product
  concern (agent-jk) and will be a separate provider of the same slot.

## Capabilities

### New Capabilities

- `shard-tools`: tools as a shard — core builtins, skills, MCP tools —
  provided on a slot, importing only `zh`.

## Impact

- **Code**: `shards/tools/` (~1,500 LOC copied from ~3,800 in the donor).
- **Boundaries**: rule 6.2 enforced for the first time:
  `go list -deps ./shards/tools/...` contains only `zbot/zh/…`,
  `zbot/shard/tools/…`, and stdlib/third-party.
- **Risk**: low for the shard; medium for what it deliberately drops
  (`wardtools`), which must be shown to be a product concern, not a
  tools-shard one.
