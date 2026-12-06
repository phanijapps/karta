# shard/engine

The agent-engine shard: everything that turns a goal into a bounded,
observable run — the Eino adapter (the ONLY code that imports eino,
constitution: engine isolation), intent analysis and recovery, synthesis,
hooks, compaction, model routing, the resource index, and the system
prompt. Its own Go module (`zbot/shard/engine`), standalone (`GOWORK=off`).

## Boundary (rule 6.2, enforced)

Imports `zbot/zh/...` and itself — never another shard, never the product
(`agent-jk/`). The gate runs `go vet` + a `go list -deps -test` closure
check for every shard in `ENFORCED_SHARDS`; this shard is on that list.

What that forces, in practice:

- **Tools come in through `domain.Provider`.** The engine never names a
  builtin or an MCP tool's Go type. It recognises two engine-owned names
  (`karta_fetch_url` = its own `retrieval.Retrieval`, the `karta_*` goal
  tools it defines) and treats everything else as opaque.
- **Memory comes in through `domain.MemoryStore`.** Intent/recovery/index
  hold the contract; the memory shard implements it.
- **Wards come in through `domain.WardHost`.** The product owns the vault;
  the engine runs hosted sessions against the host's contract
  (`Active`, `Reenter`, `SourceIdentity`, the `With*` guards, `Tools`,
  `ActiveSection`). The "wards" slot is OPTIONAL: with no
  `WardProvider` bound, a goal run completes and no ward tools are
  offered (`TestAnyCombinationWards`).
- **Provenance is the store's.** A native fetch or ward read records its
  source identity (`WardSourceIdentity`) — the UNHOSTED identity when no
  ward is bound — and `zh/store` validates the shape.

## Layout

| package | responsibility |
|---|---|
| `eino` | the adapter: ADK + legacy loops, tool seam (PreToolUse → call → row → PostToolUse), approved-projection persistence, delegation + handoff, history policy and re-authorization, ward bridge |
| `intent`, `synthesis`, `hooks`, `compaction`, `sysprompt` | the engine's own capabilities |
| `modelrouting` | cloud/local/ward policy over `zh/providers` + `zh/registry` |
| `resourceindex` | mirrors skills/agents/MCP into the memory store for recall |
| `retrieval` | `karta_fetch_url`: bounded GET + per-session `SourceIndex` |
| `enginepiece`, `intentpiece`, `recoverypiece` | `zh/compose` pieces that mount the above |
| `seams` | cross-piece contract tests + the `contracttest` suite |
| `wardtest`, `memtest` | reference fakes for `WardProvider`/`MemoryStore` — non-test `.go` because other packages' tests import them |

## Verification

`cd shards/engine && CGO_ENABLED=1 GOWORK=off go vet ./... && go test -race -count=1 ./...`
(cgo: the Eino JSON library). The full `-race` suite is ~3.5 minutes.
