# Rebuild — sequenced proposals

A clean-slate rebuild, one unit at a time, each a fresh module in a new
worktree. Code is **copied by reference** from `backend/` (the donor):
a function enters the new tree only if the unit being built calls it.
Dead code is not moved because it is never copied. The donor keeps
building until the new tree runs the full conformance suite against a
real daemon — that is the day it replaces the old one.

Order is forced by the next shard's real imports, not by taste:

| # | Proposal | Unit | Why here |
|---|---|---|---|
| 01 | compose-plane | `zh/compose` | the contract every shard plugs into; core only — Register/Boot/Wire deferred until a shard needs them |
| 02 | kernel-domain | `zh/domain`, `zh/eventbus` | tools needs exactly this; the rest of the kernel waits for the shard that imports it |
| 03 | shard-tools | `shards/tools` | needs only `domain` — the first end-to-end mount |
| 04 | shard-memory | `shards/memory` | first shard with a real Off; consumes tools' slot |
| 05 | shard-engine | `shards/engine` + the kernel it names | the shard that imported four others; wards become a slot |
| 06 | daemon | `daemon/` — a third kind of unit above zh and shards (rule 6.4) | the HTTP surface, the harness services it names, the MCP probe, the ward-deletion coordinator — as a library; the headless main (the composition root) is 07; a COMPOSER (imports zh + shards), not a shard — chi/oapi-codegen are third-party and zh is stdlib-only; ward routes mounted only when a `WardVault` is bound; `mcp-bridge` retired (MCP is in tools) — **merged** |
| 07 | composition-root | `daemon/cmd/zbotd` + `daemon/apiclient` + `daemon/apiconformance`; `shards/engine/registrypiece` | the daemon's headless main (the donor's `zh/cmd/zhd` whole): THE composer; the generated client beside the daemon; the conformance suite drives the REAL new binary — the definition of "same behavior"; the 14 allowlisted entry points become reachable (allowlist → 3). Wards-less by decision (the vault is `agent-jk`'s) — **merged** |
| 08 | agent-jk | `agent-jk/{main,wards,wardtools}` + `daemon/boot` (the recipe as a library) | THE PRODUCT: the vault and the ward host/tools adapted to the seam (05/06) — its first real implementation; the recipe moves under `daemon/boot` so `zbotd` (wards-less) and `agent-jk` (with wards) are two thin mains over ONE recipe; with the vault bound every conformance scenario runs; the allowlist reaches its floor (ONE dispatch-only name — measured). The clients (CLI + UI) are 09 — **merged** |
| 09 | clients | `agent-jk/ui/` (the Svelte SPA, moved from `frontend/`) + `agent-jk/cmd/zbot/` (the CLI, moved) + `daemon/server.MountUI` | the product's two faces: the UI embedded in the product binary behind a build tag (`embedui`) and served AFTER the API routes (an unknown `/api/*` stays the API's JSON 404, never the app shell); the CLI stays contract-only (the generated client and nothing else). The donor served no UI — this is new behaviour. The last unit: after it the donor's retirement is the next measurable step — **approved, in progress on `factory/09-clients`** |

Not yet proposed (deliberately): **10 retire the donor** — delete
`backend/` (its copies, its shipping binaries) when the product binary and
the CLI have passed the conformance suite for a release cycle; its inputs
from 09: four `go.mod`s replace `go-ladybug` into `backend/third_party/`
and `setup:alaya`'s vendoring tool lives there — move both first. Then
archive every change. `desktop/` (the Wails shell) if wanted at all — a
webview over the embedded UI. — each after what they
compose exists. (The HTTP surface was `zh/server` in the goal doc; 06
corrects that to `daemon/`, a composer above zh and shards — see its
proposal. `mcp-bridge` is retired: 03 put MCP in `shards/tools`.)

Each proposal: `proposal.md`, one spec delta, `tasks.md` (one green
commit per task), `ACCEPTANCE.md` (**exactly five** ACs, each a command
with an expected result, plus a one-shot check). Every AC was checked
to FAIL on the current tree before it was written down.

Work happens in a fresh worktree per proposal on
`factory/<proposal>`, merged to `main` when its ACs pass. Nothing starts
without an explicit "approved" on that proposal's document.
