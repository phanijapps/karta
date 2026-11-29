# api-contract

## ADDED Requirements

### Requirement: Shutdown endpoint
The daemon SHALL expose `POST /api/admin/shutdown`, answering `202` with `{"status":"stopping"}` and then stopping gracefully (the SIGTERM path). It SHALL be guarded like every mutation (a loopback Host, a JSON content type, a same-origin Origin when one is sent) and, when `server.api_token` is set, SHALL require it as a bearer (401 otherwise). A running daemon stops within seconds of the acknowledgement.

#### Scenario: Stop through the contract
- **WHEN** a client posts the shutdown with a JSON content type to a daemon that sets no token
- **THEN** it receives 202 `stopping`, and the daemon's health stops answering within a few seconds

#### Scenario: The token guards it
- **WHEN** the daemon sets `server.api_token` and the shutdown arrives without it, or with a wrong one
- **THEN** the daemon answers 401 and keeps running

#### Scenario: A cross-site page cannot stop it
- **WHEN** a browser page on another origin posts to the shutdown
- **THEN** the mutation guard refuses it before the handler — a non-JSON content type or a foreign Origin — and the daemon keeps running
