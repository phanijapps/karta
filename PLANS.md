# Plans

This is the delivery status, with OpenSpec as the source of scope and decisions.

| Area | Status and source |
| --- | --- |
| Engine consolidation | Shipped: einohand is the sole engine; its framework-free runtime lives in `engines/einohand/lib/`. See the [retirement change](openspec/changes/30-one-engine/) and [Architecture](ARCHITECTURE.md). |
| Agent definitions | Shipped: canonical YAML, daemon and CLI CRUD, and explicit `$<agent>` dispatch. See [42 — Agent management](openspec/changes/42-agent-management/). |
| Shell and agent chats | Shipped in the existing SPA as Quiet Studio: shell simplification, Agents Hub and new agent-scoped chats. [43 — Hermes UI refresh](openspec/changes/43-hermes-ui-refresh/) is the design record, not evidence of a Hermes Desktop rebuild. |

## Deferred or unresolved

- **Persistent agent chats:** Launchers currently start a fresh chat and scope
  it in memory. A durable agent/session binding needs an explicit contract-first
  change; a title prefix cannot supply identity.
- **Skills content:** The shell change did not refresh the skills or prompt
  content. That is not part of the docs reorganization either.
- **Frontend verification:** The shell refresh commit (`7fb9683`) recorded one
  full-suite [`rail-peek`](agent-jk/ui/tests/rail-peek.spec.ts) clock failure,
  reproduced on its base and not in its isolated run. This is an observed flake,
  not a claim about a fresh run. The [budget script](scripts/ui-budget.sh)
  sets CSS to 117 kB; the [design record](openspec/changes/43-hermes-ui-refresh/design.md)
  called for explicit approval to raise 116 kB. The recorded increase does not
  itself establish that approval or a new policy.

Use [`openspec/changes/`](openspec/changes/) for proposed work and
[`openspec/specs/`](openspec/specs/) for maintained capability contracts. Do not
promote historical items from [`docs-bak/`](docs-bak/) into a roadmap without a
current decision.
