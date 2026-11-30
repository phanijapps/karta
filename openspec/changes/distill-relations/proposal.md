# Proposal: distill-relations — edges the operator can trust

## Intent

The knowledge graph's **relationships** are today the least trustworthy
part of Alaya: an edge is a bare triple `(from, to, type)` with a
converged confidence and one provenance — no evidence (which records or
sessions support it), no epistemic status (stated, implied or inferred),
no relation vocabulary beyond the ten seed verbs (an undeclared verb from
the distiller is skipped; the agent's `knowledge_connect` accepts any
snake_case verb and creates `other` entities on a name miss; the operator's
graph carries 69 relationships over 16 labels, 7 of them retired for
review), and a spec/code gap — a relationship whose endpoint exists in the
store but is not a declared entity of the extraction is accepted
(`endpointID` resolves any entity first), against "declared entities of
this extraction". Repeats converge confidence with no deduplication, so a
retry or an agent echo manufactures confidence.

This slice makes relationships **auditable**: relation types proposed and
gated by the registry with the same evidence model as entity types; a
write gate for the agent tool; declared-only endpoints (the gap closed);
every distilled edge backed by at least one distilled observation and
recorded as a **contribution** (who, from which session, on which records,
on what basis); replay-safe corroboration; symmetric verbs normalized; a
relationship **inspector** in the Memory view; and a frozen governance
fixture set that proves the rules without a model. Research:
`research-prior-art.md` (gpt-6.1-sol): the prior art's lesson is "closed at
write, proposal-open, with an auditable contribution ledger — repeated
extraction is corroboration, not calibrated probability".

## What changes

- **Relation types in the registry's proposal loop** (schema stays v5):
  `kind: relation` proposals are evaluated like entity proposals (votes
  match name + parent + definition, the third distinct session promotes,
  caps shared, retire/re-accept with revalidation); a pending relation
  occurrence is written under its verified accepted parent with the
  requested child key recorded on the contribution — never a dangling
  edge, never retroactively relabelled; with no meaningful accepted
  parent, the edge is omitted and reported.
- **The relation write gate**: `knowledge_connect` accepts only accepted
  canonical keys, names or aliases — a refusal is typed and carries the
  accepted list; an `ent_…` id that does not resolve is a dangling
  reference error (never a new entity named by an id); a name miss still
  creates the endpoint (compatibility — reported as
  `created_endpoints`). The distiller's undeclared verb gets the ONE
  correction completion (shared with undeclared entity labels), then a
  named failure; the batch revalidates every verb after its own
  promotions, inside the transaction.
- **Declared-only endpoints, for real**: the relationship path accepts an
  endpoint only when its resolved id is one of the batch's declared,
  non-omitted entities (the extraction's new ones included) — the
  store-wide resolution bypass goes, with its regression test.
- **Evidence and contributions** (schema **v6**): the extraction's edges
  carry `evidence_observations` (indices into the output's observations;
  at least one valid, non-omitted, active one) and `basis`
  (`stated | implied | inferred`); a new `RelationshipContribution` node
  table (`id`, `rel_id`, host provenance, `record_ids`, `basis`, the
  requested type, `created_at`) — one corroboration unit per canonical
  edge per session; retries and re-executions never add a second unit.
  `inferred` edges are not written as facts: they are reported as
  candidates in the outcome. The legacy edges keep their fields and gain
  NO fabricated evidence ("evidence not recorded").
- **Corroboration, not probability**: the edge's numeric `confidence`
  stays (compatibility) and is documented as a corroboration heuristic —
  the initial value by basis, converged at most once per support unit;
  the edge also exposes `support` (distinct sessions), `basis` mix and
  first/last support. Symmetric verbs (an operator-controlled registry
  flag; `related_to` by default) are stored with endpoints ordered by id;
  a reverse paraphrase converges the same edge.
- **Contract 0.6.0**: `GET /api/knowledge/relationships/{id}` — the edge
  with its definition and registry status, basis mix, support count,
  first/last support, and its contributions (each with provenance, the
  supporting records, the requested type); the dossier's edges carry the
  summary (support, basis, status); `OntologyType` gains `symmetric`;
  the extraction contract (tool DTO) gains the two edge fields.
- **The Memory view**: an edge in the Graph pane is selectable — the
  **inspector** shows the verb's definition and registry status (a retired
  verb in use: "in use, cannot assign" + a link to the registry card), the
  basis mix, the distinct support count, first/last support, the
  contributions with their records (cards) and session links (when
  resolvable); legacy edges read "evidence not recorded"; the list
  alternative carries the same facts in text.
- **Harness**: `distiller/testdata/relation-governance.json` — frozen
  extractions for promotion (third distinct session), same-session retry,
  mismatched definition, entity/relation same key, shared caps, retire in
  use, the gate's refusals, declared-only endpoints (the bypass case,
  aliases, a dangling id, a self-loop), evidence (co-mention without a
  predicate, bad indices, superseded support, replay), symmetric
  paraphrase, and the adversarial semantics set (negation, quotation,
  hypothetical, a plan, a correction) whose expected output is often
  empty. Release gate: zero unsupported affirmative writes, zero replay
  inflation, every atomicity invariant — no live model in tests.
- **Migration v5 → v6** on a COPY of the operator's graph first (the
  relationship fields and ids identical; contributions empty; the
  `symmetric` flag seeded on `related_to`); the newer-schema refusal and
  the surviving-marker rule hold.
- **Docs**: product-context, the memory-graph record, cli.md, the alaya /
  distiller / frontend AGENTS.

## Why this shape, and what it defers

The smallest principled design (research §"Smallest principled design"):
vocabulary governance reuses the entity-type machinery; evidence is a
contribution ledger beside the edge (not reified facts, not opaque
arrays); confidence stays numeric for compatibility but is exposed as
corroboration; symmetric handling is one flag. **Deferred**: inverse
mappings (`works_on` ↔ `assigned_to` need participant roles), temporal
validity, arbitrary edge properties, inference/transitivity, a path tool,
multi-hop recall expansion (benchmarked first), agent strict endpoint
creation (a contract change of its own), a `Mentions` write (traversal
indexing, not evidence).

## Out of scope (recorded)

Deleting or editing edges from the UI (read-only stays); automatic
retirement or rewrite of legacy labels; relation domain/range enforcement
(a warning at most, later); the ontology rename (still slice 3's
leftover — folded here only if trivial).
