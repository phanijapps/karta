# Tasks: distill-relations

## 0. Contract first

- [ ] 0.1 `contracts/openapi.yaml` 0.5.1 → 0.6.0: `GET /api/knowledge/relationships/{id}` (`RelationshipDetail`: the relationship with `support`, `basis` mix, `first_supported_at`/`last_supported_at`, its type's definition and status; `contributions[]` with provenance, `basis`, `requested_type`, `record_ids`, bounded `records[]`; 400/404; `Cache-Control: no-store` on every response); the `Relationship` schema gains the summary fields (required); `OntologyType` gains `symmetric`; the dossier's edges carry the summary. `CONTRACT_CHANGE=1 task codegen` — zero drift.
- [ ] 0.2 `contracts/conformance-scenarios.json`: `knowledge.relationship` (the seeded edge's detail with its contributions; a 404) — the Go driver scenario over the seeded fixture; the Playwright tag.

## 1. Storage and registry (backend/alaya)

- [ ] 1.1 Schema v6 (`schema.cypher`, `db.go`'s guarded step after the v5 one; the surviving-marker rule; the newer-schema refusal): `RelationshipContribution` node table + the `rel_id` index; `OntologyType.symmetric BOOLEAN DEFAULT false`; seed `related_to.symmetric = true`. The v5 → v6 migration proven on a CLONE of the operator's graph (every relationship's id, endpoints, type, confidence, provenance identical; no contribution fabricated; the flag seeded); the synthetic v5-shape fixture; reopen twice.
- [ ] 1.2 Relation-type proposals through `evaluateProposal` (D-R1): `kind: relation` accepted with the entity rules (parent an accepted relation type; votes match; third promotes; caps shared; retire/re-accept kind-scoped); the pending occurrence written under its verified accepted parent with `requested_type` on the contribution; no accepted parent → omitted and reported. `RenderSnapshot` lists accepted relation keys WITH definitions; `knowledge_schema` returns `symmetric`.
- [ ] 1.3 The write gate (D-R2): `Connect` resolves the verb through `ResolveOntologyType(relation)` (typed refusal with the accepted list), an unresolved `ent_…` is a dangling error, a name miss creates (reported as `created_endpoints`), an agent contribution `agent_assertion` with replay-safe identity (edge + execution); the distiller's undeclared verb joins the correction's labels; the batch revalidates verbs after its own promotions.
- [ ] 1.4 Declared-only endpoints (D-R3): the relationship allowlist of resolved declared ids (overlay included; omitted excluded); the store-wide bypass removed; ambiguity refuses the batch; skipped edges reported. Regression test for the bypass case.
- [ ] 1.5 Evidence and contributions (D-R4, D-R5): `DistillationRelationship` gains `EvidenceObservations []int` + `Basis`; the host validates indices/membership/active status; `stated`/`implied` need ≥ 1; `inferred` → candidate (not written); the contribution written in the same transaction as the edge; confidence by basis converged once per unit; `support`/`basis` mix/first/last derived by query (`fillRelationshipSummary`); `Connect` writes a contribution too.
- [ ] 1.6 Symmetry (D-R6): symmetric verbs keyed by ordered ids; the contribution keeps the asserted direction; a reverse paraphrase converges the same edge.
- [ ] 1.7 `BrowseRelationship(ctx, id)` (the detail read: the edge, its summary, its type, its contributions with their records — resource kinds excluded); `Neighborhood` edges carry the summary; `AGENTS.md`.

## 2. Distiller (backend/distiller)

- [ ] 2.1 The output contract's `relationships` shape (`evidence_observations`, `basis`; the rule "the statement must assert the predicate; co-mention is not evidence"); `toExtraction` validates and reports; the correction instruction names edges without evidence; `logBatch` reports candidates (inferred) and unsupported edges; `AGENTS.md`.

## 3. Server and composition

- [ ] 3.1 `internal/server/relationship_handlers.go` over the narrow `AlayaReader` (extended with `Relationship`); the dossier's edges mapped with the summary; `memory_test.go` extended through `Routes` with a fake reader (the detail, the 404, the summary fields, resource exclusion).
- [ ] 3.2 `cmd/zbotd`: nothing new beyond the adapter method; the conformance seed gains a second relationship with evidence (two records) and a symmetric pair.

## 4. Frontend

- [ ] 4.1 `shared/api/client.ts`: `getKnowledgeRelationship(id, signal)` through `browse`; the `Relationship`/`RelationshipDetail`/`RelationshipContribution` types; `RecordCard`-style compact record chips.
- [ ] 4.2 `features/memory`: `RelationshipInspector.svelte` + the edge chips on neighbour rows (`aria-pressed`, keyboard → from a row focuses its chips, Enter opens), the inspector region (`aria-live="polite"` on change): verb, definition, status badge (accepted / retired — in use, cannot assign + link to the Knowledge types card / requested X, recorded under Y), basis mix, support, first/last, contributions (provenance, "Open session" when resolvable, records as cards, requested type); legacy edges "evidence not recorded"; the drawing highlights the selected edge; the list alternative carries the same facts. `memory-rules.ts` derivations unit-tested (the basis mix text, the chip model, the keyboard model).
- [ ] 4.3 The Knowledge types card shows `symmetric` (read-only). The Work tab's `knowledge_connect` step shows the verb, `created_endpoints`, and a refusal's accepted list.
- [ ] 4.4 Playwright: the inspector (two contributions, a legacy edge, a retired verb, keyboard-only, axe); the conformance tag `@scenario:knowledge.relationship`.

## 5. Harness and docs

- [ ] 5.1 `backend/distiller/testdata/relation-governance.json` + `TestRelationGovernance` (D-R9's cases; fake driver; the real driver under `ALAYA_DRIVER=ladybug` for the transactional ones); the release gate printed (zero unsupported affirmative writes, zero replay inflation, the invariants).
- [ ] 5.2 Docs: `docs/product/product-context.md`, `docs/architecture/memory-graph-ladybugdb.md` (the ledger), `docs/development/cli.md` (the relationship endpoint), `frontend/AGENTS.md` (the inspector), `docs/karta-feature-deck.html` (one slide).

## 6. Verification

- [ ] 6.1 `task lint:backend`, `CONTRACT_CHANGE=1 task gates:backend`, `go test -race ./...`, `pnpm check`, `pnpm test:unit`, `task test:conformance`, `task budget:backend` under 32 s warm (plan the shave).
- [ ] 6.2 `CONTRACT_CHANGE=1 task verify` green (stack stopped, restarted after).

## 7. Review and hardening

- [ ] 7.1 G1 (plan): the zbot-reviewer subagent (read-only; gpt-6.2-sol as the second mind) over proposal/design/specs/tasks — every P0/P1 folded before 0.1.
- [ ] 7.2 G2 (DoD): the zbot-reviewer subagent over the change scope (code, tests, docs, the five constitution boundaries) — every P0/P1 fixed; P2s fixed or recorded in findings.md; confirmation rounds until "ready for sign-off".
- [ ] 7.3 Re-run `CONTRACT_CHANGE=1 task verify` green after the fixes; `signoff.md`; archive.
