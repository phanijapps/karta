# config-plane delta (35b)

## ADDED Requirements

### Requirement: The skill index's semantic model

`skills.semantic_model` SHALL be an optional qualified `provider/model-id` naming the model that writes the skill index's semantic fields; absent, the cheapest configured model is chosen. A malformed value SHALL fail loading, naming the key.

#### Scenario: An operator names the model
- **WHEN** config sets `skills.semantic_model: p/m`
- **THEN** `p/m` writes the fields whenever it names a configured model

#### Scenario: The key is absent
- **WHEN** config does not set `skills.semantic_model`
- **THEN** the cheapest configured model writes the fields

#### Scenario: A malformed value
- **WHEN** config sets `skills.semantic_model: just-a-name`
- **THEN** loading fails naming `skills.semantic_model`
