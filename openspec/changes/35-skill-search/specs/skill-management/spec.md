# skill-management delta (35)

## ADDED Requirements

### Requirement: Skills are searchable by meaning

`karta skill search QUERY` SHALL rank the session's offered skills by a term's presence per field times a smoothed IDF over four text fields — the name, the description, and the two semantic fields the index carries — and print the matches as rows (name, description, path), at most eight, a longer result ending with the count of the rest; a person-only or shadowed skill SHALL never match; no match SHALL say so and name `karta skill list`. `karta skill list` and the ward packet SHALL list every offered skill — the cap is the first prompt's alone. The first prompt's `<skills>` section SHALL list at most sixteen rows, the active ward's first, and end with a line naming `karta skill search` for the rest. The index SHALL carry a skill's semantic fields across a rescan while its source, location and content hash are unchanged, and a run's rows SHALL carry what the index recorded for them whether or not the session is in a ward.

#### Scenario: Found by meaning
- **WHEN** the model runs `karta skill search "market data"` in a session with no active ward, one skill's semantic field says "market data pulls" (as the index recorded it) and no name or description mentions market data
- **THEN** the first row is that skill

#### Scenario: Nothing matches
- **WHEN** no offered skill matches the query
- **THEN** the result says so and names `karta skill list`

#### Scenario: More skills than the prompt lists
- **WHEN** a session has seventeen offered skills, one from the active ward
- **THEN** `<skills>` lists sixteen rows with the ward's first and ends with "… and 1 more: `karta skill search "…"` lists them."

#### Scenario: A list is never capped
- **WHEN** the session has seventeen offered skills
- **THEN** `karta skill list` and the ward packet list seventeen rows and no footer

#### Scenario: An unchanged skill keeps its meaning
- **WHEN** the index is rebuilt and a skill's content hash is unchanged
- **THEN** its semantic fields carry over; an edited skill's start empty
