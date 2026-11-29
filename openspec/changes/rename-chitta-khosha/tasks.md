# Tasks: rename-chitta-khosha

## 0. Truth (propose time — D-K7)

- [x] 0.1 `git mv` the spec capabilities `openspec/specs/chitta{,-recall,-distillation,-contracts,-tools,-binding}` → `khosha*` (and the prose in `chat-modes`, `config-plane`, `intent-analysis`, `domain-model`, `system-prompt`); rename the prose inside in place (word-boundary `chitta` → `khosha`); `openspec validate --specs` 38/38.
- [x] 0.2 The deltas in this change address the new names (`specs/khosha`, `specs/khosha-tools`, `specs/config-plane`); `openspec validate rename-chitta-khosha --strict`.

## 1. Mechanics

- [ ] 1.1 Stop the dev stack; `git mv backend/chitta backend/khosha`; rename every identifier and import path (`Chitta`→`Khosha`, `chitta`→`khosha`, `CHITTA`→`KHOSHA`, word boundaries) across `backend/`, the Taskfile, `scripts/backend-gates.sh`, `backend/.air.toml`, `openspec/config.yaml`, `.pi/agents`, the docs and the AGENTS.md files; the Devanagari gloss replaced; `gofmt`, `go vet`, `go build ./...`.
- [ ] 1.2 The contract: `khosha_tool_invoked` (enum value, payload property), `KhoshaToolInvokedPayload`; `task codegen` (CONTRACT_CHANGE=1) — zero drift; the web timeline (`timeline.svelte.ts`) and the TUI (`render.go`) follow.
- [ ] 1.3 Config: `KhoshaConfig` under `yaml:"khosha"`; `validateKhosha`; the loader's rename-naming error for a top-level `chitta` key (D-K5).
- [ ] 1.4 Disk: `khosha.DataDir(dataDir)` with the one-time rename (D-K3); the composition root uses it.
- [ ] 1.5 Graph schema v3: `KhoshaMeta` in `schema.cypher`; `migrateV2toV3` (create, copy, drop, bump) after v1 → v2; `schemaVersion = "3"` (D-K4).
- [ ] 1.6 SQLite: `SchemaVersion` 2 and `migrateKhoshaEventKind` (kind + payload key, guarded by `user_version`) (D-K2).

## 2. Tests

- [ ] 2.1 Store: a v1 database with `chitta_tool_invoked` rows opens at v2 with the rows renamed and `user_version` = 2; a fresh database is unaffected; a second open is a no-op.
- [ ] 2.2 Config: a `chitta:` section fails with the rename named; `khosha:` loads; both present → the error.
- [ ] 2.3 Data dir: `<data>/chitta` is renamed to `<data>/khosha` when the new one is absent; untouched when both exist; a fresh home creates only `khosha/`.
- [ ] 2.4 Ladybug (real driver, `KHOSHA_DRIVER=ladybug`): a v2 database (a `ChittaMeta` with markers) opens at v3 with `KhoshaMeta` holding the same keys; a fresh database has only `KhoshaMeta`; the distiller markers still skip their sessions.
- [ ] 2.5 The suites: `go test ./...`, `task test:khosha:ladybug`, `task test:khosha:recall`, the conformance suite (`task test:conformance`), `pnpm check`.

## 3. Docs

- [ ] 3.1 The constitution's rule 1; `backend/AGENTS.md`; `backend/khosha/AGENTS.md`, `internal/ladybug/AGENTS.md`, `recalleval/AGENTS.md`, `distiller/AGENTS.md`, `apiconformance/AGENTS.md`, `resourceindex/AGENTS.md`, `textutil/AGENTS.md`; `docs/product/product-context.md`; `docs/development/{cli,go-rules}.md`; a one-line rename note on the dated architecture records.
- [ ] 3.2 The guard: a gates check that `chitta` (case-insensitive) appears nowhere outside `openspec/changes/archive/` and the dated records' rename note.

## 4. Gates

- [ ] 4.1 Lint, gates, the reviews (G1 plan, G2 DoD) folded; findings.md.
- [ ] 4.2 `task verify` (stack stopped, restarted after); signoff.md; archive; the handoff.
