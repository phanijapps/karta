# 32 — design

## D1 — One line, after every step, request-only
In the goal loop (`engines/einohand/goal_driver.go`), from the second step on, the request's last message gets a copy with the meter appended: `[step k of N · context ≈ T tokens · O out so far · E]` — the step just finished out of the run's budget, the context estimate of the request about to be sent (messages + tool definition, bytes/3 — the input guard's own measure without its headroom), the run's completion tokens so far (the usage the rows already persist), the elapsed time since the run began, rounded to seconds. The first request carries none. Nothing is stored and nothing is emitted: the live transcript stays what the model wrote and the tools returned.

## D2 — Appended to the last message, not a message of its own
Every provider takes it: a suffix on the tool result the model is about to read (or on a steering line when that is last). A separate trailing system or user message would either be refused by some providers or read as a new instruction.

## D3 — The engine only
Quick Chat's rounds are the chat plane's (`daemon/chat`); the meter comes to them if the owner wants it there. 33's checkpoint will be told through the same line — not built yet.

## D4 — Dollars later
Tokens and time now; dollars when the catalog carries pricing.
