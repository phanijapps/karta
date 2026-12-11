# system-prompt delta (36)

## ADDED Requirements

### Requirement: MCP servers are in the first prompt

The research kind's `mcp` section SHALL list the configured, enabled MCP servers — one line each, `name — purpose` — under a first line saying their tools are reached through `karta`, and a last line naming `karta mcp tools SERVER` and `karta mcp call SERVER TOOL`. The purpose SHALL be the server's `description:` when it has one, else a summary of the tools the live roster offers under it, else `no tools listed for this run`; a line SHALL never claim a tool the roster does not hold. With no server the section SHALL be skipped. The verbs SHALL be unchanged.

#### Scenario: Servers are listed
- **WHEN** a home configures two enabled servers, one with a description
- **THEN** the goal's system prompt carries `<mcp>` with one line per server, in name order, and the two verbs

#### Scenario: No servers, no section
- **WHEN** a home configures no MCP server
- **THEN** the research kind renders without an `<mcp>` section

#### Scenario: A home gains the section once
- **WHEN** a home's research kind ends with the shipped dynamic tail and names no `mcp` line
- **THEN** `- mcp: $mcp` is appended once, comments and mode kept; an owner-shaped file is never written
