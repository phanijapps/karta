# 39 — design

## D1 — Junk is a tool result
FreeHand's rule — the context is the scarce resource — names what fills it: intermediate data. In this harness that is the tool rows. A tool result is consumed once; after that it is re-read and re-paid for on every later step. So the policy clears tool results and nothing else.

## D2 — Clear, do not summarise
A summary costs a model call and can lose the one number the run needed; a stub loses nothing the model cannot regain — its own narration says what it found, and a command can be run again. The stub names the size that was there: `[cleared: a tool result of N bytes — the context was filling; the assistant's messages around it say what it found, and the command can be run again]`.

## D3 — When and how much
The estimate is the guard's (bytes over three, plus headroom), per message as the guard measures it — the serialized message, the offered tool definitions as overhead, and a cleared row's size measured the same way. Threshold 50% of the input limit — well before the guard's refusal at 100%; target 30%; the newest four results stay (the working set). Oldest first. A model with no known limit clears nothing (the guard refuses nothing either). Variables, not config: tune by measurement before exposing a knob.

## D4 — One policy, two adapters
`compaction.Clearing.Plan(limit, []Message) (indexes, before, after)` is the whole decision, and both planes ask the one registry 37 installed (`contextPolicies` — `compaction.freehand_models` honored; a model mapped to the bare guard clears nothing; a nil registry is `One`). The engine maps its `schema.Message`s to sizes and stubs the planned ones before `checkRequest`; the meter line that follows reflects the cleared size. The chat service maps its messages the same way through `chat.ClearingPolicy(policyFor)`; boot wires the kit's budget into it (`wireChatContextPolicy`), read per send, and asks it before every round of a send — a round's own result is measured before the next request. Both measure as the guard does (the serialized message; the offered tool definitions as fixed overhead; a cleared row's size — `Message.StubBytes` — measured the same way, so a short result whose stub would be bigger is left), so the policy's estimate and the guard's agree. The engine builds the session's history into messages once per run (`historyMessages`), so a stub written into a history row sticks for the run as well. A stub sticks: the adapters mark a stubbed row `Cleared` and the plan never clears it again (review round 1 — the engine's live messages are the run's own, and the chat's are the send's).

**Alternatives.** Clearing at the store (rewriting rows) — breaks replay and the promise that the record keeps every byte. A summary (37's `Compact(history)` hook) — a model call per clearing, and junk does not deserve one. Per-plane policies — the owner's rule is one policy; the adapters differ only in the message type.

## D5 — The record stays
Nothing is rewritten in the store. The transcript the person sees keeps every byte; a refreshed or replayed view shows the full tool output; only the model's request carries stubs. A later change may choose to clear the record too (a flag); this one does not.

## D6 — What this supersedes
37's delta made the input guard the default behind the seam and said a `Compact(history)` joins with the first policy that has one. 39 replaces the default with `One` — the guard's refusal plus the clearing — on both planes; the clearing is not a summary (D2). 37's record stands as history; at archive this design's D1–D5 describe the policy.
