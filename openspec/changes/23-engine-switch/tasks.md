# Tasks

The build-time switch: one tagged wiring file per engine in the composer,
two builds of the product and the headless daemon, the oracle on both. No
engine changes, no contract change, no UI change. Per commit: the touched
units green; every guard plant-falsified (one "planted:" clause per task).

## 1. The wiring

- [ ] 23.1 Worktree `factory/23-engine-switch` from `main`. Baseline: both
  binaries build today (`build:agent-jk`, `build:daemon`); the product
  carries no einohand code (strings). Recorded in `ACCEPTANCE.md`.
- [ ] 23.2 `daemon/boot/engine_eino.go` (`//go:build !einohand`): every
  line that names `einoengine.*` moves here verbatim — the mount and
  Configure callback, the catalog and routing restore, the session-state
  and compactor wiring, the evidence reviewer, the model-proposal
  validator — behind three functions the shared recipe calls
  (`mountEngine`, `engineExtras`, `progressiveSkills`). Measures: the
  default build is byte-for-byte today's behaviour (`test:daemon`,
  `test:conformance:product`); `grep` finds no engine name outside the
  two wiring files. Planted: an `einoengine.` reference left in a shared
  file (the AC2 grep names it).
- [ ] 23.3 `daemon/boot/engine_einohand.go` (`//go:build einohand`):
  `einohand.New(Deps{…})` mounted on the seam slot; nil extras; the
  eino-only recipes skipped; the routes that need them keep their
  contract (`unavailable`); `engine_loop` ignored with a boot notice.
  Measures: `go vet -tags einohand ./...` clean; a boot test under the
  tag: `Name()` is `einohand` on the slot and the product serves a goal
  run through it with exactly one tool definition. Planted: the tag
  inverted on the einohand file (the two files collide → the build fails).

## 2. The builds and the oracle

- [ ] 23.4 Taskfile: `build:agent-jk-hand`, `build:daemon-hand`
  (`-tags einohand`); `check:daemon-hand` (vet + lint + tests under the
  tag); `test:conformance:product-hand`; `gates` vets the daemon under
  both tags; `verify` includes them. Measures: `task check:daemon-hand`
  green; `task gates` OK. Planted: the hand tag dropped from
  `check:daemon-hand` (it then measures the default build twice — the
  task's own `Name()` assertion fails).
- [ ] 23.5 The conformance scenario for the one-schema run: a
  deterministic fake-model research path on the product fixture asserting
  a `tool_call` frame, a completion, and no raw command in the
  generated-client transcript — passing on both builds. Planted: the
  fake model offering a second tool definition under the hand build (the
  one-definition assertion fails).

## 3. Documents and close

- [ ] 23.6 `daemon/boot/AGENTS.md` (the two wiring files and what each
  carries); the root `AGENTS.md` (the map's engines lines say how each is
  built; the Verification section names the `-hand` targets and
  `check:daemon-hand`); `docs/product/product-context.md`: the product
  ships as two builds, the window launches the eino build until the
  owner switches.
- [ ] 23.7 Read-only review; every P0/P1 re-verified by running; `task
  verify` green (both builds); the one-shot prints `ALL ACS MET`; each
  AC's FAIL on `main` recorded.
