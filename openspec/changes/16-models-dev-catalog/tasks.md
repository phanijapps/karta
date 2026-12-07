# Tasks

The snapshot replaces the static table; live discovery stays. Per commit:
the touched units green; every guard and gate plant-falsified (make it
fail by breaking the rule it guards, restore). No provider is dialed and
no snapshot is fetched by any test — fakes only.

## 1. The snapshot

- [ ] 1.1 Worktree `factory/16-models-dev-catalog` from `main`.
- [ ] 1.2 `shards/engine/modelsdev` core + `AGENTS.md`: document types, `Decode` + `Validate` (refuse whole: no provider map, a model without an id, a limit outside 1…100,000,000), `Trim` (canonical JSON: sorted keys, no whitespace), the index build. Verify: unit tests over an in-memory document (each refusal, a valid round trip) and `TestSnapshotBoundary` — `go list -deps` of the package is Go stdlib only.
- [ ] 1.3 The generator `shards/engine/modelsdev/cmd/bundle` + `task catalog:bundle RAW=<api.json>`: validate → trim → canonical JSON → gzip (zeroed name and mtime) → `bundle/models.dev.json.gz` + `bundle/meta.json` (source URL, upstream fetch time, raw SHA-256, bundle SHA-256, counts). Verify: `TestBundleIsReproducible` — a committed small raw sample (`testdata/api.sample.json`) regenerates the committed golden bundle byte for byte; a planted one-byte change to the sample changes the output.
- [ ] 1.4 The pin: fetch `https://models.dev/api.json` once (date and SHA-256 recorded in `meta.json`), generate, commit the bundle. Verify: `TestBundleDigestMatchesMeta` (the embedded bytes hash to the recorded digest — a planted byte fails it) and `TestIndexAnswersTheMeasuredFacts` over the pinned document — `zai/glm-5.3` = 1,000,000 / 131,072, tools, reasoning; the cross-provider minimum for `glm-5.3` = 131,072; `zai-coding-plan`'s API root equals the coding-plan endpoint; the numbers recorded with their fetch date.

## 2. Identity

- [ ] 2.1 `Bind(explicit, baseURL)`: explicit `catalog` → exact-URL providers → same-host providers (exact-URL first) → the built-in host table for the 25 providers that declare no `api` (`api.openai.com` → `openai`, `api.anthropic.com` → `anthropic`, …) → unbound; a loopback or private host never binds by address. Verify: `TestBindIsProviderQualified` — `https://api.z.ai/api/coding/paas/v4` → `[zai-coding-plan, zai]`, `https://openrouter.ai/api/v1` → `[openrouter]`, `http://localhost:11434/v1` → unbound although a catalog provider claims `localhost`, an explicit id wins; planted: drop the exact-URL step and the order assertion fails.
- [ ] 2.2 `Lookup(bound, id)`: provider scope by exact id, then one trailing `:tag` removed; else cross scope — exact id, vendor prefix removed either way, one `:tag` — with the smallest context and output, modalities intersected, tools unknown; else unknown. Verify: `TestLookupNeverPromotesCrossToProviderScope` and table tests over the pinned facts (`openai/gpt-6.2-astra:batch` → provider; `glm-5.3` unbound → cross, 131,072; `llama3.1:8b` → unknown).
- [ ] 2.3 Config: `ProviderConfig.Catalog` (`catalog:`, yaml) — a value the snapshot lacks is surfaced as a load warning and ignored for matching; `ModelCatalogConfig{URL}` under `model_catalog:` with the default URL and empty = disabled. Verify: config tests (warning, default, disabled) and `daemon/boot` mount reads both.

## 3. The chain

