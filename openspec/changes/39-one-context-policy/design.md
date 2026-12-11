# 39 — design

## D1 — Junk is a tool result
FreeHand's rule — the context is the scarce resource — names what fills it: intermediate data. In this harness that is the tool rows. A tool result is consumed once; after that it is re-read and re-paid for on every later step. So the policy clears tool results and nothing else.

## D2 — Clear, do not summarise
A summary costs a model call and can lose the one number the run needed; a stub loses nothing the model cannot regain — its own narration says what it found, and a command can be run again. The stub names the size that was there: `[cleared: a tool result of N bytes — the context was filling; the assistant's messages around it say what it found, and the command can be run again]`.

## D3 — When and how much
The estimate is the guard's (bytes over three, plus headroom), per message by content length. Threshold 50% of the input limit — well before the guard's refusal at 100%; target 30%; the newest four results stay (the working set). Oldest first. A model with no known limit clears nothing (the guard refuses nothing either). Variables, not config: tune by measurement before exposing a knob.

## D4 — One policy, two adapters
`compaction.Clearing.Plan(limit, []Message) (indexes, before, after)` is the whole decision. The engine maps its `schema.Message`s to sizes and stubs the planned ones before `checkRequest`; the meter line that follows reflects the cleared size. The chat service maps its messages the same way through `chat.ClearingPolicy()`; boot wires the kit's budget into it (`wireChatContextPolicy`), read per send. Each plane emits `compaction_triggered` its own way — the engine through `emitEvent` (the durable row's payload and the stream's event carry the stats), the chat through its durable-first publish.

## D5 — The record stays
Nothing is rewritten in the store. The transcript the person sees keeps every byte; a refreshed or replayed view shows the full tool output; only the model's request carries stubs. A later change may choose to clear the record too (a flag); this one does not.
