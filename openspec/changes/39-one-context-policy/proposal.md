# 39 — one context policy: cleared when junk fills it

## Why
37 put the seam in; no policy followed. Both planes replay everything: a goal run fails on the input guard once a request exceeds the model's budget (the LMND run on main died at the bound one step after writing its evidence; the wiki run climbed to 101k prompt tokens), and Quick Chat has not even the guard — the provider refuses when the window is full. The owner's direction: one context policy for both planes, and when the context fills with junk it is cleared.

## What
- **What junk is:** a tool result — a shell dump, a file, an MCP answer. The model has read it; its own messages around it say what it found; re-reading it costs on every later step. The persona, the person's words and the model's own are never junk.
- **The policy** (`compaction.Clearing`, the default behind the seam as `compaction.One` — the guard's refusal plus the clearing): when a request's estimate reaches half the model's input limit, the OLDEST tool results are cleared — their bodies replaced by a short stub — until the estimate is under 30% of the limit; the newest four stay. No model call: arithmetic over sizes. The numbers are variables, to be tuned by measurement.
- **Both planes, the same code:** the engine clears each composed request before the input guard sees it (the loop's, the checkpoint's, the final answer's); Quick Chat clears its request before the send, its ceiling from the same budget chain (unknown: nothing cleared). Every clearing is `compaction_triggered` on the Timeline with the structured stats.
- **The person's record is untouched:** the clearing is the model's — request-only; the stored rows keep every byte.

## Depends on
37-compaction-seam, 32-the-meter (the estimate is the guard's arithmetic).
