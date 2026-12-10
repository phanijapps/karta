# system-prompt delta (34)

## ADDED Requirements

### Requirement: Skills are listed, read on demand

The research kind's `skills` section SHALL list the session's skills as rows — name, description and the SKILL.md's path, one line each, under the sentence "Instructions the person keeps for particular kinds of task, one file each. Read a file when your task matches its description." — and nothing else: a skill's body enters the context only when the model reads the file. A skill marked `disable-model-invocation` SHALL NOT be listed; with no skills the section SHALL be omitted. Entering a ward SHALL tell the model the ward's own skills the same way.

#### Scenario: The rows are the section
- **WHEN** a run starts for a session with two indexed skills, one of them person-only
- **THEN** `<skills>` carries one row for the offered skill and none for the person-only one, and no skill body anywhere

#### Scenario: No skills, no section
- **WHEN** a session has no indexed skills
- **THEN** the research kind renders without a `<skills>` section

#### Scenario: Entering a ward with skills
- **WHEN** the model enters a ward that keeps `.agents/skills`
- **THEN** the ward packet lists them as rows; a ward without none gains no section

## MODIFIED Requirements

### Requirement: Dynamic sections are appended per surface

The dynamic sections SHALL be named inputs a kind lists in its chosen order: research carries `context` (recall from BOTH alaya domains), `task_analysis` (the intent middleware), `ward_step` and `skills` (the session's skill rows — name, description, path; the model reads a file when a task matches), supplied by the goal-run wrapper, and `budget` (the run's step budget, with or without an analysis); the ward step SHALL carry the engine's own verb — `karta ward use NAME` — the one engine there is; Quick Chat carries `context` supplied by the chat service, in the same system message as its static sections. No roster section exists: the model is told what it has by the tool definitions. Agent-named runs SHALL render the research kind's dynamic sections only — the engine appends them to the agent's own body. A section whose input renders empty SHALL be omitted.

#### Scenario: The ward step names the engine's own verb

- **WHEN** the research kind is rendered with a `use_existing` recommendation
- **THEN** the prompt carries `karta ward use stock-analysis` inside `<ward_step>`

#### Scenario: Goal run carries the full stack
- **WHEN** a goal run starts with a successful analysis
- **THEN** the system prompt carries the static sections, then `<context>`, `<task_analysis>`, `<ward_step>` (when a ward is recommended) and `<skills>` in the kind's order

#### Scenario: Chat stays light
- **WHEN** a chat run starts
- **THEN** the system message carries the quick-chat kind and no Task Analysis, Skills, or Active Ward section

#### Scenario: A delegated run keeps the agent's identity
- **WHEN** an agent-named run starts
- **THEN** the engine receives only the research kind's dynamic sections, appended to the agent's own body

#### Scenario: The run is told its budget
- **WHEN** the research kind is rendered with analysis bypassed and a default budget of 32
- **THEN** the prompt carries `<budget>Step budget: 32 steps.</budget>` and no `<task_analysis>` section

## REMOVED Requirements

### Requirement: Skills are provisioned, not fetched

**Reason**: bodies inlined from the analyst's recommendations went with the analyst (28/38); skills are rows the model reads on demand.
