# ward-hosting

## MODIFIED Requirements

### Requirement: The ward is sticky per session

The active ward SHALL persist for the session across steps, runs, and
delegations until switched or the session ends. A second ward_use
SHALL switch wards (the previous ward stays untouched on disk). Under the
einohand build each session SHALL have one sticky ward host; an enter
SHALL bind the session row (a restart re-enters the bound ward) and emit
`ward_entered` / `ward_created` durable-first, as the first engine does.

#### Scenario: Stickiness across delegation
- **WHEN** the root delegates a task while a ward is active
- **THEN** the child executes with the same active ward context

#### Scenario: The hand build re-enters on restart
- **WHEN** a session bound to a ward starts a new run on the einohand build
- **THEN** the session's host holds that ward and a plain command runs in it

#### Scenario: The local-only policy under the hand build
- **WHEN** a run that did not start local-only calls `karta ward use` for a
  local-only ward
- **THEN** the session host's guard refuses it — as under the first engine
  and the chat plane — and the session stays unbound
