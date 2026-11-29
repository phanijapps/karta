## ADDED Requirements

### Requirement: Legacy chitta directory rename

When `<data-dir>/khosha/` is absent and `<data-dir>/chitta/` exists, the daemon SHALL rename the old directory to the new one before opening (one `rename` on the same filesystem) and SHALL never re-create `chitta/`.

#### Scenario: The old directory becomes the new one
- **WHEN** the daemon starts on a home with `<data-dir>/chitta/` and no `<data-dir>/khosha/`
- **THEN** the memory database is opened at `<data-dir>/khosha/` with every record and marker intact and `chitta/` no longer exists

#### Scenario: A fresh home creates only the new directory
- **WHEN** the daemon starts on a home with neither directory
- **THEN** `khosha/` is created and `chitta/` is not

### Requirement: Graph schema version 3 carries the meta table

A graph database at schema version 2 SHALL migrate to version 3 at open: a `KhoshaMeta` table is created, every `(key, value)` row of `ChittaMeta` is copied into it, and the old table is dropped — records, entities, relationships and distiller markers untouched. A version 1 database SHALL run the version 2 migration first.

#### Scenario: The meta table is carried forward
- **WHEN** a version 2 database with `distilled:<session>` markers is opened
- **THEN** the version reads 3, `KhoshaMeta` holds the same markers, and the distilled session is still skipped

### Requirement: Persisted timeline rows take the new kind

Timeline rows persisted with the kind `chitta_tool_invoked` SHALL be renamed to `khosha_tool_invoked` — the kind and the payload's key — once, guarded by the conversations store's schema version (1 → 2).

#### Scenario: Old timeline rows replay under the new kind
- **WHEN** a conversations database with `chitta_tool_invoked` rows is opened
- **THEN** the rows read `khosha_tool_invoked` and the store's schema version is 2
