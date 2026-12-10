# einohand-engine delta (33)

## ADDED Requirements

### Requirement: The model decides whether to continue past the step bound

At a goal run's step bound, and under a ceiling of 96 steps per run, the engine SHALL ask the model in one tool-free request for exactly one JSON decision: finish, or continue with a number of additional steps (at most 16) and a reason. A well-formed continue SHALL extend the run by that number (cut to the ceiling) without consuming a budget step; any other reply — finish, malformed, out of range, a model error — SHALL end the run with one tool-free request whose reply is the final answer. At the ceiling the model SHALL NOT be asked. The run SHALL never stop at the bound without the model's words, and every decision SHALL be recorded on the Timeline.

#### Scenario: The model asks for more steps
- **WHEN** a run reaches its bound and the checkpoint reply is `{"decision":"continue","additional_iterations":2,"reason":"synthesis left"}`
- **THEN** the run continues for two more steps, the Timeline carries the request and the grant, and the next bound asks again

#### Scenario: The model finishes, or cannot say
- **WHEN** the checkpoint reply is `finish`, not a decision, or asks for an out-of-range number
- **THEN** the engine makes one tool-free request for the answer and the run completes with that answer

#### Scenario: The ceiling
- **WHEN** a run's bound reaches 96 steps
- **THEN** the model is not asked again and the final answer comes at once; a request past the ceiling is cut to it

#### Scenario: The person grants steps
- **WHEN** `POST /api/sessions/{id}/continue` grants steps to a live run
- **THEN** the run's bound grows by that number without a checkpoint at that bound, the Timeline records the grant, and the response carries the bound as it will stand

#### Scenario: No live run
- **WHEN** the grant arrives with no run in flight
- **THEN** the endpoint answers 409 and nothing is queued
