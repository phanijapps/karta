# Tasks: knowledge-ontology

## 0. Research (done — kept in the change)

- [x] 0.1 `research-prior-art.md` (gpt-6.1-sol): the prior art, the failure modes, the smallest principled design, ranked decisions.
- [x] 0.2 `research-design-draft.md` (gpt-6.2-sol): the registry, the extraction contract, the surfaces, a self-critique, a task list — grounded in the code.

## 1. Contracts first

- [ ] 1.1 `contracts/openapi.yaml`: `GET /api/knowledge/types` (kind/status filters, page), `GET /api/knowledge/types/{id}`, `PATCH /api/knowledge/types/{id}` (`expected_revision`, action `accept|retire`); the `OntologyType` and `TypeProposal` schemas; the typed 409 body (`stale_revision` + `current_revision`, `protected_root`, `live_children`, `accepted_limit`); `Entity.ontology_type`; `info.version` 0.3.0 → 0.4.0; `task codegen` with CONTRACT_CHANGE=1 — zero drift; the diff recorded in findings.md.
- [ ] 1.2 The OpenSpec deltas for `alaya`, `alaya-contracts`, `alaya-distillation`, `alaya-tools`, `alaya-binding`, `api-contract`, `settings-shell`; `openspec validate knowledge-ontology --strict`.

## 2. The registry (backend/alaya)

- [x] 2.1 `domain`: `EntityType.Valid()` is the key shape, `IsRoot()` the seven; `Entity.OntologyType` (the precise key; `Type` stays the root); `OntologyType` (id "kind:key") and `TypeProposal`; the `kind`/`status`/`origin`/decision enums; the caps as named constants in one place.
- [x] 2.2 `alaya/internal/ladybug/ontology_store.go` + `schema.cypher` v5: the two tables keyed by `id`; `initSchema`'s guarded v4 → v5 step (after the legacy meta handling and any v1 rebuild; a newer schema is refused; an intermediate shape is recreated): seed the roots with definitions and aliases; add `Entity.ontology_type` and backfill it from the root; register every distinct stored `Entity.type` / `Relates.type` verbatim as RETIRED legacy entries with a review definition (G1 P1-1); no existing field rewritten. Verify: `ALAYA_DRIVER=ladybug go test ./alaya/internal/ladybug/ -run TestOntologyV5` (a fresh database; a v4 database with entities and relationships; a second open is a no-op).
- [x] 2.3 The proof on a COPY of the operator's database (`ALAYA_MIGRATION_COPY` = an absolute path to a stopped-daemon copy of the `alaya` dir): counts by raw label and category printed; counts (records/entities/relationships) and sorted field digests identical before and after; every stored name registered; `ontology_type` = the root on every entity; reopen twice. Result: 1,172 records / 83 entities / 69 relationships, digest identical; 24 types (17 roots + 7 legacy relation labels). Verify: `ALAYA_MIGRATION_COPY=/abs/path ALAYA_DRIVER=ladybug go test ./alaya/internal/ladybug/ -run '^TestOntologyOperatorCopy$' -count=1`.
- [ ] 2.4 `alaya/ontology.go` (new): validation (D-O6 + the quotas D-O12), proposals and votes (D-O7: matching name+parent+definition, one vote per session, acceptance at the third, user accept, refused evidence persisted), retire with revisions (protected roots, live children), the derived support/usage, the registry snapshot for the prompt and the schema listing for the tool; `OntologyService` interface for the server. Verify: `go test -race ./alaya/ -run TestOntology` (the fake driver).
- [ ] 2.5 Typed writes: `UpsertEntity` resolves name/alias → the precise key (root derived), refuses undeclared or retired precise types with the accepted list, and applies the narrow refinement (an accepted ancestor → the named accepted descendant on a fresh mention); `FindEntities` filters by root or precise type with descendants and the results carry both. `Connect` unchanged (slice 3). Verify: `go test -race ./alaya/ -run 'TestUpsert|TestFindEntities|TestRefine'`.

