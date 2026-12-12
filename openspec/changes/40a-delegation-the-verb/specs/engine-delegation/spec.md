# engine-delegation delta (40a)

Delegation on the one engine. The eino engine's delegation (task tools on the ADK spine) was removed by 30; these requirements are its replacement.

## ADDED Requirements

### Requirement: Delegation is a verb family on the seam
A research run whose depth grant allows it (the config `delegation.max_depth` above 0) SHALL be offered `karta delegate run --agent NAME -- TASK`, `karta delegate wait ID [--timeout SECONDS]`, `karta delegate status ID` and `karta delegate cancel ID` as capabilities on the seam — hooks under their inner names, an agent's tool allowlist applied to them — and no other run (a child, a chat send, a run under a zero cap) SHALL be. What the model can get wrong SHALL come back as a typed refusal naming the agents it may delegate to or the verb's shape; nothing SHALL start on a refusal. A run that may delegate SHALL be told so in its prompt, and `karta help delegate` SHALL list the agents it may delegate to.

#### Scenario: Delegate and fold back
- **WHEN** a root runs `karta delegate run --agent NAME -- TASK` for a described, non-system agent, then `karta delegate wait ID`
- **THEN** the first returns the child's id and the second the child's final answer, both as tool rows under `delegate_run` and `delegate_wait`

#### Scenario: Unknown or undescribed target
- **WHEN** the model names an agent that is not configured, or one without a description
- **THEN** the call is refused `not_offered`, naming the agents the run may delegate to, and no child starts

#### Scenario: A run that may not delegate
- **WHEN** a child, a chat send, or a root under `delegation.max_depth` 0 runs `karta delegate run …`
- **THEN** the call is refused `not_available`, `karta help` lists no delegate verb, and no child starts

### Requirement: A child is a separate execution in the parent's session
A delegated child SHALL be recorded as an execution of the parent's session — `parent_id` the parent's execution, the agent it ran under, its task — and run on the engine's loop with its own context: its agent's body and the task, never the parent's rows; the same meter and context policy; a bounded step budget with no checkpoint; the parent's resolved model; its agent's tool allowlist intersected with the parent's inventory; and no delegate verb. The parent's own requests SHALL never carry the child's rows — in this run or in a later one — only what `wait` returned.

#### Scenario: Tied to the parent
- **WHEN** a child has run
- **THEN** the session holds one child execution whose `parent_id` is the root's execution, with the agent and the task, and the child's messages and events carry the child's execution id

#### Scenario: Isolated both ways
- **WHEN** the child's requests and the parent's requests are read
- **THEN** every child request carries the agent's body and the task and none of the parent's goal or tool rows, and no parent request carries a child row other than a `wait` result

### Requirement: The parent's lifetime is the child's
A child SHALL run while the parent goes on; a `wait` that times out or whose call ends SHALL leave it running. Cancelling or ending the parent SHALL close admission, cancel the children still running, and join them before the parent's terminal frame; `cancel` SHALL be idempotent and scoped to the caller's own children. At most `delegation.max_parallel_children` children of one root SHALL run at once; a further launch SHALL be refused as busy. A daemon restart SHALL mark an unfinished child `interrupted`; it is never rerun.

#### Scenario: Cancel propagates
- **WHEN** the parent's run is cancelled while a child is running
- **THEN** the child ends cancelled, its completion precedes the parent's terminal frame, and no execution is left running

#### Scenario: A wait times out
- **WHEN** `karta delegate wait ID --timeout 1` ends before the child does
- **THEN** the result says the child is still running, and the child keeps running

### Requirement: Delegation is on the Timeline
A launch SHALL emit `delegation_started` and the child's end `delegation_completed` under the parent, each carrying the child's execution id, the agent, the task, the call's id and (on completion) the status, usage and duration. The child's frames SHALL be attributed to the child's execution and agent and nested under the `delegation_started` event, and the parent's stream SHALL carry them.

#### Scenario: The record of one delegation
- **WHEN** a child has run
- **THEN** the session's events hold one `delegation_started` and one `delegation_completed` naming the child, between which the child's frames carry the child's execution id, its agent and the started event as their parent
