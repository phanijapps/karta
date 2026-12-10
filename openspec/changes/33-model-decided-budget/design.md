# 33 — design

## D1 — The checkpoint
At the step bound (`step > maxSteps`) and under the ceiling, the engine makes one tool-free request — a counted model call, guarded like any other — the normal request plus the meter and `checkpointInstruction` — asking for exactly one JSON object: `{"decision":"finish"}` or `{"decision":"continue","additional_iterations":N,"reason":"…"}` (N ≤ 16). A well-formed continue grants `min(N, ceiling − maxSteps)` steps and the loop goes on; anything else (finish, a malformed reply, N out of range, a model error) ends the run with the final answer. The checkpoint is a model call, not a budget step.

## D2 — The final answer
`finishNow`: a tool-free request with the meter and `finishInstruction`; its reply is the assistant row that ends the run (`run completed`). A model error there is `run stopped: no answer at the step bound` (failed). A run never ends at the bound without words.

## D3 — The ceiling
`budgetCeiling` = 96 steps per run (a var for tests). At the ceiling the model is not asked; the final answer comes at once. A grant past it is cut to it.

## D4 — The person's grant
`Engine.ExtendSteps(sessionID, additional)` (1–200) queues a grant the loop drains before it judges the bound — no checkpoint at that bound. It is the Continue endpoint's seam (`daemon/server` `SetEngineExtender`), forwarded by the intent wrapper through the optional `domain.StepExtender`; with no live run, `ErrNoLiveRun` → 409; at the ceiling, an error. Returns the amount actually granted (the contract's "iterations actually granted"), cut to the ceiling's room once queued grants are counted; a grant that arrives after the run's last step is named on the Timeline as unused. A veto is a steer: the person's text reaches the model as a user line before the next call — and the closing requests are such a turn.

## D5 — Observable, in the existing contract
Every decision is an `agent_step` text on the Timeline (`budget: the model asked for 8 more steps: … — granted 8 (40 of 96)`, `budget: the person granted 3 more steps (5 of 96)`, `budget: the model did not ask for more steps — answering now`, `budget: the ceiling (96) is reached — answering now`). A typed event (a contract change and a UI chip) is a follow-up if the owner wants one.

## D6 — The meter rides along
Both the checkpoint and the final answer carry the meter line (32) under the budget they know.
