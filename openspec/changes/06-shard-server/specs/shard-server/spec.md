# shard-server

The HTTP/SSE surface over the contract, as a shard.

## ADDED Requirements

### Requirement: The HTTP surface is a shard

The server SHALL be its own module `zbot/shard/server` implementing the
handlers generated from `contracts/openapi.yaml` (chi + oapi-codegen),
importing `zbot/zh` and itself only (rule 6.2). It SHALL NOT live in
`zh/` — it needs third-party HTTP libraries and zh is stdlib-only.

#### Scenario: The boundary holds on the full test closure

- **WHEN** `go list -deps -test ./...` is run in `shards/server` standalone
- **THEN** every `zbot/` path is under `zbot/zh` or `zbot/shard/server`

### Requirement: The kernel reaches the server through contracts

The handlers SHALL name the kernel only through interfaces declared in
`zh/domain` (stdlib-only), each carved by reference — a method enters an
interface only when a copied handler calls it. The concrete `store`,
`providers`, `registry` and `config` stay in the engine shard and are
bound by the composition root.

#### Scenario: zh stays pure and four packages wide

- **WHEN** the server shard is built against `zh/domain`
- **THEN** `zh/go.mod` has no third-party `require`, every zh package's
  `purity_test.go` passes, and zh has exactly `compose domain eventbus
  progress`

### Requirement: Ward routes are gated by the wards slot

The ward routes (`/api/wards`, `/api/wards/{name}`,
`/api/wards/{name}/warden`, `/api/sessions/{sessionId}/leave-ward`)
SHALL remain in `contracts/openapi.yaml` and SHALL be mounted by the
server only when the `"wards"` slot is bound. With no slot bound the
routes SHALL be absent from the router (404), never 500 or a stub.

#### Scenario: A product without wards advertises no ward routes

- **WHEN** the server piece is mounted with no `"wards"` slot bound
- **THEN** `GET /api/wards` is 404 and the chi routing tree contains no
  `/api/wards` pattern

#### Scenario: A product with wards gets the routes

- **WHEN** the server piece is mounted with a `"wards"` slot bound to a
  reference `WardProvider`
- **THEN** `GET /api/wards` answers 200 with the vault's roster

### Requirement: MCP is part of the tools shard

There SHALL be no `mcp-bridge` shard. The MCP provider path lives in
`shards/tools/mcp` (03); the MCP **probe** ("test this server config")
lives in `shards/server`, copied with its only caller.

#### Scenario: The probe arrives with the server

- **WHEN** the server's MCP config handlers are copied
- **THEN** the probe is copied into `shards/server` and
  `shards/` contains no `mcp-bridge` directory

## REMOVED Requirements

(none — the goal doc's `zh/server` and `mcp-bridge` lines are corrected
in `docs/architecture/goal-repository-layout.md` as task 1 of this
change; no main spec currently encodes them)
