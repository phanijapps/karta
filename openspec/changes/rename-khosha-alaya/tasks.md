# Tasks: rename-khosha-alaya

## 0. Truth (propose time — D-A7)

- [x] 0.1 `git mv` the six spec capabilities `khosha{,-recall,-distillation,-contracts,-tools,-binding}` → `alaya*`; prose renamed in place (chat-modes, intent-analysis, config-plane, domain-model, system-prompt too); the two legacy requirements in `alaya/spec.md` and the section requirement in `config-plane/spec.md` rewritten to the two-generation truth; `openspec validate --specs` 38/38.
- [x] 0.2 The deltas address the new names; `openspec validate rename-khosha-alaya --strict`.

## 1. Mechanics

- [ ] 1.1 Stop the dev stack; `git mv backend/khosha backend/alaya`; the plain substring replace across the tree EXCLUDING the seams (`alaya/open.go`, `alaya/internal/ladybug/legacy_meta.go`, `internal/config/config.go`, `scripts/backend-gates.sh`, `docs/development/go-rules.md`, the previous rename's archive, this change, the dated records, the handoff, the tracked binary, generated files); the archived-change-name pointers kept; `gofmt`, `go vet`, `go build ./...`.
- [ ] 1.2 The contract: `alaya_tool_invoked`, `AlayaToolInvokedPayload`; `task codegen` with CONTRACT_CHANGE=1 declared — zero drift; the diff recorded in findings.md.
- [ ] 1.3 Config: `AlayaConfig` under `yaml:"alaya"`; both former keys rejected by name (D-A5).
- [ ] 1.4 Disk: `alaya.DataDir` — `khosha/` else `chitta/` renamed to `alaya/`; the leftovers logged neutrally (D-A3).
- [ ] 1.5 Graph schema v4: `AlayaMeta` in `schema.cypher`; the legacy probe over `KhoshaMeta` then `ChittaMeta`; the rename first; the fallback; `schemaVersion = "4"` (D-A4).
- [ ] 1.6 Gates rule 5.7 guards both retired names; the allow-list is the inventory of both generations' seams.

## 2. Tests

- [ ] 2.1 Config: `khosha:` → the rename error; `chitta:` → the same; both with `alaya:` → the error; `alaya:` loads.
- [ ] 2.2 DataDir: `khosha/` → `alaya/`; `chitta/` → `alaya/` (no `khosha/`); both legacy present → `khosha/` taken, `chitta/` left; `alaya/` present → untouched; a fresh home names `alaya/` and creates nothing.
- [ ] 2.3 Ladybug (real driver, gated, fatal on open failure): a v3 database (`KhoshaMeta`) opens at v4 with every row in `AlayaMeta`, the recorded dimension kept (a different configured one refused with 384), the record and the marker intact; a v2 database (`ChittaMeta`) too; the both-tables fallback; the composed proof (a real `khosha/db` layout renamed then opened).
- [ ] 2.4 The one-off proof on a COPY of the operator's real database (v3): counts identical before and after, markers carried.
- [ ] 2.5 The suites: `go test -race ./...`, `task test:alaya:ladybug`, `task test:alaya:recall`, the conformance suite, `pnpm check`.

## 3. Docs

- [ ] 3.1 The constitution's rule 1; `backend/AGENTS.md`; `alaya/AGENTS.md` (DataDir with two legacy names; the open-time rename), `internal/ladybug/AGENTS.md`, the other package AGENTS.md files; `docs/product/product-context.md`; `docs/development/{cli,go-rules}.md`; the four dated records' note → "Chitta → Khosha → Alaya".
- [ ] 3.2 Rule 5.7 proven both ways for both names.

## 4. Gates

- [ ] 4.1 Lint, gates, the reviews (G1 plan, G2 DoD) folded; findings.md.
- [ ] 4.2 `task verify` (stack stopped, restarted after); signoff.md; archive; the handoff.
