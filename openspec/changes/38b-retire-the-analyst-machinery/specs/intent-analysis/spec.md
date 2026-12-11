# intent-analysis delta (38b)

## REMOVED Requirements

### Requirement: A router bypasses analysis for trivial work

**Reason**: no analysis runs, trivial or not (38b: the pre-run analyst left the one engine; intent analysis returns inside the session as a skill).

**Migration**: none — the router never changed a run since 28.

### Requirement: The intent agent writes a typed contract

**Reason**: the analyst, its packet, its decision call and its contract parsing were deleted (38b).

**Migration**: rows already in Timelines replay with their payloads; the contract keeps the payload until 38c.

### Requirement: Complexity sets the step budget

**Reason**: no contract, no complexity. A run's budget is the engine's default (33: the model may ask for more).

**Migration**: none.

### Requirement: Analysis injects as a prompt section and gates approach

**Reason**: the `task_analysis` input and the plan instructions are gone from the wrapper; the wrapper supplies the two inputs as empty so a kind that still lists them renders; the kind migration removes the shipped lines once.

**Migration**: a kind that still lists `task_analysis: $task_analysis` renders no section.

### Requirement: Resources are discovered semantically

**Reason**: the analyst's packet was the only reader of the resource index's semantic hits. The index and its feed stay for the session skill that will read them.

**Migration**: none.

### Requirement: Analysis is observable and non-fatal

**Reason**: no analysis, no trail. The `analysis_*` kinds stay in the contract for durable replay of old rows until 38c.

**Migration**: old rows replay; nothing new is written.

### Requirement: Intent analysis precedes root runs

**Reason**: 38b. A root run starts on its first model call; the model picks its own ward, plan and tools (28/30).

**Migration**: none.

### Requirement: Token limits derive from the selected model

**Reason**: the analyst's limits went with the analyst.

**Migration**: none.

### Requirement: Substantive first research requests receive analysis

**Reason**: 38b — no first request is analyzed; a research session's purpose is its original goal.

**Migration**: sessions keep their original goal; the analysis field of their state stays as recorded.
