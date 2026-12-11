# agent-engine delta (37)

## ADDED Requirements

### Requirement: The loop asks a context policy before every send

Before every model request — the step's, the budget checkpoint's and the final answer's — the engine SHALL ask the model's context policy (`Check`) with the request as the input guard measures it: the serialized messages plus the tool definitions, and the model's input ceiling when known. The input guard SHALL be the default policy, its refusal and its event unchanged. The composition root MAY map a model to another policy by its qualified name; a model with none SHALL get the default.

#### Scenario: The default refuses as before
- **WHEN** a model's input ceiling is one byte and no policy is mapped to it
- **THEN** the request is refused before the provider is called and an `agent_step` names the refused estimate

#### Scenario: A mapped policy decides
- **WHEN** the composition root maps the model to a policy that lets the same request through
- **THEN** the provider is called, the policy saw the request as measured, and no refusal is emitted

#### Scenario: A name that is no policy yet
- **WHEN** `compaction.freehand_models` names a policy that does not exist
- **THEN** one line at boot names the key, the model and the name, and the input guard applies
