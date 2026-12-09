# Design

## Context (read at `main` `f7983ec`)

- Quick Chat runs the lean exchange in `daemon/chat/chat.go`: its tool
  loop calls `domain.Execute(ctx, toolProv, name, args)` for each model
  tool call and records a tool row with `ToolName: call.Function.Name`
  — the WIRE name — plus a `tool_call` event of the same name.
- The chat plane's tools come from `wireChatToolPlane`
  (`daemon/boot/chatplane.go`): `SetExtraToolsForModel` computes the
  typed set from the chat capabilities, wrapped in the ward and memory
  guards — the right capabilities, offered as typed tools.
- Chat fills its own roster marker from the tools it offers
  (`chat.go:220`), so a one-tool plane lists `bash` with no change.
- einohand's parser, verb table and dispatch (`karta_command.go`,
  `capability_dispatch.go`) are methods on `*Engine` and were reachable
  only through `RunGoal`; its seam is name-keyed (19).

## Goals / Non-Goals

**Goals.** Under the einohand build Quick Chat offers exactly one tool
and reaches the same guarded capabilities as `karta …` verbs under inner
names; the transcript records what ran; under eino nothing changes; both
builds measured.

**Non-Goals.** Running the engine's loop for chat (chat keeps its lean
exchange — only its tool surface changes); the command text on a step
card (25: a contract field); wards, skills, MCP in chat (20); the facade's
description advertising research's verbs — chat passes its own (it names
the memory verbs and says a shell command cannot run yet).

## Decisions

### D1. A facade tool, not a second engine path for chat

`einohand.NewCommandTool(CommandToolOptions{Tools, Hooks, Store, Bus,
SessionID, Description})` returns a `domain.Tool` named `bash` whose `Exec` runs the
engine's own parse → dispatch path against the plane's provider. The
chat loop needs no new concept: it executes a tool by name like any
other. The facade reports the capability it dispatched to on
`domain.Result.ExecutedAs` (one field, `json:"-"`), and the chat exchange
records it on the tool row and the event — the same wire/inner split
research makes (19).

*Alternative:* route chat through `RunGoal`. *Rejected:* chat would
inherit the engine's loop, events and per-run overhead — a different
product; the owner asked for the tool surface, and chat's shape stays.
*Alternative:* teach the chat service about verbs. *Rejected:* a second
copy of the parser and the verb table.

### D2. Refusals are text, failures are errors

A refusal (`not_offered`, `ward_required`, `invalid_input`,
`not_available`) comes back as the `[code] text` the model reads, with
no error, so the chat exchange shows it as-is; a real failure of the
inner tool is an error (`error: …`), named. Hooks see the inner name;
hook decisions are durable-first on the chat's session (the engine's
`emitEvent` with no run channel); they carry no execution id — the
chat's root execution is per send and `extraToolsForModel` does not
receive it — a known limit (the session attribution is right; the
execution grouping differs from the chat's own rows). The replay's
wire-name map is last-writer-wins on a duplicate call id: benign under
one build per binary, where every facade call is `bash` and a typed
call's wire name equals its row name.

### D3. Wired by the build, through the kit

`engineKit.chatTools(typed []domain.Tool, sessionID string) []domain.Tool`
— nil on eino (the typed set stands), set by `engine_einohand.go` to
`[NewCommandTool(…)]` over the guarded set the chat plane computed. The
chat plane's guards still apply, as inner tools.

## Risks / Trade-offs

1. **One extra call when the model does not know the verbs** — the
   same cost research pays; `karta help` is one round.
2. **The Work tab shows the step as "Called bash"** with the raw JSON
   arguments, and the recall-hits card typed `memory_recall` steps had
   (`steps.ts`, `WorkSteps.svelte` key on the typed name) is not drawn
   for a `bash` step — for research as for chat on the hand build; the
   command on the card and the card's verb mapping are 25.
3. **The chat transcript's tool row for `karta help`** is `bash` (help is
   the tool's own answer), while an executed verb's row is the inner name
   — the same split as research; the replayed tool message answers each
   call under the call's own name, so the provider's pair never
   mismatches (round 2).
4. **A lost durable write in the facade is logged, not failed on** — chat
   has no run to fail; the chat service's own writes are equally quiet.

## Migration Plan

None: the default build is unchanged; the hand build changes chat's
tool surface on its next build.

## Open Questions

None.