## 3. Distillation

- [ ] 3.1 `distiller/prompt.go`: the authoritative output contract + registry snapshot appended to BOTH prompt paths; the fourth array `proposed_types` (≤ 3 total) documented; the reference rule (a pending proposal's entities carry its parent). Verify: `go test ./distiller/ -run TestPrompt` (the default and an older override that says "exactly three fields").
- [ ] 3.2 `distiller/distiller.go`: parse and validate the proposals and every type use BEFORE any write; an undeclared label → ONE correction completion within the attempt (naming the labels and the choices), then a named failure; an omitted array reads as empty; a pending proposal's entities resolve to its parent; refused proposals → a verified ancestor or omission with a report. Verify: `go test -race ./distiller/ -run TestExtract` (the frozen fixtures of 4.1; a scripted LLM for the correction trace).
- [ ] 3.3 `ApplyDistillation` on the trusted seam (`alaya/apply.go` + the driver's locked helpers): `s.mu` once; revalidate the registry and the marker inside; one transaction for votes, entities, observations (not nested), relationships and a locked marker write; ONE outcome event after commit or rollback; injected failure at each step rolls everything back and leaves the session retryable. The distiller calls only this. Verify: `ALAYA_DRIVER=ladybug go test -race ./alaya/ -run TestApplyDistillation` (real driver; `TestTxProbe` must RUN, not skip) + `go test -race ./distiller/`.

## 4. Evaluation

- [ ] 4.1 The frozen fixture set (`distiller/testdata/ontology-*.json`): a paraphrase pair, a retry duplicate, a synonym proposal, a conflicting-definition proposal, three invalid proposals (unknown parent, a cycle, a bad name), an undeclared type use with its correction trace, an older prompt override — replayed through validation and promotion with no LLM; the invariants asserted after each (unique names/aliases, acyclic, depth ≤ 3, one vote per session, matching-evidence acceptance at the third session, immediate user accept, retire/refuse, both caps at their boundaries and after a retirement). Verify: `go test ./distiller/ ./alaya/ -run TestOntologyGovernance` (in the budget); the recall floors unchanged (`task test:alaya:recall`).

## 5. Surfaces

- [ ] 5.1 The eighth tool `knowledge_schema` (`alaya/tools.go`): read-only; `ToolNames` grows to eight; the merged provider's count and the inventory/event tests updated; one `AlayaToolInvoked` per call. Verify: `go test -race ./alaya/ -run 'TestSchemaTool|TestToolInventory|TestMerged'` + `./cmd/zbotd/` + `./internal/chat/` (the merged-provider counts).
- [ ] 5.2 The server handlers over the generated glue (`internal/server`): a narrow `OntologyService` interface injected from `cmd/zbotd`; the list, the detail, the PATCH (the token when set, as the shutdown endpoint; `expected_revision` → the typed 409 bodies; protected roots, live children and the accepted cap → the typed codes). Verify: `go test -race ./internal/server/ -run TestKnowledgeTypes` (through `Routes`, not the handler alone); the conformance scenario `knowledge.types` (list + accept + the 409) in the manifest, the Go scenario, the Playwright tag.
- [ ] 5.3 Settings → Advanced "Knowledge types" card (a new `KnowledgeTypesCard.svelte` beside Distillation): the registry by kind and status with definitions, support and usage; accept / retire with confirmation and every refusal surfaced. Verify: `pnpm check`; a Playwright spec with the API stubbed (list, accept, a refused retire, the token hint).

## 6. Gates

- [ ] 6.1 Lint, gates (the 500-LOC budget — `ontology.go` stays small; `db.go`'s migration step lives in a new file), the reviews (G1 plan — with gpt-6.2-sol as the second mind; G2 DoD) folded; findings.md.
- [ ] 6.2 `CONTRACT_CHANGE=1 task verify` (stack stopped, restarted after); the proof on the copy re-run with the final binary; rollout (stop every daemon, copy the database aside, start once); signoff.md; archive; the handoff.
