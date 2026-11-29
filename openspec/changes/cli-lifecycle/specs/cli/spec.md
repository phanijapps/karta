# cli

## MODIFIED Requirements

### Requirement: The CLI is contract-only
`zbot` SHALL reach the daemon only through the generated client and the daemon's HTTP/SSE contract, never by opening the daemon's state under its home, and SHALL take the daemon's address from `--address`, else `ZBOT_ADDRESS`, else the daemon's documented default bind. The one file the CLI itself creates under the home is the daemon log that `daemon start` redirects to, which it reads only to report a failed start. Output SHALL be formatting of the contract's answers — no client-side derivation.

#### Scenario: Address resolution
- **WHEN** `zbot health` is run with `--address http://127.0.0.1:9000`, or with `ZBOT_ADDRESS` set and no flag, or with neither
- **THEN** the daemon at that address is asked, in that precedence, and the answer is printed as the contract reports it (the fallback is a constant in `zbot`, never read from the contract or the daemon's configuration)

#### Scenario: A bypass cannot land
- **WHEN** a change makes `cmd/zbot` import a package of the backend module other than the generated client (its subtree) or the conformance suite (tests only)
- **THEN** `task gates:backend` fails under rule 5.5b

## ADDED Requirements

### Requirement: Daemon lifecycle
`zbot daemon start` SHALL run `zbotd` as a separate process — detached by default on POSIX, attached with `--foreground` — executing the binary and reading none of its state. With `--home` it SHALL pass the home as the daemon's flag AND as `ZBOT_HOME` (two daemon files honor only the latter); without it, nothing. It SHALL report readiness by polling health at the expected address and print the pid; a timeout leaves the daemon running.

#### Scenario: Start detached, then status
- **WHEN** `zbot daemon start` runs with a home whose configuration binds a free loopback address, and no daemon is listening there
- **THEN** the command returns once the daemon answers its health, prints the pid and the address, and a following `zbot daemon status --address <that address>` reports it healthy

#### Scenario: Start foreground
- **WHEN** `zbot daemon start --foreground` runs
- **THEN** the daemon runs attached to the terminal until it is interrupted, and the interruption is the daemon's graceful shutdown signal

#### Scenario: A fresh home starts
- **WHEN** `zbot daemon start --home <an empty directory>` runs
- **THEN** the daemon bootstraps its own configuration there and listens on its documented default bind

#### Scenario: The home reaches every file
- **WHEN** `zbot daemon start --home <dir>` runs and the daemon later writes a file under its home
- **THEN** every such file lands under `<dir>` — preferences and distillation included

#### Scenario: The daemon does not answer in time
- **WHEN** the daemon has not answered its health within the timeout
- **THEN** the command prints the tail of the daemon log and that the process is still running with its pid, and exits 1 without killing it
