# 29 — Quick Chat: the final round always answers

## Why

The owner's Quick Chat send *"I am in naughty mood"* (2026-12-09 22:10,
`default` session, zai/glm-5.3) made six tool rounds, then on the seventh
call — the final round, where the chat offers no tools so the model must
answer — the model **called `bash` anyway**. The loop's guard said
"unreachable" and returned `chat: tool rounds exhausted`: six rounds of
the person's rows were already on the Timeline, the UI showed the error,
nothing answered. Nothing in the store records the failure (the store
only logged a ghost run closed). The guard is reachable with any model
that keeps a tool-call pattern going after six rounds in a row — which is
exactly the model the hand build ships with.

## What

- **The final round carries a note** (`Tool rounds for this message are
  used up: no tool can run now. Answer the person from what you have, in
  text.`) — in the request only, never a transcript row.
- **A tool call on the final round is neither executed nor stored** (an
  intent row without a result would break replay's call/result pairing).
  The model is told once more; its next text is the answer.
- **Still a tool call after the note → the spent answer**: an honest
  assistant row (`I used up this message's tool rounds without reaching
  an answer. Send another message and I will continue from what I found.`),
  or the text that rides with the call. The send never fails there.
- Everything before the final round is unchanged (the cap stays 6; a
  provider failure keeps its typed failure and its committed rows).

## Not in this change

A different round cap; compaction or a context policy for chat (the
hand build has none — its sessions replay everything); the model's
tendency to spend six rounds on a chat question; the eino engine's own
run loop.

## Impact

- `daemon/chat/chat.go` (both builds share it): the final round.
- Spec: `simple-chat` — "Sending exchanges one bounded completion with
  basic tools" (the bounded-rounds scenario rewritten; two scenarios added).
