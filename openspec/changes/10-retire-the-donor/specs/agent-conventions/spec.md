# agent-conventions

## REMOVED Requirements

### Requirement: Backend constitution file

The donor's `backend/AGENTS.md` — its dependency graph, its zone rules —
governed a tree that no longer exists. The rules that still apply (engine
isolation, channel-agnostic core, the purity boundary) are the root
constitution's and `go-rules.md`'s, enforced by `scripts/gates.sh` over the
one tree. Removed with the tree it governed.
