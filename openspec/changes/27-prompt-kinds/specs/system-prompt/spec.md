# system-prompt

## MODIFIED Requirements

### Requirement: The system prompt is composed from registry sections

The system prompt SHALL be composed per prompt kind from a YAML array in
the prompt registry: `config/prompts/kinds/<kind>.yaml` (`quick_chat`,
`research`, `intent_analysis`). Each entry SHALL be one `key: value`: the
key names a tag (`[engine.]name[!]` — an `engine.` prefix includes the
section only when that engine runs; `!` marks a section that must
resolve); the value SHALL be a prompt file stem (`role.md` →
`config/prompts/role.md`), `$input` (a section the caller fills at request
time; an empty result skips the section), or inline text after `|`. Each
section SHALL render as `<name>` + body + `</name>`, in array order. The
research kind's role section is REQUIRED. An install whose config.yaml
carries the retired `system_prompt:` key SHALL have it translated once
into the kinds (a selection that cannot be translated SHALL fail
bootstrap by name, before anything is written) and then ignored, with a
notice at every boot while the key remains. An engine-namespaced
section SHALL be skipped without a word when another engine runs.

#### Scenario: Chat run composes the static sections

- **WHEN** a chat run starts with the seeded `quick_chat.yaml` and recall
  finds remembered facts
- **THEN** the run's system message carries `<role>`, `<soul>`, `<os>`,
  `<method>`, `<context>` and (on eino) `<roster>` in that order, as one
  message

#### Scenario: Backward-compatible install

- **WHEN** config.yaml has no `system_prompt` key and no kinds are seeded
- **THEN** bootstrap seeds the kinds and the run proceeds

#### Scenario: A section for another engine

- **WHEN** the research kind lists `eino.roster: $roster` and the einohand
  build composes it
- **THEN** the prompt carries no `<roster>` section and no error

### Requirement: Section failures are loud and typed

A kind that cannot be parsed, a key that repeats, a REQUIRED section whose
file does not resolve, and a listed `$input` no caller supplies SHALL be a
typed error naming the kind, the section and the file or input. A missing
OPTIONAL section SHALL be skipped without error; an empty dynamic result
SHALL skip its section. The daemon SHALL NOT start a run with an
accidentally empty system prompt; it SHALL validate the kinds once at boot.

#### Scenario: Role section missing

- **WHEN** the required role file does not exist in the registry
- **THEN** loading fails with an error that names the kind, the section and
  the file

#### Scenario: Optional section missing

- **WHEN** soul is configured but its file does not exist
- **THEN** the section is skipped and the run proceeds

#### Scenario: An input nobody supplies

- **WHEN** a kind lists `context: $recall` and the caller supplies no recall
- **THEN** the exchange fails with an error naming the kind, the section
  and the input

### Requirement: Dynamic sections are appended per surface

The dynamic sections SHALL be named inputs a kind lists in its chosen
order: research carries `context` (recall from BOTH alaya domains),
`task_analysis` (the intent middleware), `ward_step` and `skills`
(provisioned skill bodies), supplied by the goal-run wrapper; Quick Chat
carries `context` supplied by the chat service, in the same system message
as its static sections; the `eino.roster` section of both kinds is the
marker the eino engine (and the chat exchange) fills with the tools it
offers. Agent-named runs SHALL render
the research kind's dynamic sections only — the engine appends them to the
agent's own body. A section whose input renders empty SHALL be omitted.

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

### Requirement: A fresh home seeds the default persona

Bootstrap SHALL seed the default persona files into the prompt registry
(`role`, `soul`, `os-linux`, `os-windows`, `os-darwin`, `tools`, `method`,
`research-protocol`, `intent-analysis`, `intent-plan`) and the three kind
files, write-once, each under its own marker: existing files are never
overwritten and deletions after the first seeding do not resurrect.

#### Scenario: Fresh home seeds the persona

- **WHEN** bootstrap runs on a fresh home
- **THEN** the persona files, `intent-plan.md` and the three kind files
  exist and every kind renders without error

#### Scenario: User-owned persona survives re-bootstrap

- **WHEN** a user edits the seeded soul file or a kind file and bootstrap
  runs again
- **THEN** the edits are preserved byte-for-byte

#### Scenario: A retired key is translated once

- **WHEN** an install carries a non-default `system_prompt:` key and no
  kinds are seeded yet
- **THEN** bootstrap writes the kinds with that selection translated and
  says once that the key is retired

### Requirement: Skills are provisioned, not fetched

Skills SHALL reach goal-run context only through runtime provisioning:
the middleware validates recommended names against the registry and
inlines each validated skill's body into the `<skills>` section before
the run starts. There SHALL be no load_skill tool; the agent does not
fetch skills. An invalid recommendation SHALL be dropped with a warning
event.

#### Scenario: Validated skills are inlined

- **WHEN** the analysis recommends two skills that exist in the registry
- **THEN** both bodies appear in `<skills>` and the run starts

#### Scenario: Hallucinated name is dropped

- **WHEN** the analysis recommends a skill absent from the registry
- **THEN** the skill is not provisioned and a warning event records the
  drop

### Requirement: The persona

The composed persona SHALL seed from the operator's agentzero set —
`instructions` (role), `soul` (soul), `os` (os) — write-once at bootstrap
under config/prompts/, user-editable and hot-reloaded. The kinds reference
them by file stem; the research protocol keeps its place in the research
kind. Drafts of a shorter role/soul/method set travel with change 27 for
the owner to adopt; they replace nothing on their own.

#### Scenario: The seeded persona composes

- **WHEN** a run composes its system prompt
- **THEN** the role/soul/os sections carry the seeded content unless the
  user has edited the files (edits win, no re-overwrite)
