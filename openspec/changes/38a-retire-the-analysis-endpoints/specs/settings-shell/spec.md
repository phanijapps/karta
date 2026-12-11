# settings-shell delta (38a)

## REMOVED Requirements

### Requirement: Intent analysis card is live

**Reason**: the card backed the pre-run analyst through `GET/PUT /api/intent-analysis` and `POST /api/intent-analysis/test`; the analyst never runs on the one engine and the endpoints are gone from the contract (0.12.0).

**Migration**: none — the card's only effect on this engine was the "off for this build" line and a 503 probe. Session rows keep rendering the `analysis_*` events already in their Timelines.
