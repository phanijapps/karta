# shards/engine/intent

The wrapper every ROOT goal run goes through (the compose piece
`intentpiece` holds it). Since 38b it has one job: compose the run from
the research kind and hand it to the engine.

- `wrapper.go` — `RunGoal`: validate the budget, bind the run's model
  (`bindRootSelection`: the bound ward's orchestrator model when none is
  given, an agent-named run's pinned model — frozen —, the session's
  local-only rule, then the routing fingerprint and tier), check the
  prompt kind (a broken kind fails the run before anything else),
  prepare a research session's durable purpose (`PrepareResearchIntent`,
  released by `AbortResearchStart` if the run cannot start), title an
  untitled session from the goal's first line, render the prompt, and
  run the engine with the engine's default step budget. The engine's
  stream is forwarded as it is. `Resume`, `IsLive`, `Name`,
  `Cancel`, `Steer` and `ExtendSteps` (33) pass through.
- `wrapper_prompt.go` — `promptInputs`: the kind's dynamic inputs —
  `recall` (memory and knowledge lines from alaya), `skills` (34: the
  session's rows), `mcp` (36: the configured servers, read only when the
  kind lists the section), `budget` (28: the engine's default, told).
  `emptyInputs` checks a kind with no dynamic section rendered.
- `model_routing.go` — the model rules above (`applyOrchestrator`,
  `applyLocalPolicy`, `bindRootSelection`).
- `title.go` — `SlugTitle`; `forward.go`, `wrapper_deadline.go` — the
  pass-throughs and the goal deadline.

A research continuation carries its session's original goal as user
data, and — for a session analyzed before the analyst left — that
analysis as advisory text only: no plan, resource or model assignment in
it is authority.

**The pre-run analyst left (38b).** There is no analyzer, router, packet
or decision call in this package; no `analysis_*` event is emitted. What
remains elsewhere on purpose: the domain's analysis types (the database's
rows; off the wire since 38c), the resource index (data for the future
session skill), an old home's `intent_analysis` prompt kind file (no
longer seeded or rendered — 38d), the `intent_analysis.*` config keys
(retired: parsed, named once at boot, unread — 38d).

Tests: `wrapper_test.go` (the kind's sections, the orchestrator pin, the
skills rows, continuations, research admission, the deadline, grants),
`local_policy_test.go` (the model rules), `budget_test.go`, `kinds_test.go`,
`mcp_test.go` (36), `noanalyst_test.go` (38b).
