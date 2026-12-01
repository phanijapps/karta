# store

Karta's local SQLite database at `~/.zbot/data/zbot.db` (WAL mode,
modernc.org/sqlite — pure Go, no cgo). Five append-only tables: sessions
(the session model: one `chat`-type default quick chat + many
`research` sessions, each with a type set at creation and a mutable
ward binding), executions (tree: root chat, subagents
later), messages (one row per turn with execution linkage, tool fields,
provenance, request token usage, atomic per-session seq), compactions
(context markers scoped to an execution), and timeline_events (durable
observability, persisted before volatile notification).

- Conversation history is append-only during runs. Explicit clear and ward
  session deletion are exceptions. `DeleteWardSession` removes one ordinary
  ward research session, its compactions, messages, events, and execution
  tree in a transaction; the API caller holds the session's run lease.
- `Append` assigns per-session `seq` atomically inside the INSERT (the
  agentzero trick); `Replay` is cursor-paginated by seq.
- `HistoryWindow` is the compaction-aware, exchange-complete provider
  context view (latest in-scope marker + suffix, front-trimmed at tool
  exchange boundaries, `NeedsCompaction` signal). Display reads use
  `Replay`; only provider-facing context uses `HistoryWindow`.
- `delegation_results.go` stores one post-hook model projection/authorization
  per raw tool-result row. The reference keys the durable row occurrence.
  Approved structured handoffs commit that projection and their completion
  event in one transaction before the receipt can reach the model or stream.
  Ranged reads require the owning execution and session plus the readable
  flag; an older row without a projection never authorizes a ranged read.
  Clearing a conversation cascades from the raw row to its projection.
- `Tail` / `HasRowsBelow` (`messages_tail.go`) — the transcript's backward
  page (`before_seq`, 0 = the last page; web-replay-parity).
- `EnsureSession` idempotently creates the session row (typed at
  CREATION only — the type is immutable) and root execution.
  `SetSessionWard`/`SetSessionTitle` rebind/rename; `ListSessions`
  orders by recent activity (the sidebar's ordering) and exposes
  type + ward for grouping.
- Imports only stdlib + modernc.org/sqlite; sits below chat and server.

- `SetSessionTitleIfUntitled` (sessions.go) is the auto-titling write:
  a conditional UPDATE that never overwrites a user title.
- Executions: `CreateChildExecution` records a delegated sub-agent run;
  `CreateAnalysisExecution` records the intent-analyst's decision row
  (`exec-intent-<nano>`, parented under the root, `agent` = `delegation`
  = the analyst name, `task` = the goal) — the root row is ensured first
  (FK). `FinishExecution` is the one terminal write and rolls request
  token usage in. `ActiveRuns`/`ExecutionResult` read root outcomes.
- `LatestEventOfKind(sid, kinds...)` reads the newest event of any of
  the kinds (the session-state surface's latest TERMINAL analysis).
- Attribution (run-legibility): `messages.agent` (the acting agent;
  guarded migration `migrateMessagesAgent`; "" on legacy rows reads as
  root), `Events` left-joins `executions` so every row carries its
  agent even when the payload predates it, `SetExecutionAgent`,
  `ExecutionUsage`, `SessionExecutions` (bounded — the state surface's
  run cost) in executions.go.
- `model_catalog` (catalog.go): per-provider `[{id, context_window}]`
  JSON + refresh time; rows from before windows existed hold a plain
  string list and still decode (`decodeCatalogModels`).
