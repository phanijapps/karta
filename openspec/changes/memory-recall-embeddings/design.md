# Design: memory-recall-embeddings

## Context

`cmd/zbotd/main.go:163–181` attaches the producer only when
`alaya.EmbedModelCacheWarm(alaya.EmbedModelDir(home))` — a non-empty
directory — and starts `embedWorker` on a 30 s ticker whose first tick
comes 30 s later, 32 records per tick (`embed.go:150–175`). The operator's
cache dir does not exist; the daemon logs "embedding producer off (cold
cache — run `task setup:alaya`)" every start. `System.Close`
(`store.go:155`) closes `embedStop` and closes the driver without waiting;
the tick reads `w.sys.store` unlocked (`embed.go:154,173`); recall reads
`s.embedder`/`s.reranker` unlocked (`recallpipe.go:74,140,231`). The
harness (`alaya/internal/recalleval`) seeds 14 records, 7 queries, embeds
with `deterministicEmbedder` (a character-histogram vector), and
`TestGoldenFloorsAreVectorInsensitive` pins that a garbage embedder still
passes. `/healthz` is `{service, status, version}` (contract, closed
object). `RuntimeInfoCard.svelte` is a hardcoded placeholder waiting for
"a daemon endpoint". `task verify` does not run the recall harness.

## Goals

- On the operator's machine, and on any machine after one explicit command,
  the vector lane runs, the backfill finishes, and the truth is visible in
  health, the CLI and the web.
- The harness fails when the vector lane is off or broken — in real-model
  mode on a warm machine; loudly skipped, never silently passed, elsewhere.
- No race at shutdown.

## Non-Goals

The reranker (fastembed-go v1.0.0 has none; the Rust bindings or a
~2 GB cross-encoder are not worth it here — D-MR2); a multilingual model
(`multilingual-e5-large` is 1024-dim = a new database dimension — D-MR1
stays); the TUI; entity embeddings; ontology and distillation (slices 2–3).

## Decisions (taken as recommended — operator: "go with memory_recall plan", 2026-11-30)

- **D-MR1 The model stays `BAAI/bge-small-en-v1.5`** (384-dim, English;
  the product truth, the database's dimension). A multilingual switch is a
  later change with a reindex.
- **D-MR2 The reranker stays off.**
- **D-MR3 Setup is explicit, never automatic.** The daemon never
  downloads — not once, not on first run. `zbot daemon setup [--home]`
  does it: it resolves the home the way `daemon start` does, reads the
  configured `alaya.embedding.model` (config-file only, default
  bge-small), builds the embedder once (the download), closes it, prints
  the artifact path, its size and "restart the daemon". `task setup:alaya`
  calls the same code (`go run ./cmd/zbot daemon setup`). A failure exits 1
  with the cause; nothing is half-kept (see D-E3).
- **D-E1 The state rides health.** `Health.memory` is an optional object
  (`embeddings: {producer: "on"|"off", reason, model, pending}`) so an
  older daemon still validates; the server takes a `MemoryStatus`
  provider at construction (nil → the field is omitted, as in most tests).
  `zbot daemon status` appends `memory embeddings <on|off> — <reason> ·
  <pending> pending`; the web's runtime card shows the same and, when
  off, the command to run. The TUI gets it in a later slice.
- **D-E3 A complete cache.** `EmbedModelCacheWarm(model, cacheDir)` checks
  the model's artifact directory (the same model→artifact map
  `NewFastEmbedder` uses) for a non-empty `model.onnx`; a partial download
  is cold. `zbot daemon setup` removes an incomplete artifact directory
  before fetching (fastembed's own check is "directory exists").
- **D-E4 The backfill drains.** `StartEmbedWorker` runs the first tick at
  once; a tick that returned a full batch is followed by the next tick
  immediately (a bounded drain: at most 64 consecutive ticks, then the
  cadence), and the 30 s cadence resumes. Batch size stays 32 per tick
  (one ONNX call per tick; fastembed's internal batch is 16). `pending` is
  a count query (`MATCH (m:Memory) WHERE m.embedding IS NULL`), cached for
  health at most 5 s.
- **D-E5 The shutdown handshake.** The worker registers with a
  `sync.WaitGroup`; `Close` closes the stop channel and WAITS before it
  nils and closes the driver; the tick takes the driver under `s.mu` (a
  snapshot) and checks a `closed` flag; `SetEmbedder`/`SetReranker` write
  under `s.mu`, recall reads under it. A `-race` test closes the system
  mid-tick.
- **D-E6 The harness tells the truth.** (a) Real mode: when
  `EmbedModelCacheWarm` holds for the resolved home, `TestGoldenFloors`
  uses `alaya.NewFastEmbedder` — the real model, offline; (b) the
  fixtures gain `vector_cases` — paraphrase/synonym queries with NO token
  overlap with the expected records (BM25 cannot find them) — with their
  own floors, asserted only in real mode; (c) in fake mode they are
  reported "not evaluated (cold cache)"; (d)
  `ALAYA_RECALL_REQUIRE_REAL=1` (task `test:alaya:recall:real`) makes a
  cold cache a FAILURE; (e) `TestGoldenFloorsAreVectorInsensitive`
  becomes `TestVectorFixturesDiscriminate`: in real mode a garbage
  embedder FAILS the vector floors (the negative proof), in fake mode the
  test is skipped with the reason.
- **D-E7 Nothing changes for the agent.** No tool, prompt or event changes;
  the producer is a background job (its log line at start becomes
  "active" with the model and the pending count).

## Risks

- The real-mode harness depends on the operator's warm cache; elsewhere it
  is skipped loudly — the strict task exists for the warm machine, and
  `task verify` does not run the harness (unchanged).
- The first drain embeds the whole store (1,049 records ≈ 33 ticks; ONNX
  on CPU ≈ tens of ms per passage → seconds to a minute); recall during
  the drain works (records gain embeddings incrementally).
- fastembed-go's tokenizer (`sugarme/tokenizer`) creates its cache dir at
  package init — the known `tokenizer.cache-location` gap, unchanged.
- Health's `pending` count runs a Cypher count at most every 5 s.

## Migration

None for data. For the operator: after this lands, `zbot daemon setup`
once (≈130 MB), restart the daemon, watch health flip to `on` and
`pending` fall to 0.
