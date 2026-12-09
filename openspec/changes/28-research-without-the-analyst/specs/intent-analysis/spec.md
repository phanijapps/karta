# intent-analysis

## MODIFIED Requirements

### Requirement: Intent analysis precedes root runs

*(from add-intent-analysis — the analysis flow itself is reworked;
the pre-execution position, root-only scope, and non-fatal
degradation are unchanged.)*

The daemon SHALL analyze the goal before root research runs: a
deterministic router bypasses trivial goals, and otherwise ONE
packet-driven decision call classifies the goal (intent, complexity,
approach, ward recommendation, recommended skills/agents/MCPs) with
bounded latency. Under the einohand build the pre-run analysis SHALL be
bypassed — a typed `analysis_bypassed` event names why (the model picks
its own ward, plan and tools) — and the run's step budget SHALL be the
engine's default, supplied to the prompt as the `budget` input. Analysis NEVER blocks or fails the run — degradation
is typed and carries its reason.

#### Scenario: The packet is host-authoritative and memory-ranked

- **WHEN** the analyzer builds its context
- **THEN** the prompt carries a catalog packet built from the live
  registry/index (skills, agents, MCPs, wards with names and
  descriptions), ordered by alaya memory recall and truncated per
  kind, with the user request embedded as escaped untrusted data

#### Scenario: Correction feedback, not blind retries

- **WHEN** the decision fails parsing or names resources absent from
  the packet
- **THEN** the retry prompt states the failure code and the fix and
  the analyzer re-asks (at most three attempts inside a 45-second
  deadline) before degrading typed

#### Scenario: Provider-aware completion parameters

- **WHEN** the analysis model is a z.ai glm-5.3* model
- **THEN** the completion request carries `reasoning_effort: low`
  (analysis is a classification, not a reasoning task) and other
  providers are unaffected

#### Scenario: Trivial goals still bypass

- **WHEN** the goal is conversational traffic (router bypass)
- **THEN** no analysis call runs and the event carries the bypass
  reason (unchanged)

#### Scenario: The hand build starts without the analyst

- **WHEN** a root research run starts on the einohand build
- **THEN** no decision call is made, the Timeline carries
  `analysis_bypassed` naming the hand build, the step budget is the
  engine's default, and the prompt's `budget` input states it
