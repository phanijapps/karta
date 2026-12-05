# shards/memory

The memory shard: Alaya — memory + knowledge over LadybugDB — opened on
a slot, closed on unmount, the database lock released. The first shard
that owns an OS resource, and the first that `Needs` another shard's
slot (it reads the `"tools"` slot for its memory/knowledge tools).

- `alaya/` — the engine: the LadybugDB driver (`internal/ladybug`),
  the memory/knowledge/ontology/recall domain, distillation, the
  in-memory fakes (the no-cgo seam four production callers use), the
  recall-floors harness (`internal/recalleval`).
- `memorypiece/`, `embeddingspiece/`, `distiller/` — the pieces.

**Copied by reference** from the donor's `shards/memory` (10,635 LOC).
Not copied: anything the harness owns that the shard only *reached into*
— `config.Load` is replaced by `ZBOT_HOME` / `KARTA_EMBED_MODEL` and the
domain default; `tools/core` is not imported (the tool contract lives in
`zh/domain`).

**LadybugDB is third-party to the shard**, never to `zh`: the module
carries `replace github.com/LadybugDB/go-ladybug => ../../backend/
third_party/go-ladybug` (the vendored copy with bundled headers — the
module-cache release expects a system `lbug.h`).

Imports: `zbot/zh/{domain,compose,textutil,typeref,eventbus}` (the last
in tests), the vendored driver, fastembed/onnxruntime. The shard's
`boundary_test.go` enforces the closure (rule 6.2).
