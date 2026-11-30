## ADDED Requirements

### Requirement: The relationship inspector
The Graph pane SHALL let the operator select an edge and show an inspector: the verb with its definition and registry status, the basis mix, the distinct support count, first/last support, and the contributions with their provenance, supporting records as cards and session links when resolvable. A legacy edge reads "evidence not recorded". Keyboard and screen-reader parity with the list.

#### Scenario: Inspecting an edge
- **WHEN** the operator selects a relationship chip on a neighbour row
- **THEN** the inspector shows the verb's definition and status, "support: 2 sessions", the basis mix and both contributions with their records; the chip is pressed and the drawing highlights the edge

#### Scenario: A legacy edge
- **WHEN** an edge without contributions is selected
- **THEN** the inspector shows its provenance and "evidence not recorded" — never a fabricated support count above 1

#### Scenario: Keyboard only
- **WHEN** the operator presses → on a neighbour row
- **THEN** focus moves to its relationship chips and Enter opens the inspector
