## 1. Honest, usable delegation

- [ ] 1.1 Classify blank/reasoning-only completions, preserve observed finish reason, and bound child generation where supported. Add configured capability-aware admission and evidence checks without loosening explicit denies. Test fake reasoning-only output, no search, irrelevant tool use, real fake search, and a valid artifact-only handoff.
- [x] 1.2 Clamp positive oversized reads while preserving scope, byte offsets, UTF-8, post-hook redaction and replay. Exercise the observed 14,000-byte request, wrong owners and denied replies.

## 2. Stop burning completed research

- [ ] 2.1 Align the local-overflow outcome with the single reclaim pass owned by `retain-session-history-through-compaction`: typed result naming the limiting component, attributed event, no second pass, no provider call, no tool replay. Test the 77-token-over case with large tool schemas, protected context, `PreCompact` denial, and an irreducible fixed payload.
- [ ] 2.2 Define the session-scoped synthesis-only retry contract and generate bindings before implementation. Implement a bounded tool-free packet bound to the selected failed execution (no research tools, delegates, `get_message_by_id`, or delegation reads), reuse admission, persist each attempt, handle busy and stale executions, expose retry/progress in the client, and update product/architecture docs. Do not repurpose `/resume` or `/continue`.
- [ ] 2.3 Add end-to-end fake-provider regressions for a research run that can recover and finish, a synthesis failure/restart, rejection of denied evidence, and an evidence gap. Assert that retry invokes no research tools or delegates. Document the separate small real-search smoke procedure for the installed research agent.

## Review and hardening

- [ ] 3.1 Run read-only `zbot-reviewer` for this scope; fix all P0/P1 findings and fix or record remaining P2s.
- [ ] 3.2 Re-run `CONTRACT_CHANGE=1 task verify` after review fixes; check codegen drift, strict OpenSpec validation, and `git diff --check`.
