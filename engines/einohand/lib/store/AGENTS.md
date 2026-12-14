# store

Karta's local SQLite database at `~/.zbot/data/zbot.db` (WAL mode,
`modernc.org/sqlite`, `foreign_keys = ON`). Core tables:

- `sessions` — conversation sessions (`chat` default + `research` sessions,
  optional title, agent ownership and sticky ward binding).
- `executions` — execution tree (root runs and delegated child runs linked by
  `parent_id`, stamped with daemon lifetime for crash orphan recovery).
- `messages` — append-only conversation transcript with atomic per-session
  `seq`, execution linkage, tool calls/results, reasoning, and token usage.
- `compactions` — compaction markers scoped to a session/execution.
- `timeline_events` — durable-first observability rows persisted before bus
  publication.
- `app_settings` and `model_catalog` — daemon settings and cached provider
  model lists.

## Legacy compatibility

`legacy_schema.go` and `legacy_migrations.go` retain the DDL and guarded
migrations for retired legacy `eino`-era tables solely so pre-existing user
databases open, migrate, replay, and cascade-delete (`DeleteWardSession`,
`DeleteWard`) cleanly without data loss. All dead `eino`-era Go query/audit
helpers were deleted; new code touches only the core tables above.

## Boundaries

Imports `zbot/zh/domain`, `modernc.org/sqlite`, and stdlib only. Never imports
any engine, another shard, daemon, or product code.
