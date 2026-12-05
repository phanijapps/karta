# Tasks

Each task: copy from `backend/zh/domain` the named types **and only the
types they reference**, into fresh files with fresh file-level docs; do
not `git mv`. `cd zh && go build ./... && go vet ./...` green per commit.

## 1. The tool contract

- [ ] 1.1 `domain/tool.go`: `Def`, `Result` (+ `MCPOrigin`,
  `DelegationResult` and the types `Result` names), `Tool`, `Provider`,
  `Execute`, `Lookup`, `Multi`, `Children`. `purity_test.go` for `domain`.
- [ ] 1.2 `domain/event.go`: `TimelineEvent` and the event-kind
  constants the timeline carries (copied as `Result`/`GoalRequest` need
  them). Test: purity; `Execute` of an unknown tool returns a typed error.

## 2. The seams the next shards implement

- [ ] 2.1 `domain/engine.go`: `AgentEngine`, `ErrNoLiveRun`, `GoalRequest`,
  `UserInput`. `domain/memory.go`: `MemoryStore`, `KnowledgeGraph`, and
  ONLY the types those two interfaces name (the full 2,500-line file is
  the donor, not the copy).
- [ ] 2.2 `eventbus/`: the session-scoped bus (`New`, `Publish`,
  `Subscribe`), with its tests. Imports `domain` only.
- [ ] 2.3 Prove the rule: `deadcode -test ./...` over `zh/` → 0; any
  unreachable `domain` type is deleted, not kept.

## 3. Review

- [ ] 3.1 `zbot-reviewer` read-only; fix P0/P1; record P2s here.
