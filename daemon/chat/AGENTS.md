# chat

The LEAN chat exchange (the session model, add-chat-modes): one
serialized send per CHAT-type session that appends the user message,
drives a bounded completion (with built-in tools) against the selected
provider model, persists every row (intent-before-execution), and
emits durable-first timeline events. RESEARCH sessions never run this
exchange — `SendIn`/`SendStreamIn` route them to the wired research
path (the engine pipeline; daemon wiring in cmd/zbotd/researchpath.go)
before the lean path begins. No agents here — the base exchange the
engine layer generalizes.

- Routing is SESSION-scoped: `SendIn`/`SendStreamIn` resolve the
  session row (`resolveSession` — the default quick chat is created on
  first use, unknown ids fail `ErrUnknownSession` → 404) and route by
  its immutable type. There is no mode field anywhere.
- Lean composition: the `quick_chat` prompt kind (`SetPromptComposer`,
  27) — ONE system message: the persona's sections as tags and the memory
  recall inside it as `<context>` (`sysprompt.RecallBody`; the type gates
  the pipeline, never the knowledge) and, on eino, `<roster>` (the
  exchange fills the marker with the chat plane's tools, 15) + the
  daemon-mounted EXTRA
  tool plane per exchange (`SetExtraTools` — quick chat's ward + MCP
  tools) + the `## Active Ward` section when the sticky host carries a
  ward (`SetActiveWard`).
- `Service.SendIn` is serialized per service (sendMu); no database
  transaction spans a provider call.
- `Completer` is the seam over the providers chat client (tests inject
  scripted completions). Tool rounds capped at 6; the final round offers
  no tools and carries a request-only note on the leading system
  message (29: a model that calls a tool anyway — whatever the finish
  reason — is told once more, its dropped call shown refused in the
  retry's request alone; the send ends with words — the model's, or
  `roundsSpentAnswer` — never `fail`; the call is neither executed nor
  stored, so replay's call/result pairs stay whole). `final_round.go`.
- Failure semantics: the user row and every committed intermediate row
  persist; no final-answer row on failure; the typed provider failure is
  returned alongside the persisted user row and cursor.
- `SyncIn` pages one session's transcript for clients (page cursor =
  last delivered seq, never the database tail).
- Imports store + providers + tools + eventbus + domain; never imports
  the server or any client code.

**The exchange's roster and its prompt agree (15).** The tool roster is
computed first (base provider + extra tools), then the persona is composed
and `domain.WithRoster` fills the composer's marker with a section naming
exactly the tools offered — the chat model is told what it has, no more.
14's gap (the persona promised `memory_remember`, the roster withheld it)
cannot recur: both come from the capability registry now.

## Facade tools name what ran (24)

A tool may be a facade for others — einohand's `bash` dispatches a
`karta …` command to one of the plane's capabilities. When a tool's
`Result.ExecutedAs` is set, the exchange records THAT name on the tool
row and the `tool_call` event, while the assistant's intent row keeps the
wire name the model called (`bash`). Under the einohand build the chat
plane's typed tools are replaced by that one tool (the guards still
apply, as inner tools); under eino nothing changes. The Quick Chat thread draws
bubbles; the Work tab shows the step — "Called bash" with the raw JSON
arguments — and typed tools' recall-hits card is not drawn for a `bash`
step (as for research on the hand build); the command on the card and its
verb mapping are change 25. A replayed tool message answers each call
under the call's own name (`windowToChatMessages`), so the provider's
pair never mismatches.
