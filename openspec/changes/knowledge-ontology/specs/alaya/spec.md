## ADDED Requirements

### Requirement: The ontology is a registry in the database

The ontology SHALL live as data in the alaya database (schema version 5): an `OntologyType` table — kind, an immutable snake_case `key`, `name`, `definition`, `aliases`, a single `parent_key`, status (`proposed` | `accepted` | `retired`), origin, decision provenance, revision — and a `TypeProposal` table with one proposal per type per session as evidence. Support and usage are derived by query. No learned type becomes schema.

#### Scenario: A fresh database seeds the roots
- **WHEN** a database is created at schema version 5
- **THEN** the seven entity roots and the ten relation roots exist as accepted seed types, each with a definition and the prompt's aliases

#### Scenario: Existing names are registered, never rewritten
- **WHEN** a version 4 database with typed entities and relationships is opened
- **THEN** every distinct stored type string is registered verbatim as an accepted legacy entry, no entity or relationship row changes, and a second open is a no-op

#### Scenario: The migration is proven on a copy first
- **WHEN** the version 4 → 5 step runs on a copy of a real database
- **THEN** record, entity and relationship counts and their sorted field digests are identical before and after

### Requirement: Operator decisions on the registry

Only the daemon SHALL mutate the registry. An operator SHALL be able to accept a proposal (immediately, after validation), retire a type (no new assignments; historical reads keep resolving; seed roots and types with live children are refused), and rename a type (the key stays; the old name becomes an alias) — each against an expected revision, each recorded with who decided and when.

#### Scenario: Retire blocks new assignments
- **WHEN** a type is retired and a write names it
- **THEN** the write is refused with the accepted types listed, and existing entities of that type still read back with it

#### Scenario: A stale revision is refused
- **WHEN** a decision arrives with a revision older than the type's current one
- **THEN** it is refused and the current revision is returned
