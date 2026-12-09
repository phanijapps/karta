# chat-modes

## MODIFIED Requirements

### Requirement: Two session types, no mode toggle

The chat surface SHALL support exactly two session TYPES:
`chat` (ONE persistent quick-chat session, id `default`, always
exists) and `research` (many, each its own conversation). The type
SHALL be set at creation and IMMUTABLE afterwards; there SHALL be no
mode field on chat sends and no mode toggle in the UI — the active
session's type IS the mode.

- **Chat sessions** run the LEAN pipeline: no intent analysis, no ward
  tools, no delegation; memory recall and the persona still run. Their
  TOOL SURFACE follows the build's engine (24): the eino build offers
  the chat plane's typed memory and knowledge tools; the einohand build
  offers exactly one tool, einohand's `bash`, through which the same
  capabilities are reached as `karta …` commands executed under their
  inner names.
- **Research sessions** run the FULL pipeline through the engine:
  intent analysis, skills provision, ward tools, delegation, progress
  budgets.

#### Scenario: Quick chat answers directly

- **WHEN** a user sends a greeting in the quick-chat session
- **THEN** the intent middleware is skipped entirely (no LLM analysis
  call), the lean chat prompt composes, and the reply arrives without
  a Task Analysis section

#### Scenario: A research session runs the full pipeline

- **WHEN** the user creates a research session and sends a message in
  it
- **THEN** the full pipeline runs: intent analysis, the composed
  system prompt with Task Analysis, ward tools offered, delegation
  available

#### Scenario: No mode field anywhere

- **WHEN** any client sends a chat message
- **THEN** the request carries `session_id` (not a mode); the service
  loads the session and routes by its type

#### Scenario: Memory runs in BOTH types

- **WHEN** a chat-session message references a prior fact
- **THEN** alaya recall injects the fact — the type gates the
  pipeline, not the knowledge

#### Scenario: Quick chat on the einohand build offers one tool

- **WHEN** the einohand build runs a quick-chat exchange
- **THEN** the model is offered exactly one tool definition (`bash`), a
  `karta memory …` command runs the chat plane's guarded memory
  capability under its inner name, and the transcript's tool row
  records that inner name for an executed verb

#### Scenario: Quick chat on the eino build is unchanged

- **WHEN** the eino build runs a quick-chat exchange
- **THEN** the model is offered the chat plane's typed tools, as before
