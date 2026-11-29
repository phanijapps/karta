# api-contract

## MODIFIED Requirements

### Requirement: Chat send endpoint

The contract SHALL define `POST /api/chat/messages` accepting the message text and the selected model (`provider/model-id`), returning every row the exchange appended in order (user row, any tool rows, final assistant row) with the exchange's end cursor. Typed failures SHALL return the persisted user row and its cursor. It SHALL return a typed error when no model is selected (400) and typed provider failures (502 as the exchange itself — `ChatExchangeFailure`, its `error` required and typed) or keyring-unavailable outcomes matching the provider endpoints.

#### Scenario: Send returns the full exchange

- **WHEN** the send endpoint is called with text and a selected model
- **THEN** it returns the appended user message, any tool rows, and the assistant reply in order

#### Scenario: Send without a model

- **WHEN** the send endpoint is called without a model selection
- **THEN** it returns 400 with guidance to pick a model

#### Scenario: Provider failure returns the persisted row

- **WHEN** the completion fails upstream
- **THEN** it returns 502 with the exchange body — the persisted user message and cursor — whose required `error` carries the provider failure's code, message and reason, and the transcript keeps any committed intermediate rows
- **AND** a client generated from the contract decodes that error typed (a non-empty code and reason), never as an empty struct

## ADDED Requirements

### Requirement: The events endpoint refuses an unknown session
The session events endpoint SHALL answer `404 not_found` with the typed error body for a session that does not exist, BEFORE opening the stream. A stream is never opened for an unknown session, so no client has to tell an empty stream from a missing one.

#### Scenario: Unknown session
- **WHEN** a client opens the session events endpoint for an identifier the store does not hold
- **THEN** it receives 404 with a typed `not_found` error and no event stream is opened

### Requirement: Session representations carry the warden marker
Every session representation the contract returns — list entries and the detail — SHALL carry `is_warden`, true for a ward's persistent warden session and false otherwise, so no client infers the role from the identifier.

#### Scenario: The warden is a field
- **WHEN** a ward's warden session is listed or read
- **THEN** its representation carries `is_warden: true`, and every other session's carries `false`

### Requirement: The sessions cursor is opaque to clients
The session list's `cursor` SHALL be documented as the `next_cursor` of a previous truncated response, passed through unchanged and never constructed by a client. Clients page with the server's `next_cursor`; how the server reads it is not a client's concern.

#### Scenario: Page with the server's cursor
- **WHEN** a client pages the session list
- **THEN** it passes the previous response's `next_cursor` as `cursor` and receives the next page, and a cursor the server cannot read is a typed 400
