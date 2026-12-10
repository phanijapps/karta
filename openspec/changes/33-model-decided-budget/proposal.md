# 33 — the model decides whether to continue (F1 + F8)

## Why
The LMND run wrote its evidence file at step 31 and died at the bound one step before the answer (`run stopped: step bound reached`). Long-running sessions need the model to judge "finish, or a few more turns" — with a ceiling.

## What
- At the bound the engine runs a **checkpoint**: a tool-free turn whose answer is structured — `finish`, or `continue` with `additional_iterations` (≤ 16) and a reason. Finish → one tool-free step → the answer. Continue → the run goes on.
- Auto-granted under a ceiling (96 steps per run or the cost cap, whichever first); never blocks on a person. Each request is a Timeline event (contract change, typed) so the person can veto by steering; each checkpoint costs a turn; a malformed answer counts as finish.
- The person's `POST /api/sessions/{id}/continue` grant is consumed by the hand driver too (today it is ignored there).
- Closing reserve: a run at the ceiling always ends with words.

## Depends on
32-the-meter (the checkpoint's request carries the meter).
