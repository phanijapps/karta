# Proposal

## Why

The owner switched Karta to einohand (23) and used it: a Quick Chat on the
desktop still called the typed memory and knowledge tools. That is correct
behaviour and the wrong product. **Quick Chat never asks the engine** — it
runs the lean chat exchange (`daemon/chat`) with the chat plane's own
tools, on every build. So the engine switch changed nothing on the surface
the owner uses all day; einohand was invisible in daily use. A switch that
switches only the rarely used surface is not a switch.

The owner's rule: when the engine changes, it matters everywhere.

## What Changes

Under the einohand build, **Quick Chat gets einohand's one tool.** The chat
exchange offers the model exactly one definition, `bash`, and every
capability it used to offer as a typed tool — remember, recall, revise,
history, the knowledge tools — is reached as a `karta …` command executed
under its inner name: the same parser, the same verb table, the same
hooks as research runs. Chat's steps read "Called bash", like research's.
Under the eino build nothing changes.

- **einohand's command surface becomes a tool any plane can mount**:
  `einohand.NewCommandTool(…)` returns a `domain.Tool` named `bash`
  (FreeHand's schema) whose `Exec` parses the command and dispatches to a
  capability provider under the inner name, through the hook runner. A
  plain shell command is refused `ward_required` (the ward shell is 20).
- **The kernel's result names what ran**: `domain.Result.ExecutedAs` — the
  capability a facade tool dispatched to, empty for a direct call. The
  chat exchange records it on the tool row and the tool event, so the
  transcript shows `memory_remember`, not `bash`, for an executed verb —
  the same split research already makes.
- **The composition root wires it by build**: under `einohand` the chat
  plane's extra tools become `[command tool]` over the guarded typed set it
  computes today (the ward and memory guards still apply, as inner tools);
  under `eino` the chat plane is untouched.

**Not in this change.** The command text on the step card and the
verb mapping for a `bash` step (25, a contract field; the Work tab shows
"Called bash" with raw JSON, and typed tools' recall-hits card is not
drawn for a `bash` step — known); the ward shell, skills, MCP in chat
(20; the chat tool's description advertises none of them); the context view (21);
threads (22). Chat keeps its lean single-turn shape — it does not run the
engine's loop; only its tool surface changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `einohand-engine`: under the einohand build the chat exchange offers the
  one tool and executes `karta …` verbs under inner names; a tool row and
  event record the inner name.
- `chat-modes`: the chat session's tool surface follows the build's engine
  — typed tools on eino, the one command tool on einohand.

## Impact

**Code.** `zh/domain/tool.go` (one field); `daemon/chat/chat.go` (the
row/event name); `engines/einohand/command_tool.go` (new, exported);
`daemon/boot/chatplane.go` + `boot.go` (the kit hook); `engine_einohand.go`
(sets it). Tests on all four; a conformance scenario `chat.one-schema-run`
(DaemonOnly, like the research one).

**Specs.** Two capabilities modified.

**Docs.** `daemon/chat/AGENTS.md`, `daemon/boot/AGENTS.md`,
`engines/einohand/AGENTS.md`; the root map's einohand line.

**Contract.** None.

## Decisions — taken

The owner's words settle the intent ("when you change the engine it
matters everywhere"); the shape follows the code: chat keeps its lean
exchange and changes only its tools. The cost is one the research path
already pays — a model that does not know the verbs may spend a call on
`karta help` before remembering something.
