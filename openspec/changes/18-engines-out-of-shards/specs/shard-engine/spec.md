# shard-engine

## MODIFIED Requirements

### Requirement: A shard imports zh and itself only
`shards/engine` SHALL import `zbot/zh`, itself, stdlib and third-party
packages — never another shard, never an engine (`zbot/engine/…`), directly
or through an intermediary. Tools, memory and registry reach it only as
slots. The Eino framework is not among a shard's third-party imports: only
engines under `engines/` import it (the `engines` capability).

#### Scenario: The closure is clean

- **WHEN** `go list -deps ./shards/engine/...` is inspected
- **THEN** every `zbot/` path is under `zbot/zh/` or `zbot/shard/engine/`

#### Scenario: The shard names no engine

- **WHEN** `go list -deps -test` is inspected for every shard, standalone
- **THEN** no `zbot/engine/` path appears in any closure
