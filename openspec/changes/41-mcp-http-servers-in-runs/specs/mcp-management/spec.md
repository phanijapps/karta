# mcp-management delta (41)

## ADDED Requirements

### Requirement: A URL server runs like a stdio server
The runtime executor SHALL manage every enabled server that declares a command or a URL: a URL server SHALL be dialled with the streamable HTTP transport (a dual-transport server over its command), its tools SHALL be offered to runs and listed by `karta mcp tools`, a changed endpoint SHALL restart it, and a failed call SHALL re-dial it on the next call as for a stdio server. A URL's query SHALL never reach a log line, an error text or an event payload, and the server's restart identity SHALL be derived from the endpoint without its query.

#### Scenario: A URL server's tools reach a run
- **WHEN** a server is configured with a URL that completes the MCP handshake over streamable HTTP
- **THEN** a research run is offered its tools, `karta mcp tools SERVER` lists them, and `karta mcp call SERVER TOOL` returns the tool's result

#### Scenario: A dual-transport server runs over its command
- **WHEN** a server declares both a command and a URL
- **THEN** it is dialled over its command and the URL is not contacted

#### Scenario: A changed endpoint restarts the server
- **WHEN** a URL server's manifest changes its host or path
- **THEN** the server restarts and the next run sees the new server's tools

#### Scenario: A rotated key is the same server
- **WHEN** only a URL server's query changes
- **THEN** its tools keep their identity (no re-authorization) and the next dial uses the new URL

#### Scenario: The URL's secret stays out of sight
- **WHEN** a URL server with a credential in its query fails to start or a call to it fails
- **THEN** the failure text and the daemon log name the server and the failure, never the query

#### Scenario: A dead URL server recovers
- **WHEN** a call to a URL server fails because the server is down, and the server comes back
- **THEN** the next call succeeds without a daemon restart
