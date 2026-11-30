## MODIFIED Requirements

### Requirement: Relationship object

A relationship SHALL carry: an id (prefixed `rel_`), `from` and `to`
entity ids, a snake_case verb `type` (open vocabulary, e.g. `works_on`,
`prefers`, `located_in`), a `confidence`, `provenance`, and `created_at`.

#### Scenario: Relationship endpoints are entity ids
- **WHEN** a relationship created via name references is read back
- **THEN** its `from` and `to` fields contain resolved entity ids, not the input names

#### Scenario: A legacy edge is honest
- **WHEN** an edge created before contributions is read
- **THEN** it keeps its fields, reports `support: 1` from its creating provenance, and shows no contribution

## ADDED Requirements

### Requirement: Relationship contribution

A contribution SHALL record one corroboration of an edge: its id (derived from the edge, the session and the evidence so a replay is the same unit), the relationship id, the host-stamped provenance, the supporting record ids, the basis (`stated`, `implied`, `agent_assertion`), the requested type when it differs from the recorded one, and `created_at`. Contributions SHALL be append-only.

#### Scenario: An agent's repeated connect converges once
- **WHEN** `knowledge_connect` repeats the same edge within one execution
- **THEN** one contribution exists, the edge's confidence converged once, and a later execution adds a second unit
