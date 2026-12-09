# intent-analysis

## MODIFIED Requirements

### Requirement: Analysis injects as a prompt section and gates approach

A successful analysis SHALL render as a `<task_analysis>` section in the
root run's system prompt, in the research kind's order (children
unaffected), including the fast-path instruction when approach=simple
(skip multi-step orchestration). The recommendations are advisory — the
model decides. The kind's `<ward_step>` section SHALL additionally act on
the ward recommendation: `use_existing` instructs the root to call
`ward_use(<name>)`; `create_new` instructs `ward_create(<name>,
<archetype>)`. The analysis stays advisory — the MODEL calls the tools;
the middleware never enters a ward on its own.

#### Scenario: Simple approach stays lean
- **WHEN** analysis says approach=simple for a quick question
- **THEN** the injected section tells the model to answer directly without orchestration

#### Scenario: Recommendation becomes instruction
- **WHEN** the analysis recommends use_existing "stock-analysis"
- **THEN** the `<ward_step>` section names ward_use("stock-analysis")
  as the first structural step

## ADDED Requirements

### Requirement: The analyst's prompt is a kind

The analyst's system prompt SHALL be composed from the `intent_analysis`
kind: `rubric: $rubric` — the analyst's candidate chain (inline body →
the agent's prompt → `intent-analysis` → the embedded default) supplies the
rubric body, unchanged — and `plan_protocol: $plan_protocol`, which the
analyst supplies from the seeded, editable `intent-plan.md`; when the file
is absent or empty the embedded paragraph SHALL be used. At run time a
kind that cannot be rendered SHALL degrade to the same two tags and say
so through the composition root's log; a kind missing or unparseable at
boot fails startup (the system-prompt spec's boot validation).

#### Scenario: The plan protocol is a file

- **WHEN** `config/prompts/intent-plan.md` exists and is edited by the
  owner
- **THEN** the analyst's prompt carries the edited text inside
  `<plan_protocol>`

#### Scenario: The file is gone

- **WHEN** `intent-plan.md` is deleted
- **THEN** the analyst's prompt carries the embedded plan protocol and the
  analysis proceeds

#### Scenario: The kind is broken

- **WHEN** `intent_analysis.yaml` cannot be rendered
- **THEN** the analyst's prompt is `<rubric>` + `<plan_protocol>` composed
  directly and the analysis proceeds
