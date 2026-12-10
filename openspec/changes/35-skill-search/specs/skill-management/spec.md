# skill-management delta (35)

## ADDED Requirements

### Requirement: Skills are searchable by meaning

`karta skill search QUERY` SHALL rank the session's offered skills by BM25 over four text fields — the name, the description, and the two semantic fields the index carries — and print the matches as rows (name, description, path), at most eight; a person-only or shadowed skill SHALL never match; no match SHALL say so and name `karta skill list`. The first prompt's `<skills>` section SHALL list at most sixteen rows, the active ward's first, and end with a line naming `karta skill search` for the rest. The index SHALL carry a skill's semantic fields across a rescan while its source, location and content hash are unchanged.

#### Scenario: Found by meaning
- **WHEN** the model runs `karta skill search "market data"` and one skill's semantic field says "market data pulls" while another's name and description do not mention markets
- **THEN** the first row is that skill

#### Scenario: Nothing matches
- **WHEN** no offered skill matches the query
- **THEN** the result says so and names `karta skill list`

#### Scenario: More skills than the prompt lists
- **WHEN** a session has seventeen offered skills, one from the active ward
- **THEN** `<skills>` lists sixteen rows with the ward's first and ends with "… and 1 more: `karta skill search "…"` lists them."

#### Scenario: An unchanged skill keeps its meaning
- **WHEN** the index is rebuilt and a skill's content hash is unchanged
- **THEN** its semantic fields carry over; an edited skill's start empty
