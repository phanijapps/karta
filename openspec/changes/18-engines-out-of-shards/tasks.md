# Tasks

Engines out of shards: a path move, a seam-typed slot, rules about engines.
No logic, contract or behaviour change; every existing test passes
unchanged. Per commit: the touched units green; every new guard
plant-falsified (make it fail by breaking the rule it guards, restore — one
"planted:" clause per task).

## 1. The move

- [ ] 1.1 Worktree `factory/18-engines-out-of-shards` from `main`. Record
  the engine suite's baseline on `main` (`cd shards/engine && go test -race
  -count=1 -v ./eino/`: packages `ok`, `--- PASS:` count) in
  `ACCEPTANCE.md` before touching anything.
- [ ] 1.2 `git mv shards/engine/eino engines/eino`; module
  `zbot/engine/eino` with `replace` to `../../zh` and `../../shards/engine`;
  `go.work`; the import path in the five importing directories
  (`daemon/boot`, `daemon/server/steer_handlers_test.go`, the three pieces).
  Measures: the engine's whole suite with `-race` — same packages `ok`, zero
  failures, the baseline `--- PASS:` count. Planted: a dropped `replace`
  (the module must fail to resolve standalone, not by workspace accident).

## 2. The seam

- [ ] 2.1 `git mv shards/engine/enginepiece engines/eino/piece` (imports
  adjusted; it stays the one caller of the constructor). Then the slot's
  type: `intentpiece.Slots.Engine` and `recoverypiece.Slots.Engine` →
  `*compose.Slot[domain.AgentEngine]`, `Live.Engine` → `domain.AgentEngine`;
  the composer creates the seam-typed slot and asserts the concrete adapter
  once per recipe that needs it. Record every edit the compiler forced.
  Measures: `TestEngineSlotIsTheSeam` in both consumer pieces (a
  compile-time assertion on the slot's type plus a published fake engine
  read back through the plate); `TestPiecePublishesTheSeam` in the piece.
  Planted: the slot typed back to the concrete adapter (the assertion test
  fails to compile).

## 3. The rules

- [ ] 3.1 `scripts/gates.sh`: rule 5.1's exception `^engines/`; the shard
  loop refuses `zbot/engine/`; `ENFORCED_ENGINES="eino"` loop (standalone
  resolution + closure `zbot/zh`, `zbot/shard/*`, `zbot/engine/<itself>`);
  `engines/eino/boundary_test.go` (the shard's pattern with the three
  allowances). Measures: `task gates` → `gates: OK`. Planted: an Eino import
  placed under `daemon/` (5.1 fails naming it); `zbot/engine/eino` imported
  from a shard (6.6 fails); each restored.
- [ ] 3.2 `docs/development/go-rules.md`: 5.1 rewritten, 6.6 added, each with
  its rationale and enforcement.

## 4. Workspace, tasks, documents

- [ ] 4.1 Taskfile: `build`, `test:engines`, `lint:engines` loops over
  `engines/*/`; `verify` includes them. Measures: `task test:engines` green
  on the moved suite. Planted: the engine module's tests skipped by a broken
  loop (the task must fail, not pass silently).
- [ ] 4.2 Documents: root `AGENTS.md` (Repository Map gains `engines/`;
  the Verification bullet says "only engines import Eino");
  `shards/engine/AGENTS.md` (the engine left; no "the ONLY code that imports
  eino"); `engines/eino/AGENTS.md` (moved, header updated);
  `docs/architecture/goal-repository-layout.md` (the tree, the "intent is in
  the engine shard" note).

## 5. Close

- [ ] 5.1 Read-only review; every P0/P1 re-verified by running; `task
  verify`; the one-shot prints `ALL ACS MET`; each AC's FAIL on `main`
  recorded in `ACCEPTANCE.md`.
