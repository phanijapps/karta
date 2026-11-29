## MODIFIED Requirements

### Requirement: Extraction contract

The distiller SHALL send each unprocessed session's transcript with the distillation prompt and a server-owned snapshot of the ontology (accepted types with definitions and parents, plus pending proposals), requiring one JSON object: observations, entities, relationships and `proposed_types` (kind, name, definition, parent — at most 3 per session). Every type used SHALL be an accepted name or alias or one of that extraction's valid proposals; an undeclared type fails the attempt naming it.

#### Scenario: Malformed LLM output fails the attempt
- **WHEN** the model returns unparseable or schema-invalid JSON
- **THEN** the session's attempt is counted and failed; no content is written to alaya

#### Scenario: Prompt override applies
- **WHEN** a distillation prompt file exists in the config directory
- **THEN** the distiller uses it instead of the embedded default, with the ontology snapshot appended

#### Scenario: An undeclared type fails the attempt
- **WHEN** the model types an entity with a name that is neither accepted nor proposed in that extraction
- **THEN** the attempt fails with the name in the error and nothing is written

#### Scenario: A proposal under the cap
- **WHEN** the extraction proposes `editor` under `tool` with a definition
- **THEN** the proposal is recorded as one vote for that session and entities typed `editor` carry `tool` until the proposal is accepted

### Requirement: Mapping to alaya contracts

Observations SHALL map onto alaya's closed kind enum and tags (dot-keys and epistemic classes become tags); entity types SHALL resolve to accepted ontology types by name or alias, or to the parent of a pending proposal the extraction itself made — never collapsed to `other`; relationship types SHALL be accepted relation types; procedures become `kind=procedure` observations. The distiller emits evidence only: no overwrites, no resurrections.

#### Scenario: A distilled update converges instead of overwriting
- **WHEN** a session restates a known preference in different words
- **THEN** the existing record's confidence converges (or a new record is created); no key-based overwrite occurs

#### Scenario: A stale re-extraction is ignored
- **WHEN** extraction reproduces content matching a superseded record
- **THEN** the write disposition is `ignored_superseded` and the correction chain is untouched

#### Scenario: An alias resolves to the canonical type
- **WHEN** the model types an entity `org`
- **THEN** the entity carries the key `organization` and its root `organization`

### Requirement: Atomic per-session write

Each session's distilled output SHALL commit as ONE transaction: the registry votes, the entity upserts, the observation batch, the relationship connects and the success marker; a failure on any of them rolls back all of them, leaving the session unmarked for retry. One outcome SHALL be emitted after commit.

#### Scenario: Mid-batch failure leaves no partial state
- **WHEN** a storage failure occurs partway through a session's batch
- **THEN** no observation, entity, relationship, vote or marker from that session persists and the session remains unprocessed

## ADDED Requirements

### Requirement: Type promotion by evidence

A proposal SHALL count as one vote per distinct session (the same normalized name under the same parent); the third distinct session's vote SHALL accept the type automatically (the first definition stands); an operator's accept SHALL be immediate after validation. Until acceptance, entities typed with the proposal carry its accepted parent; no retroactive retyping.

#### Scenario: Three sessions accept a type
- **WHEN** sessions A, B and C each propose `editor` under `tool` and a retry of A proposes it again
- **THEN** the type is accepted after C's vote with support 3, A's retry adding none

#### Scenario: An invalid proposal is refused, the extraction stands
- **WHEN** a proposal names an unknown parent or would form a cycle
- **THEN** that proposal is refused with its reason, recorded as evidence, and the rest of the extraction is written

#### Scenario: The cap holds
- **WHEN** 64 types are pending and a session proposes another
- **THEN** the proposal is recorded, the entities typed with it carry its parent, and the outcome reports the cap

### Requirement: Proposal validation

Every proposal SHALL pass deterministic validation before any write: a trimmed, lowercased, ASCII snake_case name (≤ 48 chars), a definition (≤ 240 chars), an accepted same-kind parent, a single-parent acyclic hierarchy at most three edges below a root, names and aliases unique within a kind across all statuses, and caps of 128 accepted and 64 pending types. A refused proposal is recorded as evidence with its reason; the rest of the extraction stands.

#### Scenario: A bad name is refused
- **WHEN** a proposal names a type `Data Base!`
- **THEN** it is refused with the name rule quoted and nothing of it is written as a type

#### Scenario: A retired parent is not a parent
- **WHEN** a proposal names a retired type as its parent
- **THEN** it is refused and the proposing entities carry the retired type's nearest accepted ancestor
