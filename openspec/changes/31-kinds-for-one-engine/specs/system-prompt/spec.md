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

## REMOVED Requirements

### Requirement: The system prompt is composed from registry sections

**Reason**: it described the retired `system_prompt:` config struct and `##` headings (27 replaced them with kinds; this delta carries the kinds forward for one engine).
