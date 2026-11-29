# Findings — knowledge-ontology

## Research (kept in the change)

- `research-prior-art.md` (gpt-6.1-sol): ontology-as-data, stable ids with
  definitions, propose → verify → promote, three-session eligibility, a
  shallow single-parent taxonomy, conservative aliases, soft relation
  signatures, retrieval-grounded evaluation — with sources.
- `research-design-draft.md` (gpt-6.2-sol): the registry, the fourth
  array, validation and caps, the atomic apply, the surfaces, a
  self-critique — grounded in the code.

## The operator's graph, read raw (the copy proof's histogram)

69 relationships carry 15 distinct labels: 9 seed labels (`part_of` ×21,
`related_to` ×15, `uses` ×11, `created` ×2, `owns` ×2, `member_of` ×2,
`works_on` ×2, `located_in` ×2, `author_of` ×1) and 6 custom ones —
`competes_with` ×3, `operates_in` ×3, and four one-offs (`intervenes_in`,
`sensitive_to`, `pegged_against`, `reports_on`, `ticker_of`). Under D-O3
the custom labels are registered as retired legacy entries for review —
the two real predicates are obvious accepts, the one-offs stay retired or
get retired by the user. Entities: 83 across the seven roots (`other`
×26, `tool` ×19, `organization` ×17, `concept` ×16, `project` ×5).

## G1 — adversarial review of the plan (zbot-reviewer on gpt-6.2-sol, read-only, 2026-11-30)

Verdict "revise before sign-off": 8 P1 / 1 P2 — all taken; the plan got
simpler.

| # | Sev | Finding | Disposition |
|---|---|---|---|
| 1 | P1 | The migration mistook historical usage for approval (verbatim ACCEPTED legacy entries) and left non-seed legacy entities without a root | **Taken**: legacy entries are retired + legacy + a review definition (readable, non-assignable, no manufactured votes); entity names under `other`; invalid strings stay on their rows; the proof prints counts by raw label |
| 2 | P1 | Registry identity underspecified across kinds (a global key PK; `tool` as both an entity and a relation type); the wire change to `Entity.type` was needlessly breaking | **Taken**: identity is `(kind, key)` → `id` "kind:key"; `Entity.type` stays the coarse root, `ontology_type` is the precise key (a new column, backfilled); descendant filters and refinement specified |
| 3 | P1 | One unknown label could dead-letter a sound session (~33% of first outputs at a 2% per-use error rate); proposal reference vs assignment conflicted; an older override's "exactly three fields" would survive | **Taken**: ONE correction completion within the attempt, then a named failure; a pending proposal is a reference (parent until promotion; the crossing batch may assign); ≤ 3 total per session; the authoritative contract appended to BOTH prompt paths |
| 4 | P1 | Promotion conflated incompatible evidence; `UpsertEntityByName` never changes an existing entity's type, so promotion could leave usage at zero | **Taken**: votes match name + parent + definition (the prompt asks for the pending definition verbatim); conflicts are visible and do not count; refused evidence persisted; a narrow refinement (accepted ancestor → named accepted descendant on a fresh mention); never bulk |
| 5 | P1 | The transaction seam and the event rule were not executable as specified (public seams relock; `setMeta` under `d.mu`; "one event per operation" unchanged) | **Taken**: a transaction-scoped path over the locked helpers under `s.mu` once, no nested `ApplyObservations`, a locked marker write; observability MODIFIED: one logical operation → one event |
| 6 | P1 | Quotas and decision explanations were not durable or actionable | **Taken**: D-O12 + a requirement — `accepted_limit` / `pending_limit`, evidence kept, no automatic reconsideration, quota usage on the surface |
| 7 | P1 | The HTTP plan left the plugin boundary and typed conflicts to inference; the mutation guard is not authentication | **Taken**: a narrow `OntologyService` injected from `cmd/zbotd`; typed 409 bodies; the shutdown token pattern |
| 8 | P2 | Scope: relation proposals, the relation write gate and rename could wait; the eighth tool touches both binding requirements and the merged-provider counts | **Taken in part**: relation proposals, the relation gate and rename → slice 3; the eighth tool stays (agent explainability is the point) with its inventory/binding/count updates named in the tasks |
| 9 | P1 | Rollout and verification were not reproducible (`ALAYA_MIGRATION_COPY` undefined; registration on every open; no newer-schema refusal; plain `task verify`) | **Taken**: the gate order; the env var defined; registration guarded by version (and by an intermediate-shape check); newer schemas refused; `CONTRACT_CHANGE=1 task verify` |

## Found in flight

- The dev stack's live-reload rebuilt the daemon with an INTERMEDIATE v5
  shape (keyed by `key`, legacy entries accepted) while the stack was up,
  and it opened the operator's database. The open now detects that shape
  and recreates the registry tables (they held seed and legacy rows only
  — never user data), then seeds and registers under the final rules. The
  copy proof on a fresh copy of the live database passed after the fix.

## Found while implementing (after G1)

- **The dev stack's live-reload rebuilt the daemon with an INTERMEDIATE
  v5 shape** (the registry keyed by `key`, legacy entries accepted) while
  the stack was still up, and it opened the operator's database. The open
  now detects that shape and recreates the registry tables — they held
  seed and legacy rows only, never user data — then seeds and registers
  under the final rules. The copy proof on a fresh copy passed afterwards.
- **A MATCH that finds nothing makes CREATE a silent no-op in
  LadybugDB**: a relationship to a missing entity would have vanished
  without a word inside the batch. The driver's locked connect now
  verifies both endpoints and fails the batch (rollback) — the real
  driver's rollback test uses exactly that failure.
- **Proposal evaluation must not write.** The first draft recorded votes
  during preparation (reads), which would have left a vote behind when an
  undeclared type refused the batch before its transaction. Preparation
  is now pure: the batch carries the registry writes (votes, new pending
  rows, promotions) and the driver commits them with everything else.
- **A session's latest proposal wins** (MERGE keeps the first → SET): a
  corrected retry must be able to vote.
- **`UpsertEntity` naming only the root means exactly that root**: the
  first draft resolved an empty precise type to `other` — a caller that
  says `organization` got `other`. The precise type defaults to the
  named root's own type.
- **Refused evidence for a type that never got a row is stored but not
  listable through GetType** (no type row to attach it to); the batch's
  outcome account reports it to the distiller's log. Recorded for slice 3
  (a "refused proposals" listing on the card).
- **The registry's first real look at the operator's graph**: 15 distinct
  relation labels across 69 relationships — 9 seed labels and 6 custom
  ones (`competes_with` ×3, `operates_in` ×3 and four one-offs), now
  registered as retired legacy entries for the operator's review.
