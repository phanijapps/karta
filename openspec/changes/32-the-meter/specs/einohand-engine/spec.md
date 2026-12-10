# einohand-engine delta (32)

## ADDED Requirements

### Requirement: The run is told where it stands after every step

From a goal run's second step on, the request SHALL end with one request-only line on its last message: the step just finished out of the run's step budget, the context estimate of the request about to be sent (bytes/3), the run's completion tokens so far, and the elapsed time. The first request SHALL carry none; nothing of the line SHALL be stored or emitted.

#### Scenario: The meter follows each step
- **WHEN** a run takes two tool steps and then answers
- **THEN** the second request's last message ends with `[step 1 of 32 · context ≈ … tokens · … out so far · …]` and the third with `[step 2 of 32 · …]`, the first request carries no line, and no stored row contains one
