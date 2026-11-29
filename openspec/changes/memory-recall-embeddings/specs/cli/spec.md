## ADDED Requirements

### Requirement: Daemon setup warms the embedding model

`zbot daemon setup [--home <dir>]` SHALL resolve the home the way `daemon start` does, read the configured embedding model, fetch it once under `<home>/data/cache/fastembed` (removing an incomplete artifact first), and print the artifact path, its size and a restart hint; it exits 1 with the cause on failure. The daemon itself SHALL never perform this download.

#### Scenario: Setup once
- **WHEN** `zbot daemon setup` runs on a machine with network
- **THEN** the model artifact is complete under the home, the command prints its path and size, and a following daemon start reports the producer on

#### Scenario: Setup with a home
- **WHEN** `zbot daemon setup --home <dir>` runs
- **THEN** the artifact lands under `<dir>` and nowhere else

### Requirement: Daemon status reports the memory producer

`zbot daemon status` SHALL report the memory embeddings producer's state from health — on or off, the reason, and the pending count — and, when off, the command to run.

#### Scenario: Off
- **WHEN** the daemon's health reports the producer off
- **THEN** the status line names the reason and `zbot daemon setup`
