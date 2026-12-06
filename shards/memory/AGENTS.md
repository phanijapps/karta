# shards/memory

The memory shard: Alaya — memory + knowledge over LadybugDB — opened on
a slot, closed on unmount, the database lock released. The first shard
that owns an OS resource, and the first that `Needs` another shard's
slot (it reads the `"tools"` slot for its memory/knowledge tools).

- `alaya/` — the engine: the LadybugDB driver (`alaya/internal/ladybug`),
  the memory/knowledge/ontology/recall domain, distillation, the
  in-memory fakes (the no-cgo seam four production callers use), the
  recall-floors harness (`alaya/internal/recalleval`).
- `memorypiece/`, `embeddingspiece/` — the pieces. `distiller/` is a
  WORKER the composition root runs (`Run(ctx)`), not a piece: it holds
  no slot and has no plate lifecycle; its Off is ctx cancellation.

**Copied by reference** from the donor's `shards/memory` (10,635 LOC at copy time; 11,009 on 2026-12-06 after 10's comment pass).
Not copied: anything the harness owns that the shard only *reached into*
— `config.Load` is replaced by `ZBOT_HOME` / `KARTA_EMBED_MODEL` and the
domain default; `tools/core` is not imported (the tool contract lives in
`zh/domain`).

**LadybugDB is third-party to the shard**, never to `zh`: the module
carries `replace github.com/LadybugDB/go-ladybug => ../../third_party/go-ladybug` — a shallow
checkout of upstream commit `42bbf46` (the module identity is v0.17.0; the
commit adds the cgo `pkg-config: openssl` line) with the engine library its
`download_lbug.sh` fetches into `lib/`. `task setup:alaya` makes both,
pinned (gitignored, once per machine).

Imports: `zbot/zh/{domain,compose,eventbus}` (the last in tests), its own
`textutil` and `typeref` (they need golang.org/x/text, so they are the
shard's, not zh's), the vendored driver, fastembed/onnxruntime. The shard's
`boundary_test.go` enforces the closure (rule 6.2).

## What is in the shard (and why the LOC is what it is)

11,009 LOC, the donor whole minus nothing structural: the engine, the
LadybugDB driver, the in-memory fakes (the no-cgo seam; four production
callers), the recall-floors harness, the distiller worker, the two
pieces. The proposal assumed a "browse/settings surface" could stay in
the harness — it cannot: `BrowseRecall/About/History` are methods on
`System`, memory domain. The shard is the engine.

Names `deadcode` reports from one module alone can be **entry points a
composition root calls** — `alaya.SetExtensionDir` (the root sets the
extension dir at boot), `distiller.(*Distiller).Run` (the root starts the
worker). Measured from the workspace root (`scripts/hygiene-gates.sh`), with
`daemon/cmd/zbotd` and `agent-jk` as roots, none of them is dead since 07/08.
Do not delete a name to quiet a single-module run; do not invent a caller
either.
