# shard-tools delta (41)

## ADDED Requirements

### Requirement: The MCP executor dials every declared transport
The tools shard's MCP executor SHALL dial a server over stdio when its spec declares a command and over the streamable HTTP transport when it declares only a URL; it SHALL skip a server that is disabled or declares neither. The dial's endpoint SHALL be scrubbed of its query before any error text leaves the executor.

#### Scenario: A URL-only spec is managed
- **WHEN** the roster holds an enabled server with a URL and no command
- **THEN** the executor starts it and its tools are in the shard's provider

#### Scenario: A spec with neither transport is skipped
- **WHEN** the roster holds an enabled server with neither a command nor a URL
- **THEN** the executor ignores it and logs nothing about a transport
