# cli

## MODIFIED Requirements

### Requirement: Client conformance is a test, not a hope
A conformance manifest beside the contract SHALL list every cross-client behavior with an id and the clients that exercise it. The Go conformance suite SHALL run every scenario through the generated client against a real daemon in a throwaway home when `ZBOT_CONFORMANCE=1` is set, and `task verify` SHALL run it. Known parity gaps SHALL be listed in the manifest with the proposed contract fix.

#### Scenario: Every scenario passes through the Go client
- **WHEN** `ZBOT_CONFORMANCE=1 go test ./apiconformance/` runs in `daemon/` (`task test:conformance`)
- **THEN** a fresh daemon is built and started in a temporary home with a temporary ward vault, a temporary cache and a free loopback port, every scenario passes against it, and the daemon is stopped afterwards
- **AND** when the run is not requested the suite skips before building anything

#### Scenario: A gap is recorded, not hidden
- **WHEN** the web client derives something a second client would have to copy
- **THEN** the manifest's `gaps` list names it with the proposed contract fix, and no client copies it silently

#### Scenario: The suite never touches the operator's home
- **WHEN** the suite runs on a developer's machine
- **THEN** nothing under the operator's `~/.zbot` or Documents is written, and the daemon's default vault root is not created when it did not exist
