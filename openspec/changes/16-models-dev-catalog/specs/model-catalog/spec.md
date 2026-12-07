# Spec Delta

## MODIFIED Requirements

### Requirement: Catalog holds per-provider model lists in memory

The daemon SHALL maintain a catalog of model lists keyed by provider, each
with the timestamp of its last successful refresh. Each entry SHALL carry
the model's context window when it is known — discovered from the
provider at refresh (Ollama `/api/show`, the `<family>.context_length`
value) — and absent otherwise; an absent window never fails the refresh.
Each entry SHALL also carry the metadata resolved for it from the
model-metadata snapshot (context and output limits, tool-call support,
reasoning support) with the scope of the match: a provider-bound match
carries all of it, a cross-provider match carries only the conservative
limits. The catalog (entries with their windows and metadata) SHALL
persist under `~/.zbot/` and restore on restart without dialing any
provider. Catalog reads SHALL be instant snapshot reads that never dial a
provider.

#### Scenario: Fresh daemon has an empty catalog
- **WHEN** the daemon starts with no persisted catalog
- **THEN** the catalog is empty and `GET /api/models` returns no models

#### Scenario: Reads never block on providers
- **WHEN** `GET /api/models` is called while a provider is unreachable
- **THEN** it answers immediately from the catalog

#### Scenario: An Ollama refresh discovers windows
- **WHEN** a provider that answers Ollama's native API is refreshed
- **THEN** every listed model's entry carries its `context_length` as the context window

#### Scenario: A non-Ollama refresh carries no window
- **WHEN** a provider without Ollama's native API is refreshed
- **THEN** its entries carry no discovered context window and the refresh succeeds

#### Scenario: A cloud model carries snapshot metadata
- **WHEN** a provider bound to a snapshot provider is refreshed
- **THEN** each listed model the snapshot knows carries its output limit, tool-call support and reasoning support with scope provider, and a model the snapshot does not know carries none of them

#### Scenario: Windows survive a restart
- **WHEN** the daemon restarts after a refresh that discovered windows
- **THEN** the restored entries carry the same windows and metadata with no provider traffic

### Requirement: Refresh is manual and explicit

The catalog SHALL be populated only by explicit refreshes: a client-invoked refresh endpoint, or a successful model discovery (the Settings Test connection). The daemon SHALL NOT poll providers in the background, fetch at startup, or expire entries on a timer, and it SHALL NOT fetch the model-metadata snapshot on its own — that has exactly one explicit entry point, the catalog refresh. A failed refresh SHALL keep the previous list and report the typed failure. Window discovery SHALL run only inside a refresh, bounded in time, and a discovery failure for one model SHALL leave that entry's window absent rather than failing the refresh.

#### Scenario: Explicit refresh updates the catalog
- **WHEN** the refresh endpoint is called for a reachable provider
- **THEN** the catalog's entry for that provider is replaced with the fetched list and its refresh timestamp updated

#### Scenario: Failed refresh keeps the last list
- **WHEN** a refresh fails (unreachable, unauthorized, malformed, credential unavailable)
- **THEN** the catalog keeps the provider's previous list and timestamp, and the typed failure is returned

#### Scenario: No background traffic
- **WHEN** the daemon runs idle with configured providers
- **THEN** it issues no model requests on its own and no snapshot requests

#### Scenario: Discovery warms the catalog
- **WHEN** model discovery succeeds for a provider
- **THEN** the catalog reflects that provider's fetched list as if refreshed

### Requirement: Cross-provider catalog listing

`GET /api/models` SHALL return every catalogued model as a flat list of provider name plus model id, together with each provider's last refresh timestamp, each entry's discovered context window when known, the effective context window with its source (`ollama`, `file`, `catalog`, `table`, `catalog-min` or `fallback`), its output limit, tool-call support and reasoning support when known, and the active model-metadata snapshot's provenance (source, fetch time, counts, and whether it is the bundled or a refreshed one), so clients can group, namespace, display freshness and label a conservative window without extra calls.

#### Scenario: List models across providers
- **WHEN** two providers have been refreshed
- **THEN** the response carries both providers' models with their refresh timestamps

#### Scenario: Staleness is visible, not enforced
- **WHEN** a provider was refreshed long ago or never
- **THEN** its models (or absence) and timestamp are reported as-is; no entry is hidden or expired by policy

#### Scenario: Windows ride the listing
- **WHEN** an entry has a discovered or persisted context window
- **THEN** the listing carries it as `context_window`; entries without one omit the field

#### Scenario: The source rides the effective window
- **WHEN** an entry's effective window came from a provider-bound snapshot match, or from a cross-provider one
- **THEN** the listing names its source `catalog` or `catalog-min` respectively, with the output limit, tool-call support and reasoning support when the scope is provider

#### Scenario: Snapshot provenance rides the listing
- **WHEN** the listing is read
- **THEN** it reports the active snapshot's source, fetch time, counts and origin (bundled or refreshed)
