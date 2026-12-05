# Tasks

Each task: copy from `backend/zh/domain` the named types **and only the
types they reference**, into fresh files with fresh file-level docs; do
not `git mv`. `cd zh && go build ./... && go vet ./...` green per commit.

## 1. The tool contract

- [x] 1.1 `domain/tool.go`: `Def`, `Result` (+ `MCPOrigin`,
  `DelegationResult` and the types `Result` names), `Tool`, `Provider`,
  `Execute`, `Lookup`, `Multi`, `Children`. `purity_test.go` for `domain`.
  **Done — and measured:** the tools shard names 9 symbols; the closure is
  17 declarations, 211 LOC (8% of the donor).
- [x] 1.2 `domain/event.go`: **not copied — out of closure.** `Result` and
  `Execute` reference no timeline event; `DelegationPayload` (one type,
  extracted from the donor's event.go into delegation_handoff.go) is the
  only event-adjacent type the closure needs. `TimelineEvent` is copied by
  05, when the engine's code names it. Test for `Execute`'s typed error:
  done in tool_test.go.

## 2. The seams the next shards implement

- [x] 2.1 `domain/engine.go` + `domain/memory.go`: **not copied — out of
  closure.** No code in `zh/` or the tools shard names `AgentEngine`,
  `MemoryStore` or `KnowledgeGraph` yet. They are copied by 04 (memory)
  and 05 (engine), by what those shards' copied code references. Copying
  them now would leave exported interfaces nothing implements — the exact
  orphan `deadcode` is here to catch.
- [x] 2.2 `eventbus/`: **not copied — out of closure.** The tools shard
  imports nothing from it (measured). It is copied by 05, when the engine
  publishes to it.
- [x] 2.3 Prove the rule: `deadcode -test ./...` over `zh/` → 0. **Done:
  0.** No unreachable type was ever copied, so none had to be deleted.

## 3. Review

- [ ] 3.1 `zbot-reviewer` read-only; fix P0/P1; record P2s here.
