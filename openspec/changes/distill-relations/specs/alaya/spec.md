## MODIFIED Requirements

### Requirement: The ontology is a registry in the database
The ontology SHALL live as data in the alaya database (schema version 6: version 5's registry tables plus `symmetric` on a type and the relationship contribution ledger): an `OntologyType` table with identity `id` ("kind:key") for entity AND relation types, seeded with the seven entity roots and the ten relation roots.

#### Scenario: A fresh database seeds the roots
- **WHEN** a database is created at schema version 5
- **THEN** the seven entity roots and the ten relation roots exist as accepted seed types, each with a definition and the prompt's aliases

#### Scenario: An entity type and a relation type may share a name
- **WHEN** an entity type `tool` and a relation type `tool` both exist
- **THEN** both are addressable — `entity:tool` and `relation:tool` — and neither shadows the other

#### Scenario: Existing names are registered, never rewritten
- **WHEN** a version 4 database with typed entities and relationships is opened
- **THEN** every distinct stored type string that is a valid key is registered verbatim as a retired legacy entry with its usage, no entity or relationship field changes, and a second open is a no-op

#### Scenario: The migration is proven on a copy first
- **WHEN** the version 4 → 5 step runs on a copy of a real database
- **THEN** record, entity, relationship and contribution counts and their sorted field digests are identical before and after, and every entity's precise type equals its root

#### Scenario: A symmetric verb stores one edge
- **WHEN** `related_to` is flagged symmetric and two sessions assert A→B and B→A
- **THEN** one edge exists with its endpoints ordered by id and two contributions; the display keeps each contribution's direction

#### Scenario: The v5 → v6 migration is proven on a copy first
- **WHEN** the step runs on a copy of a real database
- **THEN** every relationship's id, endpoints, type, confidence and provenance are identical before and after, no contribution is fabricated, and `related_to` is symmetric
