# skill-management delta (34)

## ADDED Requirements

### Requirement: The skill index

Karta SHALL keep a derived index of every skill at `~/.zbot/data/indexes/skills.json`, rewritten at boot: the user's skills (`~/.zbot/skills`) and every ward's (`.agents/skills`), each with name, description, location, source, content hash and the `disable-model-invocation` flag, every field always written. A ward skill named like a user skill SHALL be shadowed — the user's is offered, the other marked `shadowed_by` in the file and named once in the boot log. A run's rows SHALL be read fresh, so a skill added after boot is offered. A ward's directory is reached through its host's view, never by building a path from the vault root. `karta skill list` SHALL print the session's rows.

#### Scenario: The index at boot
- **WHEN** the daemon starts with two user skills and a ward keeping one of the same name
- **THEN** the index lists all three, the ward's marked shadowed by the user's, and the log names it once

#### Scenario: Added after boot
- **WHEN** a skill is added to the session's ward while the daemon runs
- **THEN** the next run's rows include it

#### Scenario: Listed on demand
- **WHEN** the model runs `karta skill list`
- **THEN** it prints the session's rows, or says none are indexed
