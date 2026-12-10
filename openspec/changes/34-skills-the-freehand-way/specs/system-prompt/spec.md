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

## REMOVED Requirements

### Requirement: Skills are provisioned, not fetched

**Reason**: bodies inlined from the analyst's recommendations went with the analyst (28/38); skills are rows the model reads on demand.
