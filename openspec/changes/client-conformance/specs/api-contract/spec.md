# api-contract

## ADDED Requirements

### Requirement: The daemon remembers the shell's preferences
`GET /api/ui/preferences` and `PUT /api/ui/preferences` SHALL be the only way any client reads or writes the shell's preferred layout and appearance, held in one human-editable file under the user's home. The daemon SHALL validate what it stores, write it atomically, order writes without a clock, never write on a read, and treat a missing or unparseable file as no preferences. No agent tool SHALL read or write them.

#### Scenario: A GET reserves an epoch and never writes
- **WHEN** any client calls `GET /api/ui/preferences`
- **THEN** the response carries the stored document (or the defaults when there is none) and an epoch reserved for that page, and the document file is neither written nor replaced

#### Scenario: A PUT outranks only a greater order
- **WHEN** a client PUTs a document with an `(epoch, seq)` pair greater than the last accepted one
- **THEN** the daemon validates it, replaces the document atomically, and later GETs return it
- **AND** a pair that does not exceed the last accepted one (an older page's late write) is refused with `409 stale_write` and the document is unchanged

#### Scenario: Two pages, no clock
- **WHEN** two pages are loaded in turn and both save
- **THEN** the page loaded later carries the greater epoch and its saves win, whatever the wall-clock order of the requests; a page's own writes keep their order by `seq`

#### Scenario: Validation names the field
- **WHEN** a PUT carries an unknown theme slug or an out-of-range width
- **THEN** the daemon answers `400 invalid_body` naming the field and nothing is written

#### Scenario: A missing or unparseable file is no preferences
- **WHEN** the preferences file is missing or cannot be parsed
- **THEN** GET answers the defaults with a warning, startup never fails, and the next accepted PUT replaces the file; a hand-added unknown key is ignored, a wrong type is a parse failure

#### Scenario: A malformed counter is an error, never a reset
- **WHEN** the write-order counter file cannot be parsed
- **THEN** GET answers `500` and every PUT is refused until the file is restored or removed; the daemon never silently restarts the counter

#### Scenario: No agent surface
- **WHEN** the agent's tool roster is enumerated for any session
- **THEN** no tool reads or writes the preferences; they are reachable only through this endpoint pair
