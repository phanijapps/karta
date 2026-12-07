# modelsdev

The daemon's copy of **what a model is** — its limits and capabilities —
as declared by the public [models.dev](https://models.dev) catalog.
Pure data and pure rules: it imports nothing of the tree and nothing
outside the Go standard library.

- Vocabulary: a **vendor** is one catalog entry (a service's whole
  offering — a dictionary, never a menu; nothing here lists or offers
  models). A **configured provider** is the daemon's provider record;
  this package never sees one — callers pass a base URL or an explicit
  vendor id. **Scope** is how a model's metadata was found: `bound`
  (inside the configured provider's binding), `cross` (any vendor,
  conservative), `unknown`.
- `decode.go` — the document types; `Decode` reads the upstream
  `api.json` and trims it to the fields the daemon uses; `Canonical`
  and `ReadCanonical` are the bundled/cached form; a document is refused
  whole (`ErrInvalid`) when it is not a vendor map, a vendor has no
  models map, a model has no id, or a limit is negative or above
  `MaxLimit`.
- `index.go` — `Index` arranges one document for lookup (exact keys and
  bare names behind a vendor prefix), in a stable order. A nil `Index`
  is "no snapshot": safe to call, answers nothing.
- Never decides availability (that is the provider's own listing),
  locality (provider-reported or operator-declared) or eligibility for
  routing (the snapshot's tool and reasoning facts ride the model; no
  routing input is set from them).
- `bundle.go` — `Generate` makes a pin's two artifacts from an upstream
  document (the gzipped canonical form + provenance with both digests);
  the same input and meta always yield the same bytes.
  `ReadBundle` loads one, refusing it whole when its bytes do not match
  the digest recorded for it (`ErrDigest`). `cmd/bundle` is the thin
  file-in/file-out generator behind `task catalog:bundle RAW=…
  FETCHED=…` — it takes no context and makes no request; the fetch is
  a separate, explicit act recorded in the pin's commit.
- `TestSnapshotBoundary` is the **only** enforcement of the stdlib-only
  boundary (a design choice, not a gate): it runs `go list -deps` on this
  package — not `-test` — and fails on any dependency with a dot in its
  first path segment or under `zbot/`.
