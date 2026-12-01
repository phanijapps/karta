## ADDED Requirements

### Requirement: The daemon exposes ward session deletion
`DELETE /api/sessions/{sessionId}` SHALL return 204 for a deleted ordinary ward-bound research session, 404 if missing, and 409 if the session is protected or busy. A named goal conflicting with the session lease SHALL return 409. Transcript-only clearing SHALL not change meaning.

#### Scenario: Successful deletion removes the session resource
- **WHEN** a client deletes an eligible idle session
- **THEN** subsequent list responses omit it and a detail read returns 404

#### Scenario: Protected or busy resource
- **WHEN** a client deletes a persistent warden, Quick Chat, an unbound session, or an active session
- **THEN** the response is 409 with a typed error and no record is removed

#### Scenario: A streamed send races deletion
- **WHEN** deletion removes an initially visible target before a Karta or OpenAI-compatible streaming send acquires admission
- **THEN** the send answers 404 as JSON before committing SSE headers
