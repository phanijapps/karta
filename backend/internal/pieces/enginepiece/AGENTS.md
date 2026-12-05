# enginepiece

The agent engine (the Eino adapter) as a compose piece — the third brick
on the plate, and the first that is a **hub**, not a leaf.

- **On**: `einoengine.New(deps)` → `Configure(eng)` → publish the live
  `*einoengine.Adapter` on the slot. Configure runs exactly once, before
  publication, so nothing downstream ever sees a half-configured engine.
- **Off**: the scope withdraws the binding; consumers drain first. The
  adapter holds no OS resource to release — its goroutines end with run
  cancellation, which daemon shutdown already drives — so the piece has
  **no own-undo, and says so** rather than inventing a close.

**Why a Configure callback, not 13 setters in On.** The engine is
configured through ~13 ordered setters, several depending on values derived
mid-sequence (the model catalog, the input budget). That procedure is
wiring, and wiring belongs to the composition root (`cmd/zbotd`). This
piece owns the *lifecycle*; the root owns the *recipe*. Re-enacting the
setters here would just relocate `main.go` into a jacket — a god class by
another name. The seam keeps the piece file honest about what it is.

Imports `compose` + `engine/eino` (+ the three types `New` takes) only.
Never other pieces, never `cmd/zbotd`. The engine package is untouched.

Tests build real dependencies (providers store, SQLite store, eventbus);
nothing dials a model, because construction and the setters never make a
network call.
