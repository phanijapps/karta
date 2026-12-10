# agent-engine delta (30)

## ADDED Requirements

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

## REMOVED Requirements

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

**Reason**: the loop requirement is replaced (ADDED above) for the one engine — a MODIFIED block may not drop its analysis scenario; the others each described the retired eino engine (ADK spine, delegation as child runs, the nudge, in-run compaction and the reclaim pass, approved-source rereads, evidence review, synthesis retry). Delegation returns with the agents work (F7), a context policy with the compaction seam (37); until then the product does not do them.

