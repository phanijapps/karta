# Proposal

## Why

The second shard, and the first with a real Off: memory (alaya) holds a
database file and runs an embedding worker. Copying it proves two things
the tools shard could not — a shard that owns OS resources releases them
on unmount, and a shard's `Needs` can be satisfied by a slot another
shard provides (it needs the `"tools"` slot for its memory/knowledge
tools). It also brings three small kernel packages (`textutil`,
`typeref`, `noclobber`) into `zh` **because the shard's code imports
them** — not before.

## What Changes

- New module `zbot/shard/memory` at `shards/memory/`: `alaya` (the
  memory + knowledge core over LadybugDB), the `Piece` that opens it and
  publishes `*alaya.System` on a `"memory"` slot, and the embeddings
  producer as a second piece on the same shard (publishes its status on
  `"embeddings"`). Copied from `backend/shards/memory` — only the open/
  close/recall/distill paths the piece exercises; the browse/settings
  surfaces stay in the donor until a harness proposal copies them.
- `zh/{textutil,typeref,noclobber}` copied in (each < 80 LOC, each
  imported by alaya's copied code). The distiller's **prompt** and seam
  types are already in `zh/domain` (02); the distiller worker itself is
  part of this shard.
- **The LadybugDB driver stays a third-party dependency** of the shard
  (`third_party/go-ladybug` via `go.work`), never of `zh`.

## Capabilities

### New Capabilities

- `shard-memory`: memory and knowledge as a shard — opened on a slot,
  closed on unmount, the DB lock released.

## Impact

- **Code**: `shards/memory/` (~6,000 LOC copied from ~10,000). Three
  tiny packages added to `zh/`.
- **Boundaries**: 6.2 enforced for `shards/memory`.
- **Risk**: medium — cgo, a vendored driver, and the extension-loading
  path (`~/.lbdb`) are carried as-is; the conformance seed path is the
  integration proof.
