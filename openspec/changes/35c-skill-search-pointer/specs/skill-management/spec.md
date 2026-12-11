# skill-management delta (35c)

## ADDED Requirements

### Requirement: The first prompt points at the search by meaning

The `<skills>` section's first line SHALL tell the model to read a skill whose description matches its task and, when no row does, to find one by what it is for with `karta skill search` — whatever the number of rows listed.

#### Scenario: Few skills, none a match
- **WHEN** a session offers two skills and neither description matches the goal
- **THEN** the `<skills>` section's first line still names `karta skill search` as the way to find one by what it is for

#### Scenario: A list is plain
- **WHEN** the model runs `karta skill list` or reads a ward's skills packet
- **THEN** the rows come under the plain sentence, with no pointer to the search
