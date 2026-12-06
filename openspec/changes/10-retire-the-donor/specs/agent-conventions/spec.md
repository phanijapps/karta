# agent-conventions

## REMOVED Requirements

### Requirement: Backend constitution file

The donor's `backend/AGENTS.md` — its dependency graph, its zone rules —
governed a tree that no longer exists. The rules that still apply (engine
isolation, channel-agnostic core, the purity boundary) are the root
constitution's and `go-rules.md`'s, enforced by `scripts/gates.sh` over the
one tree. Removed with the tree it governed.

## REMOVED Requirements

### Requirement: Backend dependency graph rule

It required "the backend constitution" to state a dependency graph. That constitution was removed with the tree it governed (10); the graph that still applies is the root `AGENTS.md` Repository Map (zh → shards → daemon → product), enforced mechanically by `scripts/gates.sh` rules 6.1–6.4 — a hand-stated graph is no longer the authority.
