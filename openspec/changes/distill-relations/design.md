# Design: distill-relations

## Context (what the code does today)

- `kg.go Connect`: `resolveOrCreate` creates an `other` entity on a name
  miss (also for an `ent_…` id that does not resolve); any snake_case
  verb; `(from,to,type)` repeats converge confidence — no deduplication;
  only the creation keeps provenance.
- `apply.go` relationships: `endpointID` resolves ANY stored entity first,
  then the batch's pending map — a store-wide bypass of the declared-only
  rule; the batch writes edges with `baseConfidence`; skipped edges
  (dangling/self/bad verb) are reported, not written.
- `distiller/prompt.go`: `relationships: [{from,to,type}]`, max 20; the
  authoritative tail forbids relation proposals; `RenderSnapshot` lists
  relation keys only.
- The registry: ten relation roots seeded; `kind: relation` proposals are
  refused at the boundary ("relation types are not proposed in this
  version"); seven legacy labels sit retired for review.
- Storage: `Relates(id, type, confidence, source, session_id, execution_id,
  agent_id, created_at)`; `Mentions` declared, unwritten; `Memory.entities`
  is the record→entity link. Schema v5.
- UI: the Graph pane's list and drawing show verb, direction, confidence;
  the dossier's edges come from `Neighborhood` (depth ≤ 3, shared cap).

## The design

### 1. Relation types through the existing proposal loop (D-R1)

`evaluateProposal` accepts `kind: relation` under the same rules as entity
types: name/parent/definition matching for votes, one vote per distinct
session, the third promotes, caps shared (`accepted_limit`/`pending_limit`
count both kinds), retire/re-accept with the ancestor and collision checks
(kind-scoped). The parent must be an accepted RELATION type (the ten roots
or an accepted child); a child must narrow its parent's meaning with the
same direction (a prompt rule, adjudicated by fixtures — not mechanically
provable). The prompt's snapshot lists accepted relation keys WITH their
definitions (so the model reuses or proposes); `knowledge_schema` already
returns them.

**Pending occurrences**: a relationship typed with a pending relation type
is written under its verified accepted parent (the pending type's
`ParentKey` chain, resolved through `registryOverlay` exactly as entities
are) — the contribution records the `requested_type`; the edge is never
relabelled on promotion (no retroactive rewriting — the same rule as
entities, and the inspector shows "requested X, recorded under Y").

### 2. The write gate (D-R2)

- `Connect` (agent): the verb resolves through `ResolveOntologyType(kind
  relation)` (key, name or alias, accepted only) — else a typed
  `InvalidInput` carrying the accepted list ("relation type %q is not
  accepted; accepted: …"); an `ent_…` reference that does not resolve is
  a dangling-reference error (never a new entity named by an id); a NAME
  miss still creates the endpoint under `other` (compatibility) and the
  result reports `created_endpoints`. Basis `agent_assertion`, host
  provenance; a contribution is recorded (an agent's repeated connect
  converges once per execution).
- The distiller: an undeclared verb is an `UndeclaredTypes` label like an
  entity label (one correction completion names both kinds); unresolved →
  the attempt fails by name. Inside the batch every verb is revalidated
  against the registry AFTER the batch's own promotions (a proposal
  promoted by this batch is usable by this batch — the crossing rule).

### 3. Declared-only endpoints, for real (D-R3)

The relationship path builds the allowlist of resolved ids: the
extraction's declared entities (existing ones resolved by name/alias/id,
new ones through the batch overlay) minus omitted ones; a relationship
endpoint must resolve (name, alias or id) to an id IN that set — the
store-wide resolution goes. A declared entity reachable only through an
alias of a NEW declaration resolves through the overlay. Ambiguity (one
name, two declared entities) refuses the batch (an extraction defect).
Regression: the bypass case (an existing, undeclared entity as endpoint)
is skipped and reported; aliases, a dangling id, a self-loop after
resolution.

### 4. Evidence and contributions (D-R4, D-R5; schema v6)

