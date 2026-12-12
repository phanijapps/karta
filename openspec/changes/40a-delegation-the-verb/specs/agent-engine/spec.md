# agent-engine delta (40a)

## ADDED Requirements

### Requirement: A run's history is its own execution's rows
The history a run sends with its goal SHALL be the rows of its own execution in the session before the goal row — never those of another execution of the same session (a delegated child's, or the parent's for a child).

#### Scenario: A later goal after a delegation
- **WHEN** a root that delegated starts a second goal in the same session
- **THEN** the second run's requests carry the root's own earlier rows and the `wait` result, and none of the child's rows
