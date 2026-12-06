# daemon

THE DAEMON — module `zbot/daemon`: the contract's HTTP/SSE surface
(`contracts/openapi.yaml`, 47 paths) over the harness, the services its
handlers name, the MCP probe, the ward-deletion coordinator. Delivered as
a LIBRARY (06): the headless `main.go` — the composition root, where every
shard's wiring converges — lands with `apiconformance` in 07.

## A third kind of unit (rule 6.4)

Not zh: the handlers need chi and oapi-codegen, and zh is stdlib-only.
Not a shard: the daemon sits at the TOP of the dependency graph — it
names the kernel (`store`, `providers`, `registry`, `config` — in
`shards/engine` since 05) and the engine (`eino`, `intent`) concretely,
and a shard may import neither. It is a **composer**, like a product,
minus the product: no UI, no wards of its own.

- MAY import `zbot/zh`, `zbot/shard/*`, third-party.
- Nothing below it may import it; only a product's `main` may.
- Enforced: `scripts/backend-gates.sh` rule 6.4 (both directions
  plant-falsified) and the AC one-shot's closure checks.

## Wards: a seam, and a gate

The handlers take `domain.WardVault`; the product implements it, the
engine shard's `wardtest` is the reference the tests bind. The five ward
operations are mounted only when a vault is bound — a product without
wards does not advertise `/api/wards` (absent from the tree, 404). Ward
deletion is the one vault write the constitution gives the daemon
(rule 1): `warddelete` stages the directory and commits through the store
in two phases.

## Layout

| package | responsibility |
|---|---|
| `server` | every contract operation; `apigen` (generated, pinned generator); `Routes`/`tree` with the ward gate |
| `chat` | the quick-chat conversation over the engine |
| `scheduler` | cron-scheduled runs |
| `skillhub` | skill install/management over the registry |
| `mcpimport` | MCP server config import (order-preserving token classification) |
| `uiprefs` | the daemon-owned shell preferences (`~/.zbot/config/ui.yaml`; written only by the daemon — rule 1) |
| `mcpprobe` | "test this MCP server config" — `domain.Prober` over the MCP SDK |
| `warddelete` | two-phase ward deletion (directory + sessions) |

## Verification

`task test:daemon` (vet + `-race`), `task lint:daemon`; the hygiene
ratchet measures `daemon/` in every row. `deadcode` over the daemon is
meaningless until a `main` exists (07) — it is a ROOT for zh/shards
reachability, not a subject.
