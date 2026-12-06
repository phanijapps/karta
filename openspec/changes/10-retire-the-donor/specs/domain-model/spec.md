# domain-model

## MODIFIED Requirements

### Requirement: Domain purity

The domain package SHALL contain types and interfaces only, import no other internal package, and depend on nothing outside the Go standard library.

#### Scenario: Purity check

- **WHEN** the domain package's imports are inspected
- **THEN** no `zbot/shard/...`, `zbot/daemon/...` or `zbot/agent-jk/...` package and no third-party module appears, only stdlib

#### Scenario: Purity enforced by test

- **WHEN** `go test ./domain/...` runs in `zh/`
- **THEN** `purity_test.go` fails if the domain package gains another zh package's import or a third-party import
