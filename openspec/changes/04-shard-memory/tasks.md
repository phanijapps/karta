# Tasks

Copy by reference from `backend/shards/memory`. Per commit: shard
`go build && go test -race` green; `zh` purity + hygiene green.

## 1. What the shard drags into zh

- [ ] 1.1 `zh/{textutil,typeref,noclobber}` — copied whole (tiny, each
  imported by alaya's code), with their tests. `zh` purity and
  `deadcode` still 0.

## 2. The memory piece

- [ ] 2.1 `shards/memory/go.mod`, `alaya/` copied (open/close/recall/
  configure/distill paths + the LadybugDB driver binding, as a
  third-party dep of the shard), `AGENTS.md`, `boundary_test.go`.
- [ ] 2.2 `piece.go`: the Piece (Needs the `"tools"` slot for its
  tool provider; On opens → configures recall → publishes on
  `"memory"`; undo = Close). Tests: sleeps until tools is provided;
  opens and publishes; a failed publish closes what it opened
  (observed via `Closing()`); remount is clean.

## 3. The embeddings piece and the distiller

- [ ] 3.1 `embeddings/`: the precondition chain (model → warm cache →
  ONNX → embedder → smoke), publishing `EmbeddingStatus`; Off drains the
  worker. Tests: unprovisioned machine is active+off; re-evaluates when
  memory is replaced.
- [ ] 3.2 `distiller/`: the worker (copied with its prompt from
  `zh/domain`), as a third piece that Needs memory. Tests: local-only
  sessions never reach distillation.

## 4. Seal

- [ ] 4.1 6.2 enforced for `shards/memory`. `deadcode` 0. Reviewer
  read-only; fix P0/P1; record P2s.
