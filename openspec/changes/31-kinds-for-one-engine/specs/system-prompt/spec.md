# system-prompt delta (31)

## ADDED Requirements

### Requirement: The system prompt is a kind, rendered for the one engine

Every surface's system prompt SHALL be a kind — one YAML array under `config/prompts/kinds/<kind>.yaml`, each line `key: value` rendering a `<key>…</key>` section in array order. A key SHALL be `name` or `name!` (required); no engine prefix exists — a prefixed key SHALL be a typed load error naming the line. A value SHALL be a prompt file stem, `$input` (filled at request time; empty skips the section) or text after `|`. The shipped `research` kind SHALL list, in order: `role!`, `soul`, `os`, `method`, `protocol: hand-research.md`, `budget: $budget`, `context: $recall`, `task_analysis: $task_analysis`, `ward_step: $ward_step`, `skills: $skills`; the shipped `quick_chat` kind: `role!`, `soul`, `os`, `method`, `context: $recall`. `ward_step` SHALL carry the engine's own verb (`karta ward use …`). No roster section SHALL be rendered: the model is told what it has by the tool definitions.

#### Scenario: The shipped research kind
- **WHEN** a fresh home bootstraps
- **THEN** `kinds/research.yaml` carries exactly the ten shipped lines, no engine prefix among them, and renders the engine's protocol from `hand-research.md` and the budget from the `budget` input

#### Scenario: A prefixed key is refused by name
- **WHEN** a kind carries `eino.tools: tools.md`
- **THEN** loading it fails with a typed error naming the key and the grammar

#### Scenario: A home carried from the two-engine grammar
- **WHEN** a home's kinds still carry the lines 28 shipped (`eino.tools`, `eino.protocol`, `einohand.protocol`, `einohand.budget`, `eino.ward_step`, `einohand.ward_step`, `eino.roster`)
- **THEN** the next boot rewrites them to the shipped lines above — the file's mode kept, its comments kept — and the boot after that writes nothing

#### Scenario: An owner's kind keeps its own lines
- **WHEN** a home's kind carries an owner's file beside prefixed lines
- **THEN** the carry moves only the prefixed lines; the owner's line stays where it was

## MODIFIED Requirements

### Requirement: Dynamic sections are appended per surface

The dynamic sections SHALL be named inputs a kind lists in its chosen order: research carries `context` (recall from BOTH alaya domains), `task_analysis` (the intent middleware), `ward_step` and `skills` (provisioned skill bodies), supplied by the goal-run wrapper, and `budget` (the run's step budget, with or without an analysis); the ward step SHALL carry the engine's own verb — `karta ward use NAME` — the one engine there is; Quick Chat carries `context` supplied by the chat service, in the same system message as its static sections. No roster section exists: the model is told what it has by the tool definitions. Agent-named runs SHALL render the research kind's dynamic sections only — the engine appends them to the agent's own body. A section whose input renders empty SHALL be omitted.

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

### Requirement: The persona

The composed persona SHALL seed from the operator's agentzero set — `instructions` (role), `soul` (soul), `os` (os) — write-once at bootstrap under config/prompts/, user-editable and hot-reloaded. The kinds reference them by file stem; the engine's protocol (`hand-research.md`) takes the research protocol's place in the research kind. The retired eino protocol and tools files still seed (owner files, listed by no kind).

#### Scenario: The seeded persona composes

- **WHEN** a run composes its system prompt
- **THEN** the role/soul/os sections carry the seeded content unless the user has edited the files (edits win, no re-overwrite)

## REMOVED Requirements

### Requirement: The system prompt is composed from registry sections

**Reason**: it described the retired `system_prompt:` config struct and `##` headings (27 replaced them with kinds; this delta carries the kinds forward for one engine).
