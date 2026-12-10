# 32 — the meter (F2, FreeHand style)

## Why
The model cannot see how big its own context is, what it has spent, or how long it has run. Without that it cannot decide to stop searching, write to disk instead of printing, or judge "a few more turns" (33).

## What
- After every step the engine appends one request-only line to what the model sees next: `[step k of N · context ≈ T tokens · O out · elapsed]` — never a transcript row, never an event.
- Context = the engine's own estimate of the request it just built (bytes/3, the input guard's measure); out = the run's completion tokens so far; elapsed since the run's start.
- Told on every step; 33's checkpoint will be told through the same line (not built yet).

## Not in this change
Dollars (needs pricing in the catalog); compaction.
