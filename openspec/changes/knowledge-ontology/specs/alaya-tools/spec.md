## MODIFIED Requirements

### Requirement: Knowledge tools

The alaya capability SHALL expose exactly four knowledge-domain tools: `knowledge_connect` (idempotent typed relationship upsert; entity endpoints resolved or created by name; the relation type must be accepted), `knowledge_find_entities` (prefix/type search; a type filter includes the type's descendants), `knowledge_about` (dossier bridge), and `knowledge_schema` (read-only: the ontology's types with definitions, parents, status, support and usage).

#### Scenario: Tool inventory is complete and closed
- **WHEN** a client enumerates the alaya tools
- **THEN** exactly the eight tools above are listed across the two namespaces, each with its schema

#### Scenario: The schema tool explains a type
- **WHEN** `knowledge_schema` is called for kind `entity` and status `accepted`
- **THEN** each type returns its key, name, definition, aliases, parent, support sessions and usage count

### Requirement: Connect tool semantics

`knowledge_connect` SHALL be idempotent on `(from, to, type)` — a repeat bumps confidence and mention metadata instead of duplicating — and SHALL create missing endpoint entities by name. A relation type that is not accepted SHALL be refused with the accepted relation types listed (never silently rewritten to `related_to`).

#### Scenario: Connect by names creates and links once
- **WHEN** `knowledge_connect` links two names that have no entities yet, twice
- **THEN** both entities exist after the first call, one relationship exists, and the second call returns the same relationship id

#### Scenario: An unknown relation type is refused
- **WHEN** `knowledge_connect` is called with type `part_of` reversed as `of_part`
- **THEN** the call is refused listing the accepted relation types and the relationship is not written

### Requirement: Entity search tool semantics

`knowledge_find_entities` SHALL return a page of entities matching a prefix (over names and aliases) and an optional type filter — matching the type or any of its descendants — ordered by match rank then name then id; each result carries the type and its root.

#### Scenario: Alias prefix matches
- **WHEN** an entity has alias `Postgres` and `knowledge_find_entities` queries prefix `postg`
- **THEN** the entity is returned

#### Scenario: A root filter finds the subtypes
- **WHEN** `knowledge_find_entities` filters by type `tool` and an entity is typed `editor`
- **THEN** the entity is returned with `type: editor`, `root: tool`
