# compose

The socket plate: the one place where the daemon's capabilities are turned
on, turned off, and wired to each other by name. Stdlib-only — `purity_test.go`
fails the build the moment a Karta or third-party import lands here. The
design record is `openspec/changes/add-composition-runtime`; the paradigm it
realizes is the Cordis "spatiotemporal composability" paper (arXiv
2608.25512), with the platform parts Go cannot host deliberately left out.

## The model

Every capability is a **piece** with the same three parts: what it adds
when turned on (`On`), how to undo that exactly, and which named **slots**
it `Needs`. Pieces never import each other — they ask for a slot by name and
read whatever is behind it. Turning a piece on registers reversible
**effects**; turning it off runs their undos newest-first.

- `effect.go` — the one primitive every mutation passes through.
  `Plate.Effect(do)` runs `do` under the plate lock, holds the `undo` it
  returns, and hands back a `Disposer` that fires at most once. Effects
  belong to the `Scope` that is current; `Scope.close` undoes exactly its
  own, newest first, leaving every other scope intact.
- `slot.go` — `Slot[T]`, a typed socket holding at most one binding.
  `Provide` is itself an effect (withdrawing is tracked and notified). A
  provider gets a fresh `ProviderID` that is never reused, so "the provider
  changed" is detectable by identity — a re-provision with an equal value
  still counts as a change. A second provider is rejected (`ErrSlotTaken`)
  without disturbing the first.
- `piece.go` — the inertial lifecycle `Sleeping → Loading → Active →
  Unloading`, plus `Failed`. One transition at a time per piece; a change
  that lands mid-transition is picked up when it lands. Activation
  snapshots a **committed view** (the provider ids it activated against)
  that the piece reads for its whole life, teardown included. Unload
  withdraws the piece's bindings FIRST (dependents see the loss at once),
  then waits for dependents to finish unloading (`drain`), then runs the
  remaining undos. Failure is sticky: no retry until the target changes.
- `reconcile.go` — the switchboard. `Reconcile(want)` diffs desired entries
  against what is mounted and applies the least disruptive action. Needs
  constrain *activation*, never loading, so there is no load order to get
  wrong. `drain` lives here too.

## Author obligations the runtime does NOT check

1. **An undo must actually undo its own effect — and only its own.** Keep
   undos minimal and inverse-shaped: delete what was inserted, unregister
   what was registered, close what was opened. A wrong undo leaks silently.
2. **Effects on one slot must commute or be serialized by the caller.** Two
   pieces mutating the same binding in an order-sensitive way is a design
   smell; give that state its own slot with its own operations.
3. **`do` must not call back into the plate** — it runs under the plate
   lock. Return an `after` hook for work that must run once the lock is
   released (notification); the plate runs it for you.
4. **`On` registers everything through its scope** so the plate can undo
   it. The returned `undo` is only for non-plate things (a stopped
   goroutine, a closed listener).

## Guarantees, as tests

`props_test.go` and `piece_test.go` are the theorems as properties, run
under `-race`: recovery exactness (unload one piece → every other piece is
as if it never ran), drain-before-withdraw, committed-view stability through
teardown, sticky failure, inertia, and confluent reconciliation across edit
orders. `TestQuiescence` fuzzes 40 rounds × 30 random mount/provide/withdraw
steps over an acyclic graph and asserts everything settles.

## Boundaries

- Imports: stdlib only. Consumers (`pieces/*`, `cmd/zbotd`) import compose;
  never the reverse.
- The plate never emits to the eventbus itself; adopters emit from inside
  their effects/undos if a lifecycle must be observable.
- Out of scope by design: hot module replacement / binary plugins (Go
  cannot evict modules), isolation realms and interception metadata
  (multi-tenant ecosystems), generic string-keyed service location.
