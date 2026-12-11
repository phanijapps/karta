# chat-modes delta (39)

## ADDED Requirements

### Requirement: Quick Chat clears junk under the same policy as research

A Quick Chat request SHALL apply the same context policy as a research run — the oldest tool results cleared when the request's estimate reaches half the model's input limit, the newest four kept, an event on the Timeline — before each round's request of the send, so a round's own result is measured before the next request. The model's ceiling SHALL come from the same budget chain the engine uses, and the policy SHALL come from the same registry — a model mapped to the bare input guard clears nothing (Quick Chat adds no refusal of its own); a model whose ceiling is unknown SHALL clear nothing. The stored transcript SHALL keep its full text.

#### Scenario: A long chat with large tool results
- **WHEN** a Quick Chat send's history holds tool results whose estimate is over half the model's limit
- **THEN** the request carries stubs for the oldest of them and the full text for the newest, and `compaction_triggered` is on the Timeline

#### Scenario: A round's own result fills the context
- **WHEN** a send's tool round returns a result large enough that the next round's request is over half the model's limit
- **THEN** the older read tool results are stubs, the result the model has not read yet is intact, and the next round's request is sent

#### Scenario: A model on the bare input guard
- **WHEN** `compaction.freehand_models` maps the model to `input-guard` and the send's history is over half the limit
- **THEN** the request is sent as composed and no `compaction_triggered` event is recorded

#### Scenario: An unknown ceiling
- **WHEN** the model's input ceiling cannot be resolved
- **THEN** the request is sent as composed and nothing is cleared
