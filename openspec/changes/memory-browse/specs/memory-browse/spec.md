## ADDED Requirements

### Requirement: The Memory view

The shell SHALL provide a Memory view as a main-navigation destination, over the browse endpoints through the generated client: a Search pane (records) and a Graph pane (entities), read-only. It SHALL state its freshness and refresh on open and on request; it SHALL NOT push updates live in this slice.

#### Scenario: Search shows what the agent would find
- **WHEN** the operator types "package manager" in the Search pane
- **THEN** the pane shows the same ranked records `memory_recall` returns for that query, each as a card with content, kind, confidence, tags, status, provenance and freshness

#### Scenario: A record's provenance is traceable
- **WHEN** a record's card is expanded
- **THEN** it shows who learned it (an agent or the distiller), from which session (a link into that session's Timeline) and when, how many times it was confirmed, its linked entities, and its revision chain when one exists

#### Scenario: The Graph pane centres on an entity
- **WHEN** the operator opens an entity (from a record, the search box, or a neighbour)
- **THEN** the Graph pane shows the anchor, its depth-1 neighbourhood (entities and labelled relationships), and the records referencing it; choosing a neighbour re-centres on it

#### Scenario: Freshness is honest
- **WHEN** the view opens or the operator presses refresh
- **THEN** the data is refetched and an "as of" timestamp is shown; a failing refetch keeps the last data and shows the error

### Requirement: Filters and limits mirror the agent's recall

The Search pane SHALL expose the recall's filters (kinds, tags, subject, entity, time range) and page with the cursor; the Graph pane SHALL limit a neighbourhood to 24 entities.

#### Scenario: Filters combine
- **WHEN** the operator selects the kinds `preference` and `fact` and the tag `user.tooling`
- **THEN** only matching records are shown and the query string reflects the filters

#### Scenario: Paging is by cursor
- **WHEN** a page is full and the operator chooses "more"
- **THEN** the next page is appended using `next_cursor`, without duplicating a record

### Requirement: The states are explicit

The view SHALL render loading, empty, daemon-unreachable and semantic-recall-off states explicitly; it SHALL never render fixture data.

#### Scenario: No memories yet
- **WHEN** the database holds no records
- **THEN** the Search pane says that memories are distilled after sessions finish, with a link to Settings → Advanced → Distillation

#### Scenario: The daemon is down
- **WHEN** the daemon is unreachable
- **THEN** the view shows the connection state and the daemon's message, never placeholders

### Requirement: Memories used in a turn are visible in the Work tab

The chat's Work tab SHALL render a `memory_recall` step's outcome as the records it returned (content, score, lanes), derived from the tool outcome in the transcript — no new backend.

#### Scenario: A recall step explains itself
- **WHEN** an assistant turn called `memory_recall` and the Work tab renders that step
- **THEN** the step lists the returned records as chips with their score and lanes, and an empty result reads "no memories matched"

### Requirement: Keyboard and screen-reader parity

The view's tabs SHALL follow the APG tabs pattern; the neighbourhood SHALL have an accessible list alternative to its drawing; focus SHALL follow a re-centre; every colour SHALL be a semantic token.

#### Scenario: The graph without a pointer
- **WHEN** the operator uses only the keyboard
- **THEN** they can move between the anchor and its neighbours, open a neighbour, and go back, with the focused entity announced

### Requirement: Read-only by construction

The view SHALL issue only the browse endpoints' GETs; it SHALL offer no edit, delete or decide affordance for records or entities.

#### Scenario: No mutation affordances
- **WHEN** the view is inspected
- **THEN** no control writes to Alaya; the registry's decisions stay on the Knowledge types card
