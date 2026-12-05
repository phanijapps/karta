# Tasks

Copy by reference from the donor (`backend/shards/tools/core`,
`backend/zh/skillhub` skill-loading half, `backend/shards/mcp-bridge/
mcpclient`): a function enters only if the provider being built calls
it. `wardtools` is NOT copied (product concern → agent-jk). Per commit:
`go build ./... && go test -race ./...` green in the shard; the boundary
test green.

## 1. The module and the core provider

- [ ] 1.1 `shards/tools/go.mod` (module `zbot/shard/tools`), `core/`
  with `AGENTS.md`, the built-in tools, and a `boundary_test.go` that
  asserts the dependency closure contains only `zbot/zh/…` and
  `zbot/shard/tools/…`. Add to `go.work`.
- [ ] 1.2 `piece.go`: the `Piece` (Name "tools", Needs nothing, On builds
  the provider, publishes on the `"tools"` slot, undo = withdraw). Tests:
  mounts, publishes, a consumer piece reads `.Tools()` through
  `view.Value` with no import of the shard; unmount runs once.

## 2. Skills and MCP as sub-providers

- [x] 2.1 `skills/`: **NOT copied — the premise was wrong, and the
  measurement says so.** There is no skill *loader*. `zh/skillhub` is the
  skills MARKETPLACE — an HTTP index client, an archive/repo staging
  store — a server concern this change excludes, consumed only by
  `main.go` and `skillhub_handlers.go`. Skills reach the model through
  the ENGINE: prompt injection (`{{.Skills}}` in the intent analyzer; the
  registry's `Skills` in `contextbudget.go`) and the `karta_skill` tool
  the engine itself defines (`shards/engine/eino/contextbudget.go:62`).
  Both belong to 05, where their code and the registry they read live.
  Copying a "skill provider" here would have been a copy made to match
  the proposal's wording rather than the donor's shape.
- [ ] 2.2 `mcp/`: the MCP client + `Executor` as a tool provider
  (stdio servers, `Close` killing children — copied with its
  `/proc`-observing test). **Needs** a `"registry"` slot for manifests;
  with no registry mounted, the shard still activates with core + skills
  (MCP contributes nothing). Tests: child process gone after unmount.

## 3. Seal

- [ ] 3.1 Boundary gate for this shard turns **enforcing** in
  `scripts/backend-gates.sh` (6.2 for `shards/tools` only, via an
  allowlist of shards still in progress). `deadcode -test` → 0 for the
  shard. `zbot-reviewer` read-only; fix P0/P1; record P2s.
