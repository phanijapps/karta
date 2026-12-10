# simple-chat delta (29)

## MODIFIED Requirements

### Requirement: Sending exchanges one bounded completion with basic tools

A send SHALL append the user message, then produce the assistant reply via an OpenAI-compatible chat completion over the compaction-aware root-context window. Built-in tools (`clock.now`, `echo`) are offered; requested tools execute (intent persisted BEFORE execution) with a fixed small round cap. The final round SHALL offer no tools and SHALL tell the model, in the request only, that its tool rounds are spent; a tool call there SHALL be neither executed nor stored, and the send SHALL end with an assistant answer — the model's text after being told once more, or an honest spent answer — never a failure. A failed send keeps the user row and every committed intermediate row, appends no final-answer row, and reports the typed failure.

#### Scenario: Plain round trip

- **WHEN** the user sends text with a reachable model selected
- **THEN** the user row and one assistant row are appended and returned

#### Scenario: One tool round

- **WHEN** the model requests `clock.now` before answering
- **THEN** the intent row, a tool row recording the result, and the final assistant answer are appended in order

#### Scenario: Tool rounds are bounded

- **WHEN** the model keeps requesting tools past the round cap
- **THEN** the daemon stops offering tools, tells the model its rounds are spent, and completes with an assistant answer instead of looping

#### Scenario: A tool call on the final round still answers

- **WHEN** the final round's response carries a tool call although none was offered
- **THEN** that call is neither executed nor stored, the request-only note is not a transcript row, and the send ends with the model's next text as the assistant answer

#### Scenario: The spent answer

- **WHEN** the model still calls a tool after the note
- **THEN** the send ends with an assistant row carrying the response's text, or the spent answer when it has none — never a failure

#### Scenario: Failure after a tool round keeps committed rows

- **WHEN** the provider fails on the follow-up completion after a tool round committed
- **THEN** the user row and the tool-round rows remain, no final-answer row exists, and the typed failure is returned
