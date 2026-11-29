## MODIFIED Requirements

### Requirement: Legacy directory rename

When `<data-dir>/alaya/` is absent, the daemon SHALL rename the most recent legacy directory to it before opening — `khosha/` if present, else `chitta/` (one `rename` on the same filesystem) — and SHALL never re-create either. When `alaya/` exists, any legacy directory SHALL be left untouched and logged without advising removal.

#### Scenario: The recent legacy directory becomes the new one
- **WHEN** the daemon starts on a home with `<data-dir>/khosha/` and no `<data-dir>/alaya/`
- **THEN** the memory database is opened at `<data-dir>/alaya/` with every record and marker intact and `khosha/` no longer exists

#### Scenario: The older legacy directory is taken too
- **WHEN** the daemon starts on a home with `<data-dir>/chitta/`, no `<data-dir>/khosha/` and no `<data-dir>/alaya/`
- **THEN** `chitta/` is renamed to `alaya/` and opened there

#### Scenario: A fresh home creates only the new directory
- **WHEN** the daemon starts on a home with none of the three directories
- **THEN** `alaya/` is created and neither legacy directory is

#### Scenario: Both exist
- **WHEN** the daemon starts on a home with `<data-dir>/alaya/` and a legacy directory
- **THEN** `alaya/` is used, the legacy directory is untouched, and the log names it without advising removal

### Requirement: Graph schema version 4 renames the meta table first

A graph database at schema version 2 or 3 SHALL migrate to version 4 at open by renaming its meta table — `ChittaMeta` at version 2, `KhoshaMeta` at version 3 — to `AlayaMeta` BEFORE any meta read (the embedding-dimension check and the distiller markers), so the recorded dimension and the markers are read from where they now live. Only when `AlayaMeta` already exists SHALL rows be copied (an existing key kept) and the old table dropped. A version 1 database SHALL run the version 2 migration after the rename.

#### Scenario: The meta table is carried forward
- **WHEN** a version 3 database (or a version 2 one) with `distilled:<session>` markers and a recorded dimension is opened
- **THEN** the version reads 4, `AlayaMeta` holds the same markers, the session is still skipped, and a different configured dimension is refused with the RECORDED one

#### Scenario: The old table is gone
- **WHEN** the migration has run
- **THEN** neither `ChittaMeta` nor `KhoshaMeta` remains
