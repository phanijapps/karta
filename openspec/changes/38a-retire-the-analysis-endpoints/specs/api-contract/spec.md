# api-contract delta (38a)

## MODIFIED Requirements

### Requirement: Additive contract evolution

Within a contract version, changes SHALL be additive (new optional fields, new operations); removing or renaming fields or changing semantics SHALL bump the major version — except before 1.0.0, while the product is pre-release, a breaking change SHALL bump the minor version instead (0.11.0 changed unbound-session deletion semantics; 0.12.0 removed the analyst's endpoints). The contract's `info.description` SHALL say so.

#### Scenario: Additive change keeps the version

- **WHEN** a new endpoint or optional field is added
- **THEN** the minor version increments and existing clients remain valid

#### Scenario: Breaking change bumps major

- **WHEN** a field is removed or renamed and the contract version is 1.0.0 or later
- **THEN** the major version is bumped

#### Scenario: Breaking change before 1.0.0 bumps the minor

- **WHEN** an operation or schema is removed and the contract version is 0.x
- **THEN** the minor version is bumped (0.11.0 → 0.12.0) and the change's record says it was a removal
