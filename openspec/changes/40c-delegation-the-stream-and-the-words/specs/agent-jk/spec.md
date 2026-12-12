# agent-jk delta (40c)

## ADDED Requirements

### Requirement: The thread nests each child under its own launch
The chat stream SHALL name a `karta delegate …` bash call by its verb (`run`, `wait`, `status`, `cancel`, `read`) and nest a delegated child's steps under the launch whose result names the child's execution id — before any match by agent name — so two children of one agent nest under their own launches whatever the order of their rows. An attributed root step (a row carrying its execution id) SHALL never be nested under an open delegation.

#### Scenario: Two children of one agent
- **WHEN** two launches to the same agent are followed by their children's rows, the first child's rows arriving while the second launch is still open
- **THEN** each child's steps nest under the launch whose result named it

#### Scenario: A root step while a launch is open
- **WHEN** the root issues its own next step after a launch whose result has not landed
- **THEN** that step stays at the top level

#### Scenario: A read call
- **WHEN** a transcript row carries `karta delegate read ID --offset N`
- **THEN** the stream names it `delegate_read` and shows it as a read of that delegation
