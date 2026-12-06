# dev-workspace

## REMOVED Requirements

### Requirement: Buildable Go workspace

Its scenarios required `go.work` to link the `backend/` module and `go build ./...` to succeed from `backend/` — a module and a directory that no longer exist. Replaced by the one-tree requirement of the same name below.

## ADDED Requirements

### Requirement: One-tree buildable workspace

The repository SHALL provide a `go.work` workspace (Go 1.26+ toolchain) linking the `zh/`, `shards/*`, `daemon/` and `agent-jk/` modules (and the vendored `third_party/go-ladybug` once `task setup:alaya` has run), and `go build ./...` SHALL succeed from every module directory with no donor module present

#### Scenario: Clean checkout builds

- **WHEN** a clean checkout is opened, `task setup:alaya` has vendored the driver, and `go build ./...` runs from `zh/`, each `shards/*`, `daemon/` and `agent-jk/`
- **THEN** every build succeeds; `zh/` resolves only stdlib

#### Scenario: Every module is a workspace member, and no donor is

- **WHEN** the workspace is inspected
- **THEN** `go.work` lists each of them as a `use` directive, no nonexistent module directories, and no `backend/`

## MODIFIED Requirements

### Requirement: Frontend interaction tests and verification integration

The repository SHALL provide `task test:frontend` for deterministic shell interaction tests without live provider or daemon calls. `task verify` SHALL include frontend checks and tests alongside existing contract, backend lint, test, and build checks. Documentation SHALL describe required frontend test tooling.

#### Scenario: Full repository verification
- **WHEN** `task verify` runs after installing documented prerequisites
- **THEN** it executes the gates, codegen + drift check, lint, every module's tests (zh, shards, daemon, agent-jk), both conformance runs, the CLI tests, UI validation, production build, and interaction tests and fails if any fails

#### Scenario: Generated client stays contract-derived
- **WHEN** `task codegen` runs twice with the frontend scaffold present and the local contract unchanged
- **THEN** it generates the frontend schema only from `contracts/openapi.yaml` and the second run produces no generated-file changes
