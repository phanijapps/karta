# system-prompt delta (40c)

## ADDED Requirements

### Requirement: The shipped role names the one engine's delegation
The shipped `role.md` SHALL tell the run to delegate through `karta delegate run --agent NAME -- TASK` (with `karta delegate wait ID` and `karta help delegate`), never through a retired engine's tool. A home whose copy is still the earlier shipped role byte-for-byte SHALL receive the new one once, behind its own marker; a user-edited copy SHALL NOT be touched; a deleted one SHALL stay deleted; a fresh install SHALL seed the new role and carry the marker.

#### Scenario: A home with the earlier role unedited
- **WHEN** the daemon boots on a home whose `role.md` is the earlier shipped role
- **THEN** the file becomes the new role, once, and the marker is written

#### Scenario: A home with its own role
- **WHEN** the daemon boots on a home whose `role.md` the user edited (or deleted)
- **THEN** the file is left as it is

#### Scenario: The new role names no retired tool
- **WHEN** the shipped role is read
- **THEN** it names `karta delegate` and no `delegate_to_agent` or `respond` tool
