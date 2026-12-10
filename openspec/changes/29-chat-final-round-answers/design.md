# 29 — design

## D1 — The note is request-only, and arrives once

On the final round (`round >= MaxToolRounds`, the retry included) the
request is `withNote(slices.Clone(messages))`: the note is the leading
system message's last lines (or a leading system message when the
request has none) — the shape every call already has, so no provider
assumption (round 1). The transcript is untouched (a stored system row
would replay into every later send and would show in the UI). The note
is product voice to the model — the person never reads it.

## D2 — A final-round tool call is dropped, not executed

With no tool offered there is nothing legitimate to run; storing the
intent would leave an assistant tool-call row whose call has no result
row, and the next send's replay would carry a dangling call to the
provider. So the call is neither executed nor appended: the loop notes
`told` and asks once more.

## D3 — One retry, then the honest close

The retry's request alone carries the dropped call: the assistant
message as the model wrote it, then one `tool` message per call
(`noToolNow`) — a well-formed pair, so the model reads its own call
refused instead of repeating it against an identical request (round 1).
After the note: text without a call is the answer (the normal path). A
response that still carries a call — whatever its finish reason — ends
the exchange with its text if it has any, else `roundsSpentAnswer`: an
assistant row with the usage of every call behind it, so the UI shows a
close where the error used to be, and the transcript stays
call/result-paired. Two completions at most are added to a send.

## D4 — No `fail` after rows exist on the final round

`fail` is for provider failures before an answer exists (its rows stay,
the send reports the typed failure — unchanged, and still tested on the
final round). On the final round the rows are already the person's and
the only remaining job is to end with words; the dead guard is removed
and the loop is terminal (every final-round path returns through
`answerRow` or `fail`).

## D5 — Both builds

`daemon/chat` is shared: eino's Quick Chat gets the same final round.

## Known limit

Over the streamed path the deltas of a dropped final-round call (its
reasoning, a preamble) were already streamed to the client before the
response was assembled; they are volatile, and the durable row — the
answer — is what a reload shows. Not reconciled here.