- Extraction edges: `{from, to, type, evidence_observations: [indices],
  basis: "stated"|"implied"|"inferred"}`; the indices point into the SAME
  output's `observations` (0-based). The host validates: indices in range,
  pointing at observations that were created or merged by this batch (not
  omitted, not ignored-superseded); at least one for a `stated`/`implied`
  edge. The host CANNOT prove entailment — the statement must assert the
  predicate; the fixtures adjudicate it.
- `inferred` edges are not written as facts: reported in the outcome as
  candidates ("inferred, not written").
- `RelationshipContribution(id, rel_id, source, session_id, execution_id,
  agent_id, record_ids STRING[], basis, requested_type, created_at)`;
  identity = `sha(rel_id | session | basis | sorted record_ids)` for
  distiller writes (a retry or a re-execution of the same session with the
  same evidence is the same unit), `sha(rel_id | execution)` for agent
  writes. One unit per session per edge regardless of how many statements
  in it support the edge (the statements are listed in `record_ids`).
- The edge keeps `confidence` (a corroboration heuristic): initial by
  basis — `stated` 0.9, `implied` 0.7 (the existing bands), the agent's
  assertion 0.6 — then `ConvergeConfidence` at most once per NEW unit; the
  edge gains `support` (distinct sessions), `basis` (the mix), `first/last
  supported at`, derived by query (never counted in Go — the ontology's
  rule: fillCounts by query).
- Migration v5 → v6: `CREATE NODE TABLE RelationshipContribution(…)`, the
  index on `rel_id`; `ALTER TABLE OntologyType ADD symmetric BOOLEAN DEFAULT
  false`; seed `related_to.symmetric = true`. Existing edges: unchanged
  fields; `support` derives as 1 (the creating provenance's session) —
  shown as "evidence not recorded" (no contribution rows). Proven on a
  clone of the operator's graph (ids, labels, confidence, provenance
  identical; contributions 0; `related_to` symmetric).

### 5. Symmetry and direction (D-R6)

`OntologyType.symmetric` (operator-controlled; `related_to` by default).
For a symmetric verb the stored edge is keyed by `(min(id), max(id))` with
the display direction kept on the contribution; a reverse paraphrase
converges the same edge. No inverses in this slice (an inverse spelling
creates the reverse edge — visible in the inspector as two edges, a
review item for the operator); no transitivity.

### 6. Contract 0.6.0 (D-R7)

