# agent-engine delta (30)

## ADDED Requirements

### Requirement: Runs stream durable-first timeline events, one engine

Every run step SHALL emit timeline events (agent steps, tool calls, session lifecycle) for the run's session, in order, each ATTEMPTED durable-first: the durable row is written before the live notification, and a failed write does not suppress the live event (the engine's recorded posture, pinned by its characterization tests and owned by the follow-up backend-engine-run-ownership). Every event — durable row and live frame alike — SHALL carry the acting agent ("root" or the sub-agent's name) and the execution it belongs to, so a replayed timeline is as attributed as the live one.

#### Scenario: Event order matches execution

- **WHEN** a run completes with a tool round
- **THEN** durable replay yields the lifecycle, step, and tool events in execution order

#### Scenario: Legacy rows are attributed through their execution

- **WHEN** the stream replays a row persisted before agents rode the payload
- **THEN** its agent comes from the execution it belongs to (root or the delegated agent)

### Requirement: Over-budget requests stop before dispatch, no summary pass
The engine SHALL preflight the final assembled model request against an estimated input budget for the selected model, accounting for output reserve and offered tool schemas. When it does not fit, the engine SHALL record an attributed budget failure without sending the request or rerunning tools. No summarizer preflight exists on the one engine (it returns with the compaction seam, 37).

#### Scenario: Late input pushes a compacted request over budget
- **WHEN** the message estimate fits but final tools or instructions push the assembled request over its estimated input budget
- **THEN** the provider is not called and the Timeline failure names the model, estimated size, and limit without logging request content

#### Scenario: Provider rejects a request that passed the estimate
- **WHEN** a request passes preflight and the provider returns a generic HTTP 400
- **THEN** the provider failure remains distinct from a local budget failure and no tools or model call are automatically retried by this guard

### Requirement: The engine loop is bounded, tool-calling, and analysis-free
The engine SHALL drive a tool-calling chat loop over the run's history window, bounded by a maximum number of steps per run. The loop is the engine's own (einohand): ONE `bash` tool, a final answer is a completion without tool calls, and the step bound is the run's budget. Tools SHALL execute through the tool-provider seam only (a plain command and a `karta …` line both dispatch on the capability plane, inside the engine); the engine SHALL persist a tool-call intent before execution and a tool result row after, emitting `tool_call` events. The loop terminates on a final assistant answer, the step bound, or cancellation. ROOT runs carry no pre-executed intent analysis (30 — the analyst never runs; 38 retires its machinery): a run's step budget is the engine's default, told to the model. The conformance suite SHALL accept the engine without analysis.

#### Scenario: A run uses a tool
- **WHEN** the model requests a tool during a run
- **THEN** intent and result rows are persisted, a tool_call event is emitted, and the loop continues to a final answer

#### Scenario: The step bound stops runaway loops
- **WHEN** a run exceeds the maximum steps
- **THEN** it terminates with a recorded outcome rather than looping forever

#### Scenario: No analysis, the default budget
- **WHEN** a root run starts
- **THEN** no analysis call is made, the Timeline carries `analysis_bypassed` naming why, and the run's budget is the engine's default step count

## MODIFIED Requirements

### Requirement: Assistant rows persist per-step usage

The engine SHALL write each completion's prompt and completion token usage on the assistant row it produces, for every run, so a run's cost is attributable per step — not only per execution.

#### Scenario: A run's cost is readable per step
- **WHEN** a root run completes three model steps
- **THEN** each assistant row carries that step's prompt and completion tokens, and their sum equals the execution's totals

## REMOVED Requirements

### Requirement: Runs stream durable-first timeline events

### Requirement: Over-budget requests stop before dispatch

### Requirement: The engine loop is bounded and tool-calling

### Requirement: Delegation executes as child runs

### Requirement: Runs execute on the ADK spine behind the engine seam

### Requirement: The first tool-free answer can be nudged once

### Requirement: The model context is budgeted

### Requirement: One reclaim pass precedes the send guard

### Requirement: A reclaim result is adopted only when complete and fitting

### Requirement: Agents can reread approved session messages by ID

### Requirement: Compaction retains references to approved prior messages

### Requirement: A summary's literals are checked before adoption

### Requirement: A follow-up turn keeps approved history within budget

### Requirement: Evidence review binds the actual goal and authorized sources

### Requirement: Local overflow is typed and terminal for the request

### Requirement: The user can retry synthesis without repeating research

**Reason**: the loop, the events and the over-budget requirements are replaced (ADDED above) for the one engine — a MODIFIED block may not drop a scenario (the delegated child's attribution, the summarizer's own preflight, the analysis budget); the others each described the retired eino engine (ADK spine, delegation as child runs, the nudge, in-run compaction and the reclaim pass, approved-source rereads, evidence review, synthesis retry). Delegation returns with the agents work (F7), a context policy with the compaction seam (37); until then the product does not do them.

