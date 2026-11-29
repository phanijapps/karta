## ADDED Requirements

### Requirement: The memory browse endpoints

The daemon SHALL expose four read-only endpoints over Alaya through a narrow injected reader: `GET /api/memory/records` (hybrid recall with the agent's filters, paged), `GET /api/memory/records/{id}/history` (the revision chain), `GET /api/knowledge/entities` (typed search, paged) and `GET /api/knowledge/entities/{id}` (the dossier). Schemas are the existing `MemoryRecord`, `RecallHit`, `Entity`, `Relationship`, `Dossier` and the page envelope; errors use the existing `Error` envelope.

#### Scenario: A query returns ranked records with lane attribution
- **WHEN** a client sends `GET /api/memory/records?q=package%20manager&limit=5`
- **THEN** the daemon answers a page of hits (`record`, `score`, `lanes`) ranked exactly as the agent's `memory_recall` would rank them, with `next_cursor` when more exist

#### Scenario: Filters narrow the recall
- **WHEN** a client adds `kinds=preference&tags=user.tooling&entity_id=ent_pnpm`
- **THEN** only records matching every filter are returned, in the same ranking

#### Scenario: The revision chain is readable
- **WHEN** a client sends `GET /api/memory/records/{id}/history` for a record that was corrected once
- **THEN** the page lists the superseded record and the correction, oldest first, with provenance and timestamps

#### Scenario: Entity search expands a type to its descendants
- **WHEN** a client sends `GET /api/knowledge/entities?q=neo&type=tool` and `editor` is an accepted type under `tool`
- **THEN** entities typed `tool` or `editor` are returned

#### Scenario: The dossier of an entity
- **WHEN** a client sends `GET /api/knowledge/entities/{id}?depth=1`
- **THEN** the daemon answers the anchor, the records referencing it and its neighbourhood (entities and relationships with both endpoints); an unknown id is 404

#### Scenario: The daemon's internal index never surfaces
- **WHEN** a resource-index record would match a query
- **THEN** it is dropped from the page — exactly as the agent's tool drops it

#### Scenario: Semantic recall off is visible in the ranking
- **WHEN** the embedding producer is off and a query runs
- **THEN** the keyword (and graph) lanes answer, no hit carries the `vector` lane, and the daemon's health state explains why

#### Scenario: Errors use the typed envelope
- **WHEN** a query exceeds the limits (`limit` > 100, `depth` > 3) or Alaya is unavailable
- **THEN** the daemon answers the existing `Error` envelope with the typed code (`invalid_input`, `unavailable`), never a bare 500
