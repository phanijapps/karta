# Tasks

Greenfield. Every task is one commit that leaves `go build ./...`,
`go test -race ./...` and `go vet` green in `zh/`. The old `backend/` is
never touched. The old `backend/zh/compose` may be READ for what the
guarantees are; nothing is copied from it that a shard needs to plug in.

## 1. The module

- [x] 1.1 `zh/go.mod` (module `zbot/zh`), `zh/compose/` with `AGENTS.md`
  (responsibility, boundaries, the two unchecked author obligations),
  and `purity_test.go` (stdlib-only; fails the build on any other import).
  Add `zh` to the root `go.work`. `go build ./...` green on an empty
  package.
- [x] 1.2 `effect.go`: `Scope`, `Effect(do) Disposer`, once-guard, LIFO
  teardown, independent scopes. Tests: fires-once, LIFO, independence,
  dead scope refuses effects, 100× concurrent disposal under `-race`.
- [x] 1.3 `slot.go`: `Slot[T]`, `NewSlot`, `Provide(scope, v)`, `Get()`,
  provider id, `ErrSlotTaken`, `ErrScopeClosed`. Tests: provide/get/
  withdraw, double-provide rejected without disturbing the first, ids
  never reused.
- [x] 1.4 `piece.go`: `Piece`, `Binding`, `View` (+ typed `Value[T]`),
  `State`, `PieceState`, `Mount`/`Unmount`, target digest, reactive
  activation, inertial state machine, committed view (frozen values),
  `withdraw` → `drain` → `close` → own-undo, `WaitTornDown`.
  Tests: sleeps until needs; re-forms on replacement; committed value
  stable through teardown; drain ordering with a second scope effect;
  sticky failure; inertia; unmount-while-loading tears down fully.

## 2. The guarantee tests

- [x] 2.1 `props_test.go`: recovery exactness (unload one piece → others
  as if it never ran), provider outlives consumer, quiescence fuzz (40×30
  random mount/provide/withdraw over an acyclic graph, everything settles).
  Every test `go test -race -count=50` clean.
- [x] 2.2 `deadcode -test ./...` reports **zero** unreachable functions in
  `zh/compose`. `go vet` clean. No file over 500 LOC.

## 3. Review

- [ ] 3.1 `zbot-reviewer` read-only over `zh/`; fix every P0/P1; record
  P2 dispositions here.
