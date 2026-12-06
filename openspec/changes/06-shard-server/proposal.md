# Proposal

## Why

The HTTP/SSE surface is the last big unit before a product can exist: the
contract (`contracts/openapi.yaml`, 47 paths) is the single source of truth
for the daemon, and until something implements it in the new tree, nothing
can drive a run, read a session, or stream the Timeline. It goes after the
shards because its handlers name nearly everything — and this proposal is
where three things the goal doc left open or got wrong are settled, each
forced by evidence from 03–05.

## What Changes

- New module `zbot/shard/server` at `shards/server/`: the contract's
  handlers (chi + oapi-codegen, copied from `backend/zh/server`, 12.7k
  LOC), the generated `apigen` (regenerated in place by `task codegen`),
  and the harness services its handlers name — `chat` (833), `skillhub`
  (1.1k), `mcpimport` (540), `scheduler` (289), `uiprefs` (274) — copied
  by reference as the oracle finds their callers. ~17k LOC.

### Decision 1 — the server is a SHARD, not `zh/server` (goal doc corrected)

The goal doc places the HTTP surface in `zh/server`. That is impossible
under the constitution as applied in 04 and 05: the server imports
`github.com/go-chi/chi/v5` and `github.com/oapi-codegen/runtime`, and zh
is stdlib-only — the same rule that exiled `textutil` to the memory
shard (04) and the kernel to the engine shard (05). A shard is where a
third-party import lives. The server's cross-shard needs become
**contracts in `zh/domain`** (stdlib-only interfaces) with the engine
shard's implementations bound at the root.

### Decision 2 — `mcp-bridge` is retired; MCP is part of tools (goal doc corrected)

The goal doc lists a fourth shard, `mcp-bridge`. The donor's
`backend/shards/mcp-bridge` is 1,149 LOC, and 03 already copied its
provider path into `shards/tools/mcp` (`executor.go`, `resolve.go`,
`live_identity.go`, `close.go` — the part that turns MCP servers into
tools, mounted by the tools piece). What remains is (a) a second compose
piece the donor needed only because it had split MCP out — redundant
with `shards/tools/piece.go` — and (b) the **probe** (`GoSDKProber`,
287 LOC: "test this MCP server config"), whose only caller is the server.
(a) is deleted by omission; (b) is copied **with the server** here, as
its caller arrives. There is no fourth shard.

### Decision 3 — ward endpoints stay in the contract, gated by the `"wards"` slot

The goal doc's open "slice-7 contract split": do the ward routes
(`/api/wards`, `/api/wards/{name}`, `/api/wards/{name}/warden`,
`/api/sessions/{id}/leave-ward` — 4 of 47 paths) stay in the contract or
move to the product, so a product without wards does not advertise them?
Both, without splitting the contract: the routes stay in
`contracts/openapi.yaml` (the daemon's full surface), and the server shard
mounts them **only when the `"wards"` slot is bound**. Unbound → the chi
tree has no `/api/wards` route → 404; bound → mounted. That is the
any-combination guarantee applied to the API, and it needs no second
contract.

### How the server gets the kernel

The handlers call `store` (22 imports), `providers` (14), `registry` (9),
`config` (4) — all in the **engine shard** since 05. A shard may not
import another shard (rule 6.2), so the compiler oracle carves exactly
the methods the handlers call into `zh/domain` as interfaces
(`SessionStore`, `ProviderCatalog`, `RegistryReader`, …), stdlib-only,
and the composition root binds the engine shard's concrete types to them.
This is the "store contract split" the operator asked about, done by
reference rather than by design. The server takes the engine, store,
providers, registry and chat as **Deps values** (05's recorded reason:
the root resolves them in a fixed order); **wards are the one slot**,
because unbound-wards is the guarantee.

### NOT in this change

`apiclient` (21k generated client — it belongs to the clients, i.e. the
product) and `apiconformance` (it drives a REAL daemon binary, so it
arrives with the composition root). `agent-jk`. Deleting the donor.

## Impact

- New: `shards/server` (+ its `boundary_test.go`, AGENTS.md per package).
- `zh/domain` grows by the kernel interfaces the handlers name — purity
  holds (interfaces are stdlib-pure); zh stays four packages.
- `shards/tools` gains nothing (MCP is already there).
- `contracts/openapi.yaml` unchanged; `task codegen` writes
  `shards/server/apigen/gen.go`.
- Docs: `docs/architecture/goal-repository-layout.md` (server → shard;
  `mcp-bridge` retired; intent is in the engine shard), root `AGENTS.md`
  Repository Map, go-rules 6.2 enforcement list.
- Risk: high — the largest single copy yet, and the ward-seam growth
  (the API's ward deletion, constitution rule 1) must stay a product
  concern behind `domain.WardVault`.
