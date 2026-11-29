# Design: knowledge-ontology

## Context

The extraction contract is three arrays (`distiller/prompt.go:9–23`);
`mapEntityType` collapses unknown types to `other` (`distiller.go:319–338`);
`UpsertEntity` validates against the closed enum (`kg.go:177–187`,
`domain/memory.go:91–116`); relationships take any snake_case
(`kg.go:171–187`). The worker writes observations, then entities, then
relationships, then the marker as separate calls (`distiller.go:211–249`)
— not the one transaction the spec requires. The LadybugDB schema is at
v4 with guarded steps in `initSchema` (`db.go:143–231`, `legacy_meta.go`).
The operator's graph: 83 entities, 69 relationships, 1,049 records.

Two research passes shaped this design (kept in the change):
`research-prior-art.md` — ontology-as-data, stable ids with definitions,
propose → verify → promote, three-session eligibility, a shallow
single-parent taxonomy, conservative aliases, soft relation signatures,
retrieval-grounded evaluation; `research-design-draft.md` — the v5 step,
the fourth array, validation rules and caps, the atomic apply, the
surfaces.

## Goals

- A vocabulary that grows from use and can be read by a person: every
  type has a definition, a parent, a status, and a history of who
  proposed or decided what.
- Nothing silent: no collapse to `other`, no DDL churn, no autonomous
  restructuring, no fuzzy merges.
- Small: the registry, the extraction rules, the atomic apply, the
  surfaces — and nothing from slice 3.

## Non-Goals (slice 3, `distill-relations`)

Strict endpoint resolution for the distiller's connects (the agent tool
keeps create-on-miss); `Mentions` edges and one-hop traversal; relation
domain/range hints, symmetric/inverse flags; merging types already used
by the graph; evidence and properties on relationships; a taxonomy
editor; bulk reclassification; reasoners or embeddings over the
registry.

## Decisions (taken as recommended — operator: "let us go to next phase;
clean code, explainable is important", 2026-11-30)

- **D-O1 Ontology as data, in the same database.** One `OntologyType`
  node table and one `TypeProposal` node table (schema v5), never a
  table per learned type. A type: `kind` (entity | relation), `key`
  (immutable snake_case), `name` (canonical, editable), `definition`,
  `aliases STRING[]`, `parent_key` (nullable), `status` (proposed |
  accepted | retired), `origin` (seed | legacy | proposal | user),
  `decided_by`, `decided_at`, `revision`. A proposal: `type_key`,
  `session_id`, `definition`, `parent_key`, provenance, `created_at` —
  the evidence; support and usage are derived by query, never counted
  incrementally (retries cannot inflate them).
- **D-O2 Keys, roots and the seed.** The key never changes (renames keep
  it; the old name becomes an alias). The seed: the seven entity roots
  (`person`, `project`, `tool`, `organization`, `place`, `concept`,
  `other`) and the ten relation roots (`member_of`, `author_of`,
  `located_in`, `part_of`, `uses`, `created`, `prefers`, `works_on`,
  `owns`, `related_to`), each with a one-sentence definition and the
  aliases the prompt already collapses (`org`, `location`). `other` is a
  deliberate "unclassified" root, not a dumping ground.
- **D-O3 Legacy names are registered, never rewritten.** At v5, every
  distinct type string on existing entities and relationships is
  registered verbatim as an accepted `legacy` entry (an empty definition,
  flagged for review); the seed's aliases map to the seed. Rows keep
  their strings — which now name registry entries. Proven on a copy of
  the operator's database first: counts and sorted field digests
  identical before and after, reopened twice.
- **D-O4 The wire carries the precise type and its root.** `Entity.type`
  is the registry key; `Entity.root` is the seed ancestor derived by
  walking parents (the seven values). Type filters in
  `knowledge_find_entities` match the type or any descendant. The
  contract's closed `EntityType` enum becomes the key pattern plus the
  `root` enum.
- **D-O5 The extraction contract: reuse or propose.** The server appends
  a registry snapshot to the (still overridable) prompt: accepted types
  by kind with definition and parent, and pending proposals. The model
  returns `proposed_types: [{kind, name, definition, parent}]` — at most
  3 per session — and may use an accepted name/alias or one of its own
  valid proposals as a type. An undeclared type fails the attempt with
  the name in the error (no silent `other`). An omitted array (an older
  prompt override) reads as empty.
