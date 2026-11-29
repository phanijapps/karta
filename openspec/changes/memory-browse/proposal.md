# Proposal: memory-browse — memory you can see

## Intent

Make Alaya's memory and knowledge graph **visible to the operator**. Two
slices (`memory-recall-embeddings`, `knowledge-ontology`) taught the
system to remember, recall and type — and none of it can be looked at:
the contract has no endpoint for memory records or knowledge entities
(`/api/knowledge/types` is the registry only), the frontend has no memory
view, and a recall in the Timeline shows as `alaya_tool_invoked
{tool, outcome}` — never *what* was recalled. The operator cannot check a
wrong memory, see what a session taught, or follow an answer back to the
records behind it.

This change adds a **read-only browse surface**: four GET endpoints over
the reads that already exist and are tested on `alaya.System` (hybrid
recall, the revision chain, typed entity search, the dossier), and a
**Memory view** in the shell — a main-navigation destination with two
panes (Search: records with provenance; Graph: entities and their
neighbourhood) — plus, in the chat's Work tab, the **memories an agent
used in a turn**, rendered from the recall's own tool outcome. No new
intelligence, no writes, no migration.

## What changes

- **Contract 0.4.0 → 0.5.0** (CONTRACT_CHANGE): `GET /api/memory/records`
  (hybrid recall with the agent's pipeline: `q`, `kinds`, `tags`,
  `subject`, `entity_id`, `since`, `until`, `limit`, `cursor`; each hit
  is the record, its score and its lanes), `GET
  /api/memory/records/{id}/history` (the revision chain, superseded
  records visible), `GET /api/knowledge/entities` (`q`, `type`, `limit`,
  `cursor`; a type filter expands to accepted descendants), `GET
  /api/knowledge/entities/{id}` (the dossier: the anchor, the records
  referencing it, the depth-1 neighbourhood). Reuses the existing schemas
  (`MemoryRecord`, `Entity`, `Relationship`, the page envelope).
- **Server**: a narrow `AlayaReader` interface injected from `cmd/zbotd`
  (the plugin boundary holds), handlers in `internal/server`; the
  daemon-internal resource-index kinds never surface (the same drop the
  agent tool applies); reads follow the loopback posture and the bearer
  when one is configured, like every other read.
- **Frontend**: a `memory` feature (FSD: `features/memory`) — the Memory
  view with Search and Graph panes, states (loading, empty, daemon down,
  semantic recall off), keyboard and screen-reader parity, a depth-1 SVG
  neighbourhood (no graph library); a new main-navigation row (desktop
  shell). In `features/chat-stream`, recall steps render their outcome
  (records as chips with score and lanes) instead of raw JSON.
- **Conformance**: scenarios `memory.search` and `knowledge.entities`
  on both clients (Go driver + Playwright tag); the CLI stays
  contract-only (no new command — a `zbot memory` command is a follow-up).
- **Docs**: `docs/development/cli.md`, `docs/product/product-context.md`
  (the Memory view), `backend/alaya/AGENTS.md` (the exported reads),
  `frontend/AGENTS.md` (the feature folder).

## Why this, why now, why so small

- **The results already exist** — 1,172 records, 83 entities, 69
  relationships on this machine — and are invisible. Visibility turns two
  slices of work into something the operator can use and judge, and turns
  data-quality problems (26 `other` entities, seven retired labels in
  use) into visible tasks instead of a histogram in a sign-off.
- **Read-only**: no cap semantics, no migration, no distiller change, no
  review of data safety — the review rounds are about the contract shape
  and the UI. Every read exists; the handlers are glue.
- **It is the precondition for slice 3** (`distill-relations`): the
  relationships and their missing evidence become visible before they
  are grown.

## Out of scope (recorded, not forgotten)

Editing or deleting records from the UI (agents never delete; the
operator's delete path is a separate decision); live push of new
memories (no SSE topic for Alaya — the view refreshes on open and on
request; a follow-up); graph depth beyond 1 and traversal (slice 3); a
`zbot memory` CLI command; relation-type proposals and rename (slice 3).
