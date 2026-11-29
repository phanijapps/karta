## ADDED Requirements

### Requirement: The knowledge types surface

The daemon SHALL expose `GET /api/knowledge/types` (filters `kind` and `status`, a page in the envelope), `GET /api/knowledge/types/{key}` (the type with its proposals), and `PATCH /api/knowledge/types/{key}` with `expected_revision` and one action — `accept` (a proposal), `retire`, or `rename` with the new `name`. Decisions SHALL be refused with a typed 409 on a stale revision, on a protected seed root, or on retiring a type with live children. Every client SHALL use the generated clients.

#### Scenario: List and decide
- **WHEN** a client lists the accepted entity types and accepts a pending one with its current revision
- **THEN** the list shows the type as accepted with the decision recorded, and a second accept with the old revision is refused with 409

#### Scenario: A seed root cannot be retired
- **WHEN** a client sends `retire` for `tool`
- **THEN** the daemon refuses with 409 and a typed code naming the reason
