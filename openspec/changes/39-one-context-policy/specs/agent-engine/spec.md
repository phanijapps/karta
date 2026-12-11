# agent-engine delta (39)

Supersedes 37's "the input guard SHALL be the default policy": the default is the guard plus the clearing below, on both planes.

## ADDED Requirements

### Requirement: Context is cleared when junk fills it

Before every model request — the step's, the budget checkpoint's and the final answer's — the engine SHALL apply the one context policy: when the request's estimate reaches half the model's input limit, the OLDEST tool results SHALL be cleared (their bodies replaced by a stub that names the size that was there) until the estimate is under 30% of the limit; the newest four tool results SHALL stay, and so shall every tool result the model has not read yet (those after its last message); the persona, the person's words and the model's own messages SHALL never be cleared. A stub SHALL never be cleared again — in a resumed session's earlier rows as much as in the run's own — and a tool result that would not shrink by its stub SHALL be left intact. The input guard SHALL see the cleared request. Every clearing SHALL emit `compaction_triggered` with the strategy, the estimates before and after. The stored rows SHALL keep their full text — the clearing is the model's, not the person's. A model with no known limit SHALL clear nothing.

#### Scenario: A run goes on where it used to fail
- **WHEN** a run's tool results grow until a request would exceed the model's input limit
- **THEN** the oldest tool results in that request are stubs, the newest are intact, a `compaction_triggered` event names the clearing, and the run continues

#### Scenario: A resumed session
- **WHEN** a run starts in a session whose earlier rows already hold more tool results than the newest four, and the run's own results add more
- **THEN** each request clears only the results not yet stubs, one event per request that cleared, none repeated

#### Scenario: The record keeps every byte
- **WHEN** a request was cleared
- **THEN** the stored tool rows still carry their full output

#### Scenario: Nothing to clear
- **WHEN** a request is under half the limit, or holds no read tool result older than the newest four
- **THEN** nothing is cleared and no event is emitted
