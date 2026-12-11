# 39 — tasks

- [ ] 39.1 **Tests first:** `compaction.TestClearingPlan`, `einohand.TestJunkIsClearedBeforeTheBound`, `chat.TestChatClearsOldToolResults`, `boot.TestChatContextPolicyIsWired` — FAIL on `alpha-hand 36d467c` recorded.
- [ ] 39.2 **The policy:** `compaction.Clearing` (`Message`, `Cleaner`, `Plan`, `Stub`, `EstimateTokens`), `One` as the default behind the seam.
- [ ] 39.3 **The engine:** `clearContext` before the guard at the three send sites; the event with the stats.
- [ ] 39.4 **Quick Chat:** the seams, `ClearingPolicy`, the event; boot's `wireChatContextPolicy`.
- [ ] 39.5 **Records:** the `agent-engine` and `chat-modes` deltas, four package documents, the product record; twelve plants; the oracle; `zbot-reviewer` (round 1: 7 P1 + 4 P2 — fixed or answered in `design.md` D6).
