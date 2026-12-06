# retire-the-donor

The day the goal doc named: one tree.

## ADDED Requirements

### Requirement: One tree

`backend/` SHALL NOT exist. No file outside `openspec/changes/archive/`
and the dated records (the change summaries) SHALL name `backend/` as a
live path. The vendored LadybugDB driver and its extensions SHALL live
under `third_party/` (gitignored, vendored once per machine by
`task setup:alaya`, which runs the vendoring tool from the memory shard).

#### Scenario: The donor is gone

- **WHEN** `git ls-files backend` runs
- **THEN** it lists nothing

#### Scenario: A fresh clone builds after setup

- **WHEN** `task setup:alaya` has run once
- **THEN** zh, every shard, the daemon and the product build standalone
  (`GOWORK=off`), and the memory shard's real-LadybugDB suite passes

### Requirement: `task verify` covers the whole repository

`verify` SHALL run only new-tree tasks — no donor build, lint, test,
budget or suite — and SHALL be green. The gates SHALL measure the new
tree alone; the hygiene deadcode baseline SHALL drop by the donor's
count.

#### Scenario: No donor task remains

- **WHEN** `verify`'s task body is read
- **THEN** none of `build`, `lint:backend`, `test:backend`,
  `gates:backend`, `budget:backend`, `test:conformance:donor`,
  `test:alaya:ladybug`, `test:alaya:recall*`, `dev:backend` appears

### Requirement: Every change is archived

Changes 01–09 SHALL be archived with their deltas merged into
`openspec/specs/`; the retired-names rule SHALL be green.

#### Scenario: The archive holds the history

- **WHEN** `ls openspec/changes` runs
- **THEN** only `archive/`, `README.md` and this change remain, and
  `openspec/specs/` carries `compose-plane`, `daemon`, `agent-jk`,
  `clients`, `composition-root` (and the rest 01–09 delivered)

## REMOVED Requirements

### Requirement: dev-backend-quality (the capability, whole)

The donor's quality rules — its LOC grandfather list, its runtime budget
ledger, its file-budget walk — governed a tree that no longer exists.
The rules that still apply (500 LOC per file, ctx discipline, the
ratchet) live in `docs/development/go-rules.md` and the gates over the
new tree. The spec is removed with the tree it governed.