- `GET /api/knowledge/relationships/{id}` → `RelationshipDetail`:
  `relationship` (with `support`, `basis`, `first_supported_at`,
  `last_supported_at`, `type_definition`, `type_status`),
  `contributions[]` (`id`, provenance, `record_ids`, `records[]` (the
  supporting records, bounded), `basis`, `requested_type`, `created_at`,
  `session_resolvable` is the client's business). Unknown id → 404. A
  `LoopbackOnly`-free GET like the other browse routes, `no-store`.
- The dossier's `neighborhood.relationships[]` carry the summary fields;
  `OntologyType` gains `symmetric`; the `Relationship` schema gains the
  summary fields (required — derived for legacy edges too). The
  conformance manifest gains `knowledge.relationship`.
- `knowledge_schema` returns `symmetric`; `Connect`'s result reports
  `created_endpoints` and `support`.

### 7. The UI — the relationship inspector (D-R8)

- **Selecting an edge**: the Graph pane's neighbour rows become
  "edge groups" (one row per neighbour, as today; each row lists its
  relationships as chips `verb ←/→`); a chip opens the **inspector** — a
  panel below the drawing (or the right side on wide viewports): the verb
  with its definition and a status badge (`accepted` / `retired — in use,
  cannot assign` with a link to the Knowledge types card / `pending:
  requested X, recorded under Y`), the basis mix as text ("stated ×3,
  implied ×1"), `support: 3 sessions`, first/last support, and the
  contributions list: each with its provenance (agent or distilled from
  session N — "Open session" when resolvable), its supporting records as
  compact cards (content, kind, confidence) and the requested type when it
  differs. A legacy edge (no contributions) shows "evidence not recorded"
  with its single provenance. The drawing highlights the selected edge;
  the keyboard reaches the chips from the neighbour list (→ on a row
  focuses its chips); `aria-pressed` on the selected chip; the inspector
  region is `aria-live="polite"` on change.
- **The registry card** (Knowledge types) shows the `symmetric` flag and
  lets the operator toggle it (a decision on the type: PATCH action
  `set_symmetric`? — no: keep the card read-only for flags in this slice;
  the flag is seeded and shown; editing is a follow-up).
- **The Work tab**: `knowledge_connect` steps show the verb and
  "created endpoint: <name>" when one was created, and a refusal's
  accepted list.

### 8. Harness (D-R9)

`backend/distiller/testdata/relation-governance.json` (frozen synthetic
extractions, no model) replayed through validation, preparation and the
commit on the fake driver (and the real one under `ALAYA_DRIVER=ladybug`):
promotion (third DISTINCT session), same-session retry, mismatched
definition, entity/relation same key, shared caps, retire-in-use (the
gate's refusal), declared-only endpoints (the bypass case, alias, dangling
id, self-loop), evidence (co-mention without a predicate → no edge; a bad
index; superseded support; replay), symmetric paraphrase, the adversarial
semantics set (negation/quotation/hypothetical/plan/correction → the
expected edges are EMPTY or the basis is right), atomicity (edge +
contribution + marker roll back together). Release gate: zero unsupported
affirmative writes, zero replay inflation, every invariant. Metrics
printed (triple precision/recall on the frozen set — tiny-set counts, not
a universal F1 gate).

## Decisions

- **D-R1 Relation types via the existing proposal loop**; pending
  occurrences under the accepted parent, the requested type on the
  contribution; no relabelling.
- **D-R2 The write gate**: accepted keys/names/aliases only; typed
  refusal with the accepted list; `ent_` miss = dangling error; name miss
  creates (compat) and is reported; the distiller's one correction covers
  both kinds; revalidation after the batch's promotions.
- **D-R3 Declared-only endpoints enforced** by an id allowlist (the
  bypass closed); ambiguity refuses the batch.
- **D-R4 Evidence required** for distilled `stated`/`implied` edges (at
  least one active, non-omitted observation of the same batch); the host
  validates references, fixtures adjudicate entailment; `inferred` edges
  are candidates, not facts.
- **D-R5 A contribution ledger** (one unit per session per edge; replay
  safe); confidence = corroboration heuristic by basis, converged once per
  unit; support/basis/first/last derived by query.
- **D-R6 Symmetric verbs** by an operator-controlled flag, endpoints
  ordered by id; no inverses, no transitivity.
- **D-R7 Contract-first**: the relationship detail endpoint, the summary
  fields, `symmetric`; `knowledge.relationship` on both clients.
- **D-R8 The inspector** in the Graph pane with the registry status,
  basis mix, support, contributions, records and session links; legacy
  edges honest ("evidence not recorded"); keyboard and screen-reader
  parity.
- **D-R9 The harness before the prompts**: frozen fixtures and the
  release gate; no live model in tests.
- **D-R10 Migration v6 on a copy first**; legacy edges untouched, no
  fabricated evidence.

## Risks and their answers

- **The model rarely fills evidence well** → the correction completion
  names edges without evidence; a `stated` edge without evidence is
  reported, not written; the fixtures measure the empty-output cases.
- **Edges that were fine before now skipped** (an endpoint that exists but
  is undeclared) → reported in the outcome and the log, with the entity
  name; the operator sees it; the bypass was a spec violation.
- **The budget** → the contribution write is one table; the harness is
  fake-driver fixtures; the real-driver tests gated.
- **Registry churn** → relation proposals share the entity caps and the
  sticky block; the card shows both kinds (already does).
