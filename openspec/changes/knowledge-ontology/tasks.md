# Tasks: knowledge-ontology

## 0. Research (done — kept in the change)

- [x] 0.1 `research-prior-art.md` (gpt-6.1-sol): the prior art, the failure modes, the smallest principled design, ranked decisions.
- [x] 0.2 `research-design-draft.md` (gpt-6.2-sol): the registry, the extraction contract, the surfaces, a self-critique, a task list — grounded in the code.

## 1. Contracts first

- [ ] 1.1 `contracts/openapi.yaml`: `GET /api/knowledge/types` (kind/status filters, page), `GET /api/knowledge/types/{key}`, `PATCH /api/knowledge/types/{key}` (`expected_revision`, action `accept|retire|rename`, `name`); the `KnowledgeType` and `TypeProposal` schemas; `info.version` 0.3.0 → 0.4.0; `task codegen` with CONTRACT_CHANGE=1 — zero drift; the diff recorded in findings.md.
- [ ] 1.2 The OpenSpec deltas for `alaya`, `alaya-contracts`, `alaya-distillation`, `alaya-tools`, `alaya-binding`, `api-contract`, `settings-shell`; `openspec validate knowledge-ontology --strict`.

## 2. The registry (backend/alaya)

- [ ] 2.1 `domain`: `EntityType` becomes a registry key (`string` with the snake_case pattern) and `Entity.Root` (the seven roots); `OntologyType` and `TypeProposal` transfer objects; the `kind`/`status`/`origin` enums; the caps as named constants in one place.
- [ ] 2.2 `alaya/internal/ladybug/schema.cypher` v5: the two tables and their indexes; `initSchema`'s guarded v4 → v5 step (after the legacy meta handling and any v1 rebuild): seed the roots with definitions and aliases; register every distinct stored `Entity.type` / `Relates.type` verbatim as accepted `legacy` entries (seed aliases map to the seed); no row rewritten. Verify: `ALAYA_DRIVER=ladybug go test ./alaya/internal/ladybug/ -run TestOntologyV5` (a fresh database; a v4 database with entities/relationships; a second open is a no-op).
- [ ] 2.3 The proof on a COPY of the operator's database: counts (records/entities/relationships) and sorted field digests identical before and after; every legacy name registered; reopen twice. Verify: `ALAYA_MIGRATION_COPY=/path/to/copy ALAYA_DRIVER=ladybug go test ./alaya/internal/ladybug/ -run TestOntologyOperatorCopy -count=1`.
- [ ] 2.4 `alaya/ontology.go` (new): validation (D-O6), proposals and votes (D-O7: one vote per session; acceptance at the third distinct session; user accept), retire/rename with revisions, the derived support/usage, the registry snapshot for the prompt and the schema listing for the tool. Verify: `go test -race ./alaya/ -run TestOntology`.
- [ ] 2.5 Typed writes: `UpsertEntity` resolves name/alias → key and rejects undeclared or retired types with the accepted list; `Connect` rejects unknown relation types the same way; `FindEntities`' type filter includes descendants and the results carry `root`. Verify: `go test -race ./alaya/ -run 'TestUpsert|TestConnect|TestFindEntities'`.

## 3. Distillation

- [ ] 3.1 `distiller/prompt.go`: the registry snapshot appended to the (overridable) prompt; the fourth array `proposed_types` (≤ 3) documented; the type rules (reuse an accepted name/alias or one of this extraction's proposals; undeclared = failure). Verify: `go test ./distiller/ -run TestPrompt`.
- [ ] 3.2 `distiller/distiller.go`: parse and validate the proposals and every type use BEFORE any write; an undeclared type fails the attempt naming it; an omitted array reads as empty; the entity type use of a pending proposal resolves to its parent. Verify: `go test -race ./distiller/ -run TestExtract` (the frozen fixtures of 4.1).
- [ ] 3.3 `ApplyDistillation` on the trusted seam (`alaya` + the driver): one transaction for votes, entities, observations, relationships and the marker; one outcome event after commit; injected failure at each step rolls everything back and leaves the session retryable. The distiller calls only this. Verify: `ALAYA_DRIVER=ladybug go test -race ./alaya/ -run TestApplyDistillation` + `go test -race ./distiller/`.

## 4. Evaluation

- [ ] 4.1 The frozen fixture set (`distiller/testdata/ontology-*.json`): a paraphrase pair, a retry duplicate, a synonym proposal, three invalid proposals (unknown parent, a cycle, a bad name), an undeclared type use — replayed through validation and promotion with no LLM; the invariants asserted after each (unique names/aliases, acyclic, depth ≤ 3, one vote per session, acceptance at the third session, immediate user accept, retire/refuse). Verify: `go test ./distiller/ ./alaya/ -run TestOntologyGovernance`; the recall floors unchanged (`task test:alaya:recall`).

## 5. Surfaces

- [ ] 5.1 The eighth tool `knowledge_schema` (`alaya/tools.go`): read-only; `ToolNames` grows to eight; the schema and output; one `AlayaToolInvoked` per call. Verify: `go test -race ./alaya/ -run TestSchemaTool`.
- [ ] 5.2 The server handlers over the generated glue (`internal/server`): the list, the detail, the PATCH (mutation guard; `expected_revision` → 409 on mismatch; protected roots and live-children refusals → 409 with a typed code). Verify: `go test -race ./internal/server/ -run TestKnowledgeTypes`; the conformance scenario `knowledge.types` (list + the 409) in the manifest, the Go scenario, the Playwright tag.
- [ ] 5.3 Settings → Advanced "Knowledge types" card (a new `KnowledgeTypesCard.svelte` beside Distillation): the registry by kind and status with definitions, support and usage; accept / retire / rename with confirmation and the 409 surfaced. Verify: `pnpm check`; a Playwright spec with the API stubbed (list, accept, a refused retire).

## 6. Gates

- [ ] 6.1 Lint, gates (the 500-LOC budget — `ontology.go` stays small; `db.go`'s migration step lives in a new file), the reviews (G1 plan — with gpt-6.2-sol as the second mind; G2 DoD) folded; findings.md.
- [ ] 6.2 `task verify` (stack stopped, restarted after); the proof on the copy re-run with the final binary; signoff.md; archive; the handoff.
