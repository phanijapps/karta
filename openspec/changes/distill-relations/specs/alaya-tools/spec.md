## MODIFIED Requirements

### Requirement: Connect tool semantics

`knowledge_connect` SHALL be idempotent on `(from, to, type)` — a repeat
converges confidence once per execution instead of duplicating — SHALL
accept only an accepted relation type (key, name or alias; a refusal lists
the accepted ones), SHALL treat an unresolved `ent_…` id as a dangling
reference (never a new entity named by an id), and SHALL still create a
missing endpoint by NAME, reporting the created endpoints.

#### Scenario: Connect by names creates and links once
- **WHEN** `knowledge_connect` links two names that have no entities yet, twice
- **THEN** both entities exist after the first call, one relationship exists, and the second call returns the same relationship id

#### Scenario: An unaccepted verb is refused
- **WHEN** `knowledge_connect` uses a verb that is not an accepted relation type
- **THEN** the call fails with `invalid_input` naming the verb and the accepted relation types, and no endpoint is created

#### Scenario: A dangling id is an error
- **WHEN** `knowledge_connect` names an endpoint `ent_missing` that does not resolve
- **THEN** the call fails as a dangling reference; no entity named `ent_missing` is created

### Requirement: Dossier tool semantics
`knowledge_about` SHALL resolve one target as an entity (name, alias, or id) first, else as a subject, and return: the entity with aliases or the subject summary, a page of active memory records referencing the target (newest first), and the knowledge neighborhood to a bounded depth (1–3, default 1), each relationship with its support summary. An unresolvable target returns an empty dossier, not an error.

#### Scenario: Orientation on a known entity
- **WHEN** `knowledge_about` targets an entity with memories and relationships
- **THEN** the dossier returns the entity with aliases, the referencing active records, and its neighborhood within the requested depth

#### Scenario: Unknown target is an empty dossier
- **WHEN** `knowledge_about` targets a name with no entity or subject match
- **THEN** the response is an empty dossier with no error

#### Scenario: Neighborhood respects depth bound
- **WHEN** a chain A→B→C exists and `knowledge_about` requests depth 1 from A
- **THEN** B appears in the neighborhood and C does not

#### Scenario: Edges carry their support
- **WHEN** an edge with three contributions from two sessions is read
- **THEN** the dossier shows it with `support: 2`, its basis mix and its first and last support times
