# Tasks: distill-relations (revised after G1)

## 0. Contract first

- [ ] 0.1 `contracts/openapi.yaml` 0.5.1 → 0.6.0: `GET /api/knowledge/relationships/{id}?limit=` (`RelationshipDetail`: the relationship with `support`, `basis` (an object of counts incl. `unrecorded`), `first_supported_at`/`last_supported_at`, `type_definition`, `type_status` ∈ accepted|proposed|retired|unregistered; `contributions[]` bounded — `limit` 1–100, default 20, newest first, `truncated` — each with provenance, `basis`, `requested_type`, `asserted_from`/`asserted_to`, `record_ids`, hydrated `records[]` (status included); 400/404; `Cache-Control: no-store` on every response); the `Relationship` schema gains the required summary fields; the dossier's edges carry them. `CONTRACT_CHANGE=1 task codegen` — zero drift.
- [ ] 0.2 `contracts/conformance-scenarios.json`: `knowledge.relationship` (the seeded edge's detail with its contributions and records; a 404) — the Go driver scenario over the EXISTING fixture (its seed gains a second relationship with evidence); the Playwright tag.

## 1. Storage and registry (backend/alaya)

- [ ] 1.1 Schema v6, DDL PROVEN FIRST on the pinned driver: `RelationshipContribution` as a node table with a DERIVED string primary key; the contribution write is `MATCH (r:Relates {id: $rel}) CREATE (c …)` (a missing edge can never leave an orphan — proven by a read-back count); a secondary index on `rel_id` ATTEMPTED and its use proven, else the bounded fallback query named. Then the guarded step after the v5 one (the surviving-marker rule, the newer-schema refusal), the v5 → v6 migration proven on a CLONE of the operator's graph (every relationship's id, endpoints, type, confidence, provenance and every entity's precise type identical; contributions 0; the DDL re-run a no-op; reopen twice) and on the synthetic v5-shape fixture.
- [ ] 1.2 Relation-type proposals through `evaluateProposal` (D-R1): `kind: relation` with the entity rules (the parent an accepted RELATION type; votes; third DISTINCT session; caps shared; retire/re-accept kind-scoped); the kinded preflight (D-R2a) collects both label sets before returning; a pending relation type usable only with its matching proposal in the current extraction, written under its verified accepted parent through `registryOverlay` with `requested_type` on the contribution; a retired key refused by name, never falling back; `fallbackForLocked` no longer serves a retired requested key. `RenderSnapshot` lists accepted relation keys WITH definitions and pending relation proposals; tests: the crossing batch, the stale retirement, the mixed-label correction, a frequent retired verb (the edge omitted, the observations preserved; a repeat fails by name).
- [ ] 1.3 The write gate (D-R2): `Connect` resolves the verb through `ResolveOntologyType(relation)` (typed refusal with the accepted list), an unresolved `ent_…` is a dangling error, a name miss creates (reported), the `confidence` argument ignored; endpoints, edge and contribution in ONE transaction; the event's affected ids = the edge + the committed endpoint ids (none on failure); the tool result carries the endpoint ids/names and the accepted choices; the agent unit `agent:<sha(edge|execution)>` (no execution → a unit, no convergence).
- [ ] 1.4 Declared-only endpoints (D-R3): the two-pass declaration resolver (pass 1 the batch-local index with collision detection → the batch refused naming the alias; omitted ids subtracted under every spelling; pass 2 endpoints against the index only; resolved ids carried into the upserts); `endpointID`'s store-wide bypass removed; regression tests for the bypass case, a new alias colliding with another declaration, an omitted existing entity by id, a self-loop.
- [ ] 1.5 Evidence and contributions (D-R4, D-R5): `DistillationRelationship` gains `EvidenceSlots []int` + `Basis`; the parser preserves ORIGINAL slots (capped/invalid = unusable placeholders); at preparation a slot maps to an active record id only for created/merged/ignored_duplicate outcomes; `stated`/`implied` need ≥ 1; `inferred` → candidate; the distilled unit `distiller:<sha(edge|session)>` with same-batch citations folded (strongest basis, union of record ids); the identity check BEFORE convergence inside the transaction (first unit initializes by basis; a later new unit converges once); `Connect` writes a unit too; `fillRelationshipSummary` by query (support = distinct non-empty sessions ∪ the creating provenance; the basis mix with `unrecorded`; first/last; `type_status` incl. `unregistered`); the dossier's summaries in ONE batched query.
- [ ] 1.6 `BrowseRelationship(ctx, id, limit)` (the edge, its summary, its type, its bounded contributions with hydrated records — resource kinds excluded, superseded labelled historical); `AGENTS.md`.

## 2. Distiller (backend/distiller)

- [ ] 2.1 The output contract's `relationships` shape (`evidence_observations` as original slots, `basis`; the rule "the statement must assert the predicate; co-mention is not evidence"); the parser keeps the slots; the kinded correction names edges without evidence and both label sets; `logBatch` reports candidates (inferred), unsupported edges and skipped endpoints; `AGENTS.md`.

## 3. Server and composition

- [ ] 3.1 `internal/server/relationship_handlers.go` over the narrow `AlayaReader` (extended with `Relationship`); `/api/knowledge/relationships` added to `browsePrefixes`; the dossier's edges mapped with the summary; `memory_test.go` extended through `Routes` with a fake reader (the detail, the 404, the bounds and `truncated`, the summary fields incl. `unregistered` and `unrecorded`, resource exclusion, no-store on Host rejection).
- [ ] 3.2 `cmd/zbotd`: the adapter method; the conformance seed gains a second relationship with two supporting records.

## 4. Frontend

- [ ] 4.1 `shared/api/client.ts`: `getKnowledgeRelationship(id, limit, signal)` through `browse`; the `RelationshipDetail`/`RelationshipContribution` types.
- [ ] 4.2 `features/memory`: relationship chips on neighbour rows (`aria-pressed`; → on a focused row focuses its chips; Enter opens; Escape returns), `RelationshipInspector.svelte` (verb, definition, status badge — the registry link THROUGH AN APP CALLBACK; proposed: requested/recorded; `unregistered`; the basis mix; support; first/last; contributions with provenance, "Open session" via the existing callback, records as compact cards with status, `requested_type`; legacy "evidence not recorded"), a SHORT persistent status element (`role="status"`) for loading/error/selection — the body is not a live region; stale detail requests cancelled on re-selection/navigation; the drawing highlights the selected edge; `memory-rules.ts` derivations unit-tested (the basis-mix text, the chip model, the keyboard model).
- [ ] 4.3 The Work tab's `knowledge_connect` step shows the verb, the created endpoints and a refusal's accepted list from the tool result.
- [ ] 4.4 Playwright: the inspector (two contributions, a legacy edge, a retired verb, `unregistered`, keyboard-only with rapid re-selection, axe); the conformance tag `@scenario:knowledge.relationship`.

## 5. Harness and docs

- [ ] 5.1 `backend/distiller/testdata/relation-governance.json` FROZEN BEFORE the prompt changes (D-R9): hand-adjudicated expectations (committed edges + evidence record ids); positive controls; the malformed affirmative inputs; promotion; the adversarial semantics set; `TestRelationGovernance` on the fake driver (the budgeted suite) comparing counts and ids — structural rejections only; the TRANSACTIONAL cases (rollback across edge + unit + marker; the ledger replay with the same batch applied twice AT THE DRIVER LEVEL; the migration) in `task test:alaya:ladybug`; the gate printed (zero unsupported affirmative writes, zero replay inflation, the invariants).
- [ ] 5.2 Docs: `docs/product/product-context.md`, `docs/architecture/memory-graph-ladybugdb.md` (the ledger), `docs/development/cli.md` (the relationship endpoint), `frontend/AGENTS.md` (the inspector), `docs/karta-feature-deck.html` (one slide).

## 6. Verification and budget (D-R12)

- [ ] 6.1 Warm per-package timings BEFORE the work (`task budget:backend`) recorded in findings.md; the real-driver cases out of the budgeted suite; the conformance fixture reused; the summaries batched; after the work the same measurement — under 32 s, else the measured regression removed before G2 (the relation fixtures' transactional cases move to the real-driver task).
- [ ] 6.2 `task lint:backend`, `CONTRACT_CHANGE=1 task gates:backend`, `go test -race ./...`, `pnpm check`, `pnpm test:unit`, `task test:conformance`.
- [ ] 6.3 `CONTRACT_CHANGE=1 task verify` green (stack stopped, restarted after).

## 7. Review and hardening

- [ ] 7.1 G1 (plan): the zbot-reviewer subagent (read-only; gpt-6.2-sol as the second mind) — done once (10 P1 / 2 P2 folded); re-confirmed after the fold.
- [ ] 7.2 G2 (DoD): the zbot-reviewer subagent over the change scope (code, tests, docs, the five constitution boundaries) — every P0/P1 fixed; P2s fixed or recorded in findings.md; confirmation rounds until "ready for sign-off".
- [ ] 7.3 Re-run `CONTRACT_CHANGE=1 task verify` green after the fixes; `signoff.md`; archive.
