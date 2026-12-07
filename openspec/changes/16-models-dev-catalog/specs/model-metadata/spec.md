# Spec Delta

## Purpose

What a model *is* — its limits and capabilities — as declared by a pinned
public model-metadata snapshot: how the snapshot is bundled, refreshed,
validated and given provenance, and how a model discovered from a
provider is qualified against it. Distinct from `model-catalog`, which is
what the providers list.

## ADDED Requirements

### Requirement: A pinned model-metadata snapshot ships with the daemon and works offline

The daemon SHALL carry a model-metadata snapshot derived from the public
models.dev catalog (`https://models.dev/api.json`), trimmed to the fields
it uses: per provider its id, name and API root; per model its id, name,
family, context limit, output limit, tool-call support, reasoning support,
input modalities, cost, release date and status. The snapshot SHALL record
its provenance — source URL, upstream fetch time, the SHA-256 of the
upstream document and of the bundled snapshot, and its provider and model
counts. Generating the snapshot from the same upstream document SHALL be
reproducible (byte-identical output). The snapshot SHALL answer every
question about a bundled model with no network.

#### Scenario: It answers offline
- **WHEN** the daemon starts with no network and a client asks about a bundled model
- **THEN** the answer comes from the snapshot and no request is made

#### Scenario: Provenance is reported, not assumed
- **WHEN** a client reads the model listing or the snapshot's status
- **THEN** the snapshot's source URL, fetch time, digests and counts are reported alongside the models

#### Scenario: The pin is followed by tests
- **WHEN** the bundled snapshot is replaced
- **THEN** the suite fails until the recorded digests and the measured facts it asserts are updated to match the new document

#### Scenario: A malformed snapshot is refused whole
- **WHEN** a snapshot document lacks a provider map, carries a model without an id, or declares a limit outside 1…100,000,000
- **THEN** it is rejected rather than partially loaded, and the previously active snapshot stays active

### Requirement: A discovered model's metadata is qualified by its provider first

A catalogued model SHALL resolve against the snapshot within its
provider's bound providers first (explicit `catalog`, then exact base
URL, then host; a loopback or private host never binds), by exact id or
with one trailing `:tag` removed; failing that, across every provider
publishing that id, its vendor-prefixed form, or its `:tag`-stripped
form. A provider-bound match SHALL supply full metadata; a
cross-provider match only the smallest limits and no tool support. Every
result SHALL name its scope: provider, cross or unknown.

#### Scenario: Bound by exact endpoint
- **WHEN** a provider's base URL equals a snapshot provider's API root (for example the z.ai coding-plan endpoint)
- **THEN** its models resolve within that snapshot provider first

#### Scenario: Bound by host, tried in order
- **WHEN** several snapshot providers share the provider's host
- **THEN** the exact-URL provider is tried first, then its host siblings, and a model absent from the first resolves in the next

#### Scenario: An explicit declaration wins
- **WHEN** a provider declares `catalog` naming a snapshot provider
- **THEN** its models qualify against that provider before any host match

#### Scenario: A local endpoint never binds
- **WHEN** the provider's host is loopback or on a private network
- **THEN** no snapshot provider binds to it, however its address compares, and its models resolve cross-provider or not at all

#### Scenario: One tag is tolerated inside the bound provider
- **WHEN** a listing names `openai/gpt-6.2-astra:batch` and the bound snapshot provider publishes `openai/gpt-6.2-astra`
- **THEN** the model resolves with scope provider

#### Scenario: Cross-provider is conservative
- **WHEN** a model id is discovered on an unbound provider and several snapshot providers publish that exact id with differing context limits
- **THEN** the resolved context is the smallest of them, the scope is cross, and tool-call support stays unknown

#### Scenario: A model nobody publishes is unknown
- **WHEN** no snapshot provider publishes the id in any of the accepted forms
- **THEN** no metadata is supplied and the scope is unknown

### Requirement: The snapshot refresh is explicit, opt-in and offline-safe

The daemon SHALL fetch a snapshot only on an explicit catalog refresh
request and only when a catalog URL is configured — never at startup,
on a timer, or within a run. The request SHALL be a GET of the
configured URL carrying no user data, with a stored `If-None-Match`
validator when one exists. A fetched document SHALL be validated and
size-capped before it replaces the active snapshot, SHALL be stored with
its provenance under `~/.zbot/config/providers/`, and SHALL lose to a
bundled snapshot fetched later. A failed refresh SHALL keep the active
snapshot and report a typed failure; an empty URL SHALL remove the
operation.

#### Scenario: No request without consent
- **WHEN** the daemon boots, idles, lists models, refreshes a provider's models, and completes a chat run
- **THEN** it issues zero snapshot requests

#### Scenario: Refresh replaces the snapshot with provenance
- **WHEN** the refresh is requested and the fetched document is valid
- **THEN** it becomes the active snapshot, its provenance is reported, and it survives a restart

#### Scenario: Not modified keeps the snapshot
- **WHEN** the server answers the conditional request with Not Modified
- **THEN** the active snapshot stays and the refresh reports success with the existing provenance

#### Scenario: A bad document keeps the old snapshot
- **WHEN** the document is unreachable, is not JSON, lacks a provider map, or exceeds the size cap
- **THEN** the active snapshot is unchanged and the typed failure is returned

#### Scenario: An older snapshot is not a downgrade
- **WHEN** a stored snapshot was fetched before the bundled snapshot
- **THEN** the bundled one stays active and the status says so

#### Scenario: Disabled means absent
- **WHEN** no catalog URL is configured
- **THEN** the refresh operation answers not-found and nothing is ever fetched; the bundled snapshot still answers

### Requirement: Metadata never decides availability or locality

A snapshot match SHALL NOT establish that a model is available to a
credential, nor its locality tier. Availability SHALL come only from the
provider's own listing; locality SHALL stay provider-reported or
operator-declared. Tool-call support SHALL be taken only from a
provider-bound match or the provider's own report.

#### Scenario: Availability stays the provider's word
- **WHEN** a snapshot provider lists models the credential cannot use
- **THEN** those models do not enter the catalog and are not offered

#### Scenario: Locality stays out of the snapshot
- **WHEN** a model's snapshot entry says its weights are open, or a local host serves a model the snapshot attributes to a cloud provider
- **THEN** the model's tier is unchanged by the snapshot

#### Scenario: Tools are known only from the bound provider
- **WHEN** a model matched only cross-provider
- **THEN** its tool-call support is unknown and a tool-requiring proposal that names it is still refused
