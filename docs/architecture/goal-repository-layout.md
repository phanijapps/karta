# Goal: the Karta repository layout

Status: **ratified target** (2026-12-05). The verifier in
`scripts/hygiene-gates.sh` (rule 7) measures the distance to it; the
slice plan in `research-zh-shards.md` is the path.

## The layout

```
karta/
├── zh/              ← module zbot/zh          — the harness
├── shards/          ← module zbot/shard/{engine,memory,tools,mcp-bridge}
├── agent-jk/        ← module zbot/agent-jk    — a product; the UI is embedded here
├── contracts/       ← the harness's OpenAPI contract (zh's API)
├── docs/  openspec/  scripts/
└── Taskfile.yml     ← task verify runs everything, end to end
```

No `backend/`. No `internal/`. No top-level `frontend/` — it retires into
`agent-jk/ui/`. The top level names exactly the things that exist.

## The four rules (the point of the layout)

| Rule | Meaning | Enforced by |
|---|---|---|
| **zh imports nothing outside zh** | the harness knows no product and no shard | gates rule 6.1 |
| **a shard imports zh and itself** | never another shard, never agent-jk; cross-shard needs are slots and `Wire` topics | rule 6.2 |
| **nothing imports agent-jk** | a product composes; it is never composed | rule 6.3 |
| **one `go.mod` per unit** | zh, each shard, agent-jk — `go.work` ties them for dev | slice 7 |

Rules 6.1–6.3 are **advisory until the slices close them** (`BOUNDARY_ENFORCE=1`
fails the gate). The violation count is printed on every run so the
distance is always visible: 37 as of slice 1b.

## Why `backend/` goes — and when

`backend/` is history: the repo began as `frontend/` + `backend/`, and the
name described a two-part system. The Go tree is now three units; the
prefix says nothing they don't say better, costs a segment in every
import, and names a module ("backend") that `agent-jk` — a product with
an embedded UI — is not.

It goes **at slice 7**, bundled with the module split: the module path
(`zbot/backend`) changes there anyway, so the flatten is one churn, not
two, and `agent-jk/` is created in its final shape. Flattening earlier
would be a second 491-file import rewrite for a cosmetic gain.

## What each binary is

| Binary | Made of | Proves |
|---|---|---|
| `zhd` | zh alone | the harness runs headless: sessions, runs, memory-less, tool-less |
| `agent-jk` | zh + every shard + wards + embedded UI | the full product, one binary, UI inside |
| *(later)* any product | zh + any subset of shards | **any combination** — a ~40-line `main.go` |

`agent-jk/main.go`, the whole thing:

```go
package main

import (
    _ "zbot/shard/engine"     // hard-linked: the hot loop
    _ "zbot/shard/memory"
    _ "zbot/shard/tools"
    _ "zbot/shard/mcp-bridge"
)

//go:embed all:ui/dist
var ui embed.FS

func main() {
    plate := compose.Boot(cfg.Pieces)   // fail-fast on unmet Needs
    wards := jkwards.Mount(plate)       // provides the "wards" slot + /api/wards
    zhserver.New(…).MountUI(ui).MountRoutes(wards.Routes()).Listen()
}
```

Shards self-register (`init()` → `compose.Register`) for the in-process
path and are discovered from `~/.zbot/shards/` for the spawned-process
path (hard binding: add a binary, restart `zh`). The plate treats both
identically.

## Hygiene — the fourth thing the verifier checks

A structure rots from the inside. Rule 7 in the gates measures, per unit:

- **dead code** — `deadcode -test ./...`: functions unreachable from any
  main or test (baseline 13, target 0; legitimate test-double methods are
  allowlisted with a reason)
- **bloat** — files over the 500-LOC budget without a grandfather, and
  exported symbols in a shard that nothing outside the shard names
- **suppressed warnings** — `nolint` directives (each is a debt the
  reviewer must re-justify; the count may not grow)
- **markers** — TODO/FIXME/HACK (0 today; may not grow) and `Deprecated`
  symbols past their removal date
- **panics** outside `main`, tests and generated code (6 today; each
  must carry a one-line reason)

Every count is a **ratchet**: the verifier fails if a number grows above
its recorded baseline, and the baseline only moves down. That is the
whole mechanism — no absolute targets, just "never worse."

## Decisions still open

- Ward **API endpoints**: stay in zh's contract (implementation injected)
  or move to agent-jk (zh's contract shrinks to harness-only). The
  evidence leans move: 12 of the server's 69 generated methods are wards,
  and a product without wards should not advertise `/api/wards`. This is
  the slice-7 contract split.
- `intent` is a shard or part of zh: it wraps the engine and is consumed
  by the server. Lean: part of zh (goal-run routing), with the engine as
  a slot dependency.
