## MODIFIED Requirements

### Requirement: Extraction contract
The distiller SHALL send each unprocessed session's transcript with the distillation prompt, an authoritative server-owned output contract and a registry snapshot — appended to the default prompt AND to any override — requiring one JSON object: observations, entities, relationships (with `evidence_observations` and `basis`) and `proposed_types` (entity or relation; at most 3 per session). Every type used SHALL be accepted or a proposal of that extraction.
#### Scenario: Malformed LLM output fails the attempt
- **WHEN** the model returns unparseable or schema-invalid JSON
- **THEN** the session's attempt is counted and failed; no content is written to alaya

#### Scenario: Prompt override applies
- **WHEN** a distillation prompt file exists in the config directory
- **THEN** the distiller uses it, with the output contract and the registry snapshot appended after it

#### Scenario: An undeclared type gets one correction
- **WHEN** the model types an entity with a name that is neither accepted nor proposed in that extraction
- **THEN** one correction completion runs within the same attempt, naming the invalid labels and the valid choices; if the labels remain unresolved the attempt fails naming them and nothing is written

#### Scenario: A proposal is a reference until promotion
- **WHEN** the extraction proposes `editor` under `tool` and types entities `editor`
- **THEN** the proposal is one vote for that session and those entities carry the precise type `tool` until `editor` is accepted

#### Scenario: An undeclared relation type gets the same correction
- **WHEN** the model types a relationship with a verb that is neither accepted nor proposed in that extraction
- **THEN** the one correction completion names it with the entity labels; unresolved, the attempt fails naming it and nothing is written

## ADDED Requirements

### Requirement: Relation types are proposed and gated

Relation types SHALL go through the registry's proposal loop like entity types: votes match name + parent + definition, the third distinct session promotes, caps are shared, retire and re-accept revalidate. A relationship typed with a pending relation type SHALL be written under its verified accepted parent with the requested type recorded on its contribution, never relabelled later; with no accepted parent the edge is omitted and reported.

#### Scenario: The third distinct session promotes a relation type
- **WHEN** three sessions propose `competes_with` under `related_to` with the same definition and a fourth types relationships `competes_with`
- **THEN** the type is accepted, the fourth session's relationships carry it, and a same-session retry never voted twice

#### Scenario: A pending relation occurrence is written under its parent
- **WHEN** a session types a relationship `hangs_out_with` while that relation type is only proposed
- **THEN** the edge is written as `related_to` with the contribution recording `requested_type: hangs_out_with`, and the outcome says so

#### Scenario: A verb under a retired type is refused
- **WHEN** the distiller or the agent uses a verb whose relation type is retired
- **THEN** it is refused with the accepted relation types listed; nothing is written for it

### Requirement: Relationship evidence

A distilled `stated` or `implied` relationship SHALL cite at least one observation of the same extraction (by index) that this batch created or merged; `inferred` relationships SHALL be reported as candidates and not written. Each written relationship SHALL record a contribution: the host provenance, the supporting record ids, the basis and the requested type — one corroboration unit per session per edge, so a retry or re-execution adds none.

#### Scenario: Co-mention is not a predicate
- **WHEN** an extraction's observation mentions both endpoints but cites no observation for the relationship
- **THEN** the edge is reported as unsupported and not written

#### Scenario: A retry never inflates support
- **WHEN** the same session is distilled twice with the same evidence
- **THEN** the edge keeps one contribution, its confidence converges once, and its support count stays 1

### Requirement: Declared-only endpoints

The distiller's relationship endpoints SHALL resolve (name, alias or id) to entities declared by the same extraction and not omitted; an endpoint that resolves to a stored entity outside the declaration SHALL be skipped and reported.

#### Scenario: An existing but undeclared endpoint is skipped
- **WHEN** a relationship names an entity that exists in the store but is not among the extraction's declared entities
- **THEN** the edge is skipped and the outcome names the endpoint; nothing links the stored entity