- [ ] 3.1 `providers.Model` gains `CatalogScope`, `CatalogContext`, `CatalogOutput`; `Catalog` gains the `Enrich` hook applied by `Snapshot`, `Lookup`, `ModelOrID`; the store exposes the active snapshot (file when fetched later than the bundle, else bundle; decoded once, lazily) and the root sets the hook. Verify: `TestEnrichmentNeverOverridesTheProvider` — an Ollama-reported window and tools stay; an enriched model never gains `ContextWindow`; planted: write the snapshot's context into `ContextWindow` and the test fails.
- [ ] 3.2 The chain: file → ollama → `catalog` (scope provider) → `table` → `catalog-min` (scope cross) → fallback; the two `WindowSource` constants; the hand table 28 → 8 rows (the local families and embedding models), each with its cited comment. Verify: `TestResolveChainOrder` (each step, the later sources populated) and `TestResidualTableStaysLocal` (every residual row absent from the snapshot by exact or vendor-prefixed id); `builtinLimits` names no `glm-` id.
- [ ] 3.3 Routing: tool support known from a provider-scope match; tier never written from the snapshot; the endpoint-fingerprint binding unchanged. Verify: `TestModelProposalAcceptsACloudModelWithBoundTools` (a bound `zai/glm-5.3` passes `ModelProposalValidator`), the cross-scope model is still refused, `TestTierNeverComesFromTheSnapshot` (open weights do not make a model local).

## 4. The refresh

- [ ] 4.1 `modelsdev.Fetch` (60 s, `Accept`, `If-None-Match`, 32 MiB cap; typed unreachable / invalid / not-modified) and the snapshot file (trimmed document + provenance, temp + rename, reserved stem `model_catalog`). Verify: httptest tests — 200 becomes active with provenance and survives a reload; 304 keeps it; not JSON / no provider map / oversized keep the old and return the typed failure; a file fetched before the bundle does not downgrade it; the body never reaches an error string or a log line.
- [ ] 4.2 Contract first (`CONTRACT_CHANGE=1`): `WindowSource` + `catalog`, `catalog-min`; `ModelEntry` + `output_limit`, `tools`, `reasoning`, `metadata_scope`; `ModelCatalog` + `catalog`; `POST /api/models/catalog/refresh` (200 status; 404 disabled; 502 `catalog_unreachable` / `catalog_invalid`). `task codegen`; the handler; `/api/models` resolves through the chain with the enrichment. Verify: `TestCatalogRefreshIsExplicitAndOfflineSafe` in `daemon/server` (subtests per outcome, each with a fake upstream and a request counter) and `TestNoSnapshotRequestThroughBootListProviderRefreshAndRun` in `daemon/boot` — a counting transport stays at zero through boot, the listing, a provider refresh and a chat run, and reads exactly one after the endpoint; planted: a startup prefetch makes it fail.

## 5. The surfaces

- [ ] 5.1 Settings → Providers: the **Model metadata** block (source, counts, fetch time with a stale marker after 30 days, origin, Refresh catalog only when a URL is configured, the outcome line); each model's window label names its source, `catalog-min` labelled "smallest of N providers — pin it in `model_limits.yaml`", and the fallback label stops saying "32k" (the code's fallback is 128,000). Verify: Playwright — provenance shown; no request on open, idle or connection test, exactly one on Refresh; the outcome line for success and each typed failure; no control when disabled; the two window labels.
- [ ] 5.2 WebKitGTK parity for the block (the `webkitprobe` pattern; `race-exempt:`). Verify: the real product renders the block with the bundled provenance in the window's engine.

## 6. The record

- [ ] 6.1 Constitution: rule 1 gains scoped exception (c) — the explicit catalog refresh (root `AGENTS.md`); the `AGENTS.md` files of `modelsdev`, `providers`, `config`, `modelrouting`, `daemon/server` say what changed; `docs/product/product-context.md` model-limits paragraph; the proposals README row.
- [ ] 6.2 Each AC verified to FAIL first, then MET (dates recorded); `zbot-reviewer` read-only round, every P0/P1 fixed and re-run; `CONTRACT_CHANGE=1 task verify` green; the one-shot prints `ALL ACS MET`.

## Workflow follow-up

- On "merge": fast-forward `main`, tree-identical check, push, remove the worktree.
- Archive when the operator asks; 14 stays shelved.
