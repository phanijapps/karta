# system-prompt

## MODIFIED Requirements

### Requirement: Dynamic sections are appended per surface

The dynamic sections SHALL be named inputs a kind lists in its chosen
order: research carries `context` (recall from BOTH alaya domains),
`task_analysis` (the intent middleware), the ward step and `skills`
(provisioned skill bodies), supplied by the goal-run wrapper, and `budget` (the run's step budget,
with or without an analysis); the ward step
SHALL be engine-specific — `eino.ward_step` names `ward_use(<name>)`,
`einohand.ward_step` names `karta ward use NAME` — each rendered only for
its engine; Quick Chat
carries `context` supplied by the chat service, in the same system message
as its static sections; the `eino.roster` section of both kinds is the
marker the eino engine (and the chat exchange) fills with the tools it
offers. Agent-named runs SHALL render
the research kind's dynamic sections only — the engine appends them to the
agent's own body. A section whose input renders empty SHALL be omitted.

#### Scenario: The ward step names the engine's own verb

- **WHEN** the research kind is rendered for eino and for einohand with a
  `use_existing` recommendation
- **THEN** eino's prompt carries `ward_use("stock-analysis")` and the hand
  build's carries `karta ward use stock-analysis`, each inside `<ward_step>`

#### Scenario: Goal run carries the full stack

- **WHEN** a goal run starts with a successful analysis
- **THEN** the system prompt carries the static sections, then
  `<context>`, `<task_analysis>`, `<ward_step>` (when a ward is
  recommended) and `<skills>` in the kind's order

#### Scenario: Chat stays light

- **WHEN** a chat run starts
- **THEN** the system message carries the quick-chat kind and no Task
  Analysis, Skills, or Active Ward section

#### Scenario: A delegated run keeps the agent's identity

- **WHEN** an agent-named run starts
- **THEN** the engine receives only the research kind's dynamic sections,
  appended to the agent's own body

#### Scenario: The hand build is told its budget

- **WHEN** the research kind is rendered for einohand with analysis
  bypassed and a default budget of 32
- **THEN** the prompt carries `<budget>Step budget: 32 steps.</budget>`
  and no `<task_analysis>` section
