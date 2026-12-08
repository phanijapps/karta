# einohand-engine

## ADDED Requirements

### Requirement: The engine is selected at build time

The einohand engine SHALL be mounted by the product and the headless daemon
when, and only when, they are built with the `einohand` Go build tag. The
default build SHALL contain the eino engine and no einohand code; the
`einohand` build SHALL contain einohand and no eino code. There SHALL be no
runtime switch and no binary that carries both engines.

#### Scenario: The default build is unchanged

- **WHEN** the product is built without the tag
- **THEN** it behaves as before this change and contains no einohand code

#### Scenario: The hand build carries einohand only

- **WHEN** the product is built with `-tags einohand`
- **THEN** a goal run is driven by einohand — exactly one tool definition
  reaches the model — and the binary contains no eino engine code

### Requirement: The hand build's routes that need eino-only machinery answer unavailable

Routes whose work depends on machinery einohand does not have (evidence
review, synthesis retry) SHALL keep their contract and answer the
documented `unavailable` under the einohand build; every other route
SHALL behave as in the eino build.

#### Scenario: Synthesis retry under the hand build

- **WHEN** a client requests a synthesis retry on the einohand build
- **THEN** the response is the contract's `unavailable`, not an error
  from missing machinery
