# config-plane delta (36)

## ADDED Requirements

### Requirement: An MCP server's description

An MCP manifest MAY carry `description:` — the operator's one line on what the server is for. It SHALL load with the spec, survive the daemon's own rewrites of the manifest, and write no key when empty.

#### Scenario: The description loads and stays
- **WHEN** a manifest carries `description:` and the daemon rewrites the manifest from the spec (an update)
- **THEN** the reloaded spec keeps the description and the file still carries the line

#### Scenario: No description, no key
- **WHEN** a server is created without a description
- **THEN** its manifest carries no `description:` key
