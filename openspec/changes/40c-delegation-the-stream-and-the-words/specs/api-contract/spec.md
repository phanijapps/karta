# api-contract delta (40c)

## MODIFIED Requirements

### Requirement: Timeline SSE stream

The session events endpoint SHALL stream that session's timeline events as SSE: replay of durable events first, then live events as they occur, ordered and gap-free, until the client disconnects. Events SHALL use the contract's TimelineEvent schema, and every frame — replayed or live — SHALL carry the acting `agent` and its `execution_id`. A frame that nests under another (a delegated child's frames under its `delegation_started`) SHALL carry that frame's id as `parent_id`, live and replayed alike; a root frame carries none.

#### Scenario: Subscribe to a session timeline
- **WHEN** a client opens the session events endpoint
- **THEN** it first receives the session's durable history, then live events as the run progresses

#### Scenario: Event payload mirrors the domain
- **WHEN** the stream event schema is compared with the domain TimelineEvent kinds
- **THEN** every domain kind (agent step, delegation, tool call, hook decision, CompactionTriggered, delegation started/completed) is representable in the contract schema

#### Scenario: Frames are attributed
- **WHEN** a child's tool call is streamed and later replayed
- **THEN** both frames carry the child's agent name and execution id

#### Scenario: The replay boundary is on the wire
- **WHEN** a client opens the session events endpoint for a session with durable events
- **THEN** after the last replayed event it receives one `replay_done` control frame (`event: replay_done`, data `{type, last_event_id, count}` — not a TimelineEvent) whose `count` and `last_event_id` match the replay, and live frames follow it
- **AND** because the live subscription precedes the replay, a frame persisted during it can arrive twice — clients drop repeats by id (the stated obligation)

#### Scenario: Frames carry their parent
- **WHEN** a delegated child's frame is nested under its delegation's start, and a client opens the events endpoint after it was persisted or while it is emitted
- **THEN** the replayed frame and the live frame both carry `parent_id` naming the start frame, and a root frame of the same session carries no `parent_id`

