# Tasks: memory-recall-embeddings

## 1. Contract and clients

- [ ] 1.1 `contracts/openapi.yaml`: `Health.memory` (optional; `embeddings: {producer, reason, model, pending}`); `task codegen` with CONTRACT_CHANGE=1 — zero drift; the diff recorded in findings.md.

## 2. Backend — the producer

- [ ] 2.1 `alaya/embed.go`: `EmbedModelCacheWarm(model, cacheDir)` checks the artifact's `model.onnx`; `ArtifactFor(model)` shared with `NewFastEmbedder`; `RemoveIncompleteArtifact`; the worker's first tick at once and the bounded drain; `PendingEmbeddings(ctx)` count (D-E3, D-E4).
- [ ] 2.2 `alaya/store.go`: the shutdown handshake — a WaitGroup, `Close` waits, the tick's driver snapshot under `s.mu`, `SetEmbedder`/`SetReranker` and the recall reads under `s.mu` (D-E5).
- [ ] 2.3 `cmd/zbotd/main.go`: the status (`on` with model+pending, or `off` with the reason: cold cache / init failure), passed to `server.New`; the start-up log line carries the model and the pending count; `server.GetHealth` renders `memory` when the provider is set.
- [ ] 2.4 `cmd/zbot`: `daemon setup [--home]` (D-MR3, D-E3) and `daemon status` appends the memory line (D-E1); `task setup:alaya` delegates to it.

## 3. The harness

- [ ] 3.1 `recalleval`: real mode with the warm cache; `vector_cases` in `fixtures.yaml` with floors; the strict mode (`ALAYA_RECALL_REQUIRE_REAL=1`, `task test:alaya:recall:real`); `TestVectorFixturesDiscriminate` replaces the F-30 characterization (D-E6); `recalleval/AGENTS.md` updated (F-30 closed).

## 4. Web

- [ ] 4.1 `RuntimeInfoCard.svelte`: the memory embeddings row from `/healthz` through the generated client; the command hint when off; a Playwright test with `/healthz` stubbed on and off.

## 5. Tests and docs

- [ ] 5.1 Tests: the cache check (complete / partial / absent); the drain (first tick at once; consecutive ticks; the bound); `Close` mid-tick under `-race`; the health handler with and without the provider; the CLI setup (a fake embedder factory — no network in tests) and status; the harness's real/fake/strict/negative modes.
- [ ] 5.2 Docs: `docs/development/cli.md` (`daemon setup`, the status line), `backend/alaya/AGENTS.md` (the producer section), `backend/cmd/zbot/AGENTS.md`, `backend/internal/server/AGENTS.md` (the health provider), the conformance manifest (`health.memory` scenario, both clients) + the Go scenario and the Playwright tag.

## 6. Gates

- [ ] 6.1 Lint, gates, the reviews (G1 plan, G2 DoD) folded; findings.md.
- [ ] 6.2 `task verify` (stack stopped, restarted after); `task test:alaya:recall:real` on this machine after `zbot daemon setup`; signoff.md; archive; the handoff.
