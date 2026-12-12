# 40c — tasks

- [x] 40c.1 **Tests first:** `server.TestSSEFramesCarryTheParent`, `config.TestRoleSeedV3Upgrade`, the UI unit `delegation-steps` (read; two children of one agent; a root step while a launch is open) — FAIL on `alpha-hand 307b192` recorded.
- [x] 40c.2 **The stream:** `sseEvent.ParentID` on the replay and live mappers and in `writeSSE`.
- [x] 40c.3 **The thread:** `DELEGATE_COMMAND` knows `read`; a launch registers the child id its result names; a child binds by id before the agent name; an attributed root step is never nested.
- [x] 40c.4 **The words:** the shipped `role.md` rewritten for the one engine; the v2 body kept as the upgrade's reference; `upgradeRoleSeedV3` behind `.role-seeded-v3`.
- [x] 40c.5 **Records:** eleven plants (one guard recorded as not planted), the `api-contract`, `system-prompt` and `agent-jk` deltas, the package documents, the product record; plants; the oracle; `zbot-reviewer`.

Rounds: 1 (1 P1 + 4 P2), 2 (0 P0/P1 + 3 P2) — all fixed; the third round was not run over the last commit's test, import and record changes (their plants were re-run instead).
