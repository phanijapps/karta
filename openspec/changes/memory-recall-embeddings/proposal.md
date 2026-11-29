# Proposal: memory-recall-embeddings

## Why

The product truth promises "Local fastembed BGE embeddings (bge-small-en-v1.5,
384-dim)" and the whole vector lane exists — the producer (`alaya/embed.go`),
the native vector index, the recall pipeline's vector lane and MMR — but on
the operator's machine it has never run: the model cache under the home is
cold, the daemon attaches the producer only when that cache exists, and it
logs the fact once at start where nobody reads it. Every recall consumer
(goal analysis, the research path, the semantic resource index,
`memory_recall`, `knowledge_about`) runs on BM25 + the graph lane alone,
and the golden harness cannot tell: its fixtures are BM25-dominated
(known limit F-30) and it embeds with a deterministic fake, so "embeddings
broken" and "embeddings on" score the same. Operator, 2026-11-30: "go with
memory_recall plan" — slice 1 of three.

## What Changes

- **`zbot daemon setup`** — the explicit, user-run setup step that warms the
  embedding model cache under the home (one download at setup time, as the
  spec requires; the daemon still never downloads at runtime). It prints the
  path, the size and the restart hint; `task setup:alaya` runs the same code.
- **The state becomes visible** (CONTRACT_CHANGE=1, additive): `/healthz`
  carries `memory.embeddings` — `producer` on|off, the `reason`, the
  `model`, the `pending` count. `zbot daemon status` prints it; Settings →
  Advanced's runtime card swaps its first real row in for it, with the
  command to run when it is off.
- **A complete cache, not a non-empty directory**: the warm check verifies
  the configured model's artifact (`model.onnx` present and non-empty); a
  partial download is cold — the producer stays off and health says so.
- **The backfill drains**: at start the worker ticks at once and keeps
  ticking while a tick found a full batch, then settles to its cadence
  (today: the first tick 30 s after start, 32 records per 30 s).
- **The shutdown handshake**: `Close` stops the worker and waits for the
  tick in flight before closing the driver; the embedder and reranker are
  read under the system lock (today: an unlocked `s.store` read races
  `Close`, which nils it).
- **The harness tells the truth**: with the warm cache present it runs the
  REAL model (offline); vector-discriminating fixtures (paraphrases with no
  lexical overlap with the expected records) get their own floors, asserted
  in real mode; an opt-in strict mode (`task test:alaya:recall:real`) fails
  closed when the cache is cold; the F-30 characterization becomes a
  negative proof (a garbage embedder must fail the vector fixtures).

## Capabilities

- `alaya-recall` — the producer's setup, cache check, backfill and
  shutdown; the harness's real mode and vector floors.
- `api-contract` — health carries the memory producer state.
- `cli` — `zbot daemon setup`; `daemon status` reports the state.
- `settings-shell` — Advanced shows the state.

## Impact

- Code: `backend/alaya/{embed.go,store.go}`, `backend/alaya/internal/recalleval`,
  `backend/internal/server` (health), `backend/cmd/zbot` (setup, status),
  `backend/cmd/zbotd` (wiring, the health provider), the generated clients,
  `frontend/src/features/settings/advanced/RuntimeInfoCard.svelte`.
- Contract: `contracts/openapi.yaml` (`Health.memory`, optional) + codegen.
- The operator's machine: `zbot daemon setup` downloads the model once
  (≈130 MB) under `~/.zbot/data/cache/fastembed`; the daemon then embeds
  the 1,049 records in a few ticks.
- Not in this slice: the reranker (D-MR2 — fastembed-go v1.0.0 has none),
  the TUI (no health call yet), the model (D-MR1 — stays bge-small-en-v1.5).
