## ADDED Requirements

### Requirement: The registry shows symmetric verbs

The Knowledge types card SHALL show a relation type's `symmetric` flag and SHALL NOT edit it in this slice.

#### Scenario: A symmetric verb is visible
- **WHEN** the card lists relation types
- **THEN** `related_to` shows "symmetric" and the other roots do not
