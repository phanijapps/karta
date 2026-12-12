# 40a — tasks

- [x] 40a.1 **Tests first:** `store.TestChildExecutionIsTiedToItsParent`, `einohand.TestDelegateRunFoldsTheChildsAnswerBack`, `TestTheChildSeesOnlyItsBriefAndTheRootOnlyTheAnswer`, `TestCancellingTheParentCancelsTheChild`, `TestDelegateWaitTimesOutWithoutCancelling`, `TestDelegateRefusalsAreTyped`, `TestADepthCapOfZeroOffersNoDelegation`, the product scenario `research.delegated-review`, the UI unit `delegation-steps` — FAIL on `alpha-hand 6bc8763` recorded (`ACCEPTANCE.md`).
- [x] 40a.2 **The record:** `store.StartChildExecution` (the child tied to its parent's session, stamped for the sweep), `ChildAnswer`, `ChildExecutions`.
- [x] 40a.3 **The engine:** the `delegate` family on the seam (`delegateVerbs`, four capabilities), the delegator (admission, the cap, launch, supervise, join, wait/status/cancel), the child's run (`startChild`), the root's prompt note and `karta help delegate`; `Deps.Delegation` from the config.
- [x] 40a.4 **Isolation and lifetime:** the history filtered by execution; a child's bounds; the parent's exit joins its children; the end state a delegator reads.
- [x] 40a.5 **The chat stream:** a `karta delegate …` bash call is named by its verb; the child nests under the call that started it; wait/status/cancel read as what they do.
- [x] 40a.6 **Records:** twenty-three plants, the `engine-delegation` and `agent-engine` deltas, the package documents, the product record; plants; the oracle; `zbot-reviewer`.

Rounds: 1 (3 P0 + 6 P1 + 4 P2), 2 (1 P0 + 3 P1 + 2 P2), 3 (1 P1 + 2 P2), 4 (0 P0/P1 + 1 P2, a test flake — fixed; twelve race runs and the plant's three runs stand in for a fifth round over a test-only change).
