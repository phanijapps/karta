# domain

The harness's pure contracts: the types every shard may name, with no
behavior that belongs to a shard. Stdlib only — `purity_test.go` enforces
it, including an explicit guard against intra-`zh` imports (those have no
dot in their first path segment, so the stdlib rule alone cannot see them).

## Copied by reference, not by weight

A type exists here only if a shard's copied code names it, or a copied
type references it. This package was built for the tools shard
(`shards/tools`, proposal 03): its code names nine symbols — `Tool`,
`Def`, `Result`, `Provider`, `MCPOrigin`, `DelegationResult`, `Execute`,
`Lookup`, `Multi`, `Children` — and their transitive closure is seventeen
declarations, ~300 LOC. The donor's `domain` is 2,531 LOC; the other 88%
is not copied until the shard that names it arrives (memory in 04, engine
in 05), each adding only what its code references. `deadcode` over `zh/`
is 0 and must stay 0: a type nothing references is not copied.

- `tool.go` — the model-facing tool contract and its composition
  operations (`Execute`, `Lookup`, `Multi`, `Children`). Shards PROVIDE
  this contract; they are not its home.
- `delegation_handoff.go` — the vocabulary a delegate tool returns:
  what the child did, what it produced, what the orchestrator may read.
- `ward_source.go` — the identity of a ward-scoped read, captured before
  dispatch so a result can be re-authorized against its ward.
- `execution_budget.go` — pure budget constants.
