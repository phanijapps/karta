# einohand/compaction

Engine-side bridge over `shards/engine/compaction`: measures Eino messages +
tool schemas, plans request-only tool-result clearing, and runs the input guard.

## Responsibility
- `RequestBytes`: measures serialized Eino messages + tool definitions.
- `PlanClearing`: maps Eino messages to `compaction.Message` and applies a
  `compaction.Cleaner`, mutating only the live slice and returning stats.
- `Check`: consults a `compaction.ContextPolicy` before sending to the model.
- `ResolvePolicy`: selects per-agent compaction overrides (`none`,
  `input-guard`, `clear`) or falls back to the model's configured policy.

## Boundaries
Imports Eino schema (`github.com/cloudwego/eino/schema`), `zbot/zh/domain`,
and `zbot/shard/engine/compaction` only.