- **D-O6 Validation is deterministic and runs before any write.** Names:
  trimmed, lowercased, ASCII snake_case, ≤ 48 chars; definitions ≤ 240
  chars. A proposal's parent must be an accepted type of the same kind;
  the hierarchy is single-parent, acyclic, depth ≤ 3 below a root. Names
  and aliases are unique within a kind across all statuses. Caps: 128
  accepted and 64 pending types across both kinds; at capacity a valid
  proposal is recorded but the entity uses the parent, and the outcome
  says so. Reseeding, reparenting and merging are user-only.
- **D-O7 Promotion by evidence.** A proposal is one vote per distinct
  session (same normalized name and parent); the third vote accepts the
  type (the first definition stands; later ones are kept on their
  proposals); the user's accept is immediate after validation. Until
  promotion, entities typed with the proposal carry its accepted parent;
  no retroactive retyping. Retire blocks new assignments and keeps
  historical reads; seed roots cannot be retired; a type with live
  children cannot be retired.
- **D-O8 Relations in this slice.** Relation types live in the same
  registry with the same lifecycle. The distiller may propose them
  (votes count the same way). `knowledge_connect` rejects an unknown
  relation type with the accepted list and the proposal path (the agent
  learns the vocabulary instead of inventing it silently); create-on-miss
  for ENTITIES stays (slice 3 revisits it). No domain/range, no
  symmetric/inverse, no inference.
- **D-O9 One transaction per session.** `ApplyDistillation(ctx, batch)`
  on the trusted seam: in one LadybugDB transaction — the votes, the
  entity upserts (typed against the registry), the observations, the
  relationships, the success marker — then one `AlayaToolInvoked`-class
  outcome after commit; any failure rolls back everything and leaves the
  session retryable. This meets the spec's "atomic per-session write",
  which the current sequence of separate calls does not.
- **D-O10 Explainability surfaces.** The eighth tool `knowledge_schema`
  (read-only: `kind`, `status`, `limit`, `cursor`; returns key, name,
  definition, aliases, parent, status, support sessions, usage count,
  decided by/at) — the inventory becomes eight, closed. `GET
  /api/knowledge/types` (filters: kind, status; page) and `GET
  /api/knowledge/types/{key}`; `PATCH /api/knowledge/types/{key}` with
  `expected_revision` and one action — `accept` (a proposal), `retire`,
  `rename` (keeps the key, adds the old name as an alias). Settings →
  Advanced gets a "Knowledge types" card: the registry by kind and
  status, definitions and support, the three actions with confirmation.
  Only the daemon mutates the registry; clients use the generated
  clients (rule 5.5b holds).
- **D-O11 Evaluation.** A frozen fixture set of synthetic extractions —
  a paraphrase pair of one session, a retry duplicate (same session id),
  a synonym proposal, an invalid proposal (unknown parent / a cycle /
  a bad name), an undeclared type use — replayed through the real
  validation and promotion with no LLM; invariants asserted after each:
  unique names/aliases, acyclic, depth ≤ 3, retry idempotency (one vote
  per session), acceptance at the third distinct session, immediate user
  accept, retire/refuse rules. Recall floors unchanged (no lane changes).

## Risks

- Model drift: the model proposes a type per session. Bounded by the cap
  (3), by votes, and by the registry snapshot in the prompt; the error
  on an undeclared type names it, so the retry can fix it. Dead-letters
  stay observable.
- A proposal that never reaches three sessions lingers pending. Shown in
  the card as pending with its support; the user accepts or ignores.
- The atomic apply changes the distiller's write path (used by the
  operator's running daemon). Proven with injected failures at every
  step of the transaction; the marker is written last, inside it.
- The v5 migration adds tables and rows only; the proof on a copy gates
  the rollout.

## Migration

1. Stop every daemon. Copy `~/.zbot/data/alaya` aside.
2. Start the new daemon once: v5 creates the tables, seeds
   the roots, registers the legacy names, reopens twice on the copy in
   the test first.
3. Nothing to edit by hand: prompts override files keep working (an
   omitted `proposed_types` reads as empty).

## Open Questions

- None blocking. The caps (3 / 128 / 64 / 3) are hypotheses to revisit
  after the registry has grown for a while — recorded as constants in
  one place.
