# engine-delegation delta (40b)

## ADDED Requirements

### Requirement: A child's answer is readable in pages
`karta delegate read ID [--offset BYTES]` SHALL return one page of a child's answer — at most 4 KiB, never splitting a character — under a header naming the bytes shown and the next page's offset, for any child of the session that recorded an answer (this run's or an earlier run's); a child of another session SHALL be refused. `karta delegate wait` SHALL return at most 8 KiB of a long answer and say where to read on. `wait`, `status` and `cancel` SHALL stay bound to the run that started the child. For a child still running, `read` SHALL say so and return no page; for a child that ended in any way but completion, it SHALL name that end and return no page. A `--` (even bare), a `--json`, or a negative or non-numeric `--offset` SHALL be refused `invalid_input`.

#### Scenario: A long answer
- **WHEN** a child's answer is longer than `wait` returns
- **THEN** `wait` returns its first bytes and the offset to read from, and `karta delegate read ID --offset N` returns the next page up to the end

#### Scenario: A later run reads an earlier child
- **WHEN** a second goal in the same session runs `karta delegate read ID` for a child the first goal started
- **THEN** the page is returned, while `karta delegate wait ID` is refused as no child of this run

#### Scenario: Another session's child
- **WHEN** the id names no child of the session
- **THEN** the call is refused `invalid_input` and nothing is returned

### Requirement: A restart closes each child's record
At boot, after the orphan sweep, every delegated child the sweep closed as `interrupted` whose record holds no `delegation_completed` SHALL get exactly one — status `interrupted` — appended before it is published, nested under its `delegation_started` and attributed to the parent's execution and agent; a second pass SHALL write none. The child SHALL NOT be rerun.

#### Scenario: A restart mid-delegation
- **WHEN** the daemon restarts while a child runs and comes back
- **THEN** the session's Timeline holds one `delegation_completed` naming the child with status `interrupted` under its start, and the child's execution is not running
