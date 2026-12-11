# 37 — tasks

- [ ] 37.1 **Tests first:** `compaction.TestInputGuardIsCheckRequest`, `TestPoliciesRouteAModel`, `TestPoliciesFromConfig`; `config.TestCompactionFreehandModels`; `einohand.TestContextPolicySeam`; `boot.TestContextPoliciesAtBoot` — FAIL on `alpha-hand 9859664` recorded.
- [ ] 37.2 **The seam:** `compaction/policy.go` (`ContextPolicy`, `Request`, `InputGuard`, `KnownPolicies`, `Policies`, `PoliciesFromConfig`).
- [ ] 37.3 **The loop:** `Engine.checkRequest` over the policy; the three callers; `Deps.ContextPolicyFor`.
- [ ] 37.4 **The config and the wiring:** `compaction.freehand_models` validated; `boot.contextPoliciesFor` into the engine's deps.
- [ ] 37.5 **Records:** the `agent-engine` delta, four package documents, the product context; eleven plants; the oracle; `zbot-reviewer`.
