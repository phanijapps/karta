## ADDED Requirements

### Requirement: The relationship detail endpoint

The daemon SHALL expose `GET /api/knowledge/relationships/{id}` (read-only, `Cache-Control: no-store`, the GET policy of every other read): the relationship with its derived summary (support, basis mix, first/last support) and its type's definition and registry status, plus its contributions — each with its provenance, basis, requested type and supporting records (bounded). An unknown id is 404.

#### Scenario: The evidence of an edge
- **WHEN** a client sends `GET /api/knowledge/relationships/{id}` for an edge with two contributions
- **THEN** the body lists both contributions with their provenance, bases, record ids and the records themselves, and the type's definition and status

#### Scenario: An unknown edge is 404
- **WHEN** the id does not exist
- **THEN** the daemon answers 404 `not_found`

#### Scenario: The dossier's edges carry their summary
- **WHEN** a client reads a dossier
- **THEN** every relationship carries `support`, `basis`, `first_supported_at` and `last_supported_at`, and the entity type schema carries `symmetric`
