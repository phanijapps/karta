# einohand/delegation

Subagent delegation verbs (`karta delegate run|wait|status|cancel|read`) and
their five inner `domain.Tool` wrappers over a `Runner` seam.

## Responsibility
- Parses `karta delegate …` verbs into typed argument maps (`ParseVerb`).
- Exposes the 5 delegation capabilities (`delegate_run`, `delegate_wait`,
  `delegate_status`, `delegate_cancel`, `delegate_read`) via `Tools(Runner)`.
- Carries the triggering bash call ID on context (`WithCallID` / `CallIDFrom`).

## Boundaries
Imports `zbot/zh/domain`, `zbot/engine/einohand/bashtool`, and stdlib only.
