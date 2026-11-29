## MODIFIED Requirements

### Requirement: Entity object

An entity SHALL carry: a server-assigned id (prefixed `ent_`), a `type` — the key of an accepted ontology type, resolved from a name or alias on write — and the `root` it descends from (one of `person`, `project`, `tool`, `organization`, `place`, `concept`, `other`), `name`, a `normalized_name` (NFC, casefold, collapsed), normalized `aliases`, `confidence`, `mention_count`, `last_mentioned_at`. An undeclared or retired type is refused on write with the accepted types listed.

#### Scenario: Alias normalization on write
- **WHEN** an entity is upserted with alias `"  PostGres "`
- **THEN** the stored alias is the normalized form `postgres` and matches later name references of any casing

#### Scenario: A type under a root
- **WHEN** an entity is upserted with type `database`, an accepted type under `tool`
- **THEN** it reads back with `type: database` and `root: tool`, and a search for type `tool` returns it

#### Scenario: An undeclared type is refused
- **WHEN** an entity is upserted with a type that is not accepted and not an alias of one
- **THEN** the write is refused naming the type and listing the accepted ones

## ADDED Requirements

### Requirement: Ontology type object

An ontology type SHALL carry: `kind`, the immutable `key`, `name`, `definition`, `aliases`, `parent_key` (empty for a root), `status`, `origin`, `support` (distinct sessions proposing it), `usage` (entities or relationships typed with it), `decided_by`, `decided_at`, and `revision`. A proposal SHALL carry the type key, the session, the proposed definition and parent, and host-stamped provenance.

#### Scenario: A pending type shows its support
- **WHEN** two distinct sessions have proposed `editor` under `tool`
- **THEN** the type reads `proposed` with `support: 2` and both proposals are listed with their sessions
