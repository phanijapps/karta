# Tasks

Deletion with a hundred re-points. Per commit: the touched units green;
the oracles are the module builds, `task verify`, the conformance suites.

## 1. What the new tree still borrowed

- [x] 1.1 Worktree. `third_party/` at the top level: move the vendored
  driver + extensions (`mv backend/third_party/* third_party/`);
  `.gitignore`; `go.work` (`./third_party/go-ladybug` replaces the two
  backend entries); the three `replace`s. Every module builds; the
  memory shard's real-driver suite green.
- [x] 1.2 The vendoring tool → `shards/memory/tools/lbug-setup` (it
  imports the driver — it must live in a module that requires it);
  output → `../../third_party/ladybug-ext`. `task setup:alaya` runs it
  from there, then the product's CLI `daemon setup`.
- [x] 1.3 `golangci.yml` → the repo root; every lint task and the
  hygiene ratchet re-pointed.

## 2. The gates, re-scoped

- [x] 2.1 `scripts/backend-gates.sh` → `scripts/gates.sh`: no `cd
  backend`; the donor-only rows retired (LOC grandfathers, the rename
  seams' backend entries, the donor deadcode count); 1.1/2.2/5.3/5.5/
  5.7/6.x over the new tree; every surviving row plant-falsified once
  more on the new tree.
- [x] 2.2 `scripts/hygiene-gates.sh`: no `cd`; deadcode baseline 8 → 0;
  every row's measurement over the new tree only.

## 3. The deletion

- [x] 3.1 `git rm -r backend`. Taskfile: the donor tasks removed; `fmt`
  and `verify` cover the new tree; codegen's donor apiclient step ends.
  `task verify` green.

## 4. The record

- [x] 4.1 Archive 01–09 (`openspec archive`); the retired-names rule
  green. MODIFIED deltas for the specs naming donor paths;
  `dev-backend-quality` REMOVED (this change's delta).
- [x] 4.2 Docs and tooling: root `AGENTS.md`, the goal doc, go-rules
  (donor-only rules retired, 6.x all enforced), README, `.agents/skills`,
  `.pi/agents`, `.codex`, `openspec/config.yaml`, `docs/*`.
- [ ] 4.3 Each AC verified to FAIL first, then pass; one-shot prints
  `ALL ACS MET`. **2026-12-06:** AC1–AC5 each FAIL on `main`@`5cd36d2`
  and PASS on this branch (per-AC scripts, split from the one-shot).
  Three amendments from running them (ACCEPTANCE.md). The final line
  (`task verify`) is red on THIS desktop only: 126 of the kernel's 128
  inotify instances are held by desktop apps; the four watcher-opening
  engine packages fail at `inotify_init` (environment finding in
  ACCEPTANCE.md). Every other verify step ran individually and is green.
  Awaiting the operator: `sudo sysctl fs.inotify.max_user_instances=512`.
