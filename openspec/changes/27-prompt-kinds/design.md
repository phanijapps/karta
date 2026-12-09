# Design

## D1 — The kind file

`config/prompts/kinds/<kind>.yaml` is a YAML list. Each item is one map with
exactly one key:

```yaml
# quick_chat.yaml
- role!: role.md          # must resolve: a missing file fails the exchange
- soul: soul.md
- os: os-linux.md
- method: method.md
- context: $recall        # the caller fills it; empty → no section
```

Key grammar: `[engine.]name[!]` — `name` is `[a-z][a-z0-9_-]*`; `engine` is
an engine name (`eino`, `einohand`); `!` = required. Value grammar: a
prompt file stem (letters, digits, `_`, `-`; the registry resolves
`config/prompts/<stem>.md`), `$input` (`[a-z][a-z0-9_]*`), or inline text
after `|` (literal, trimmed). A single word is always a file stem — a
value that is not a stem is a typed error, never text. A tag may render
once per engine: two engines may share a name, a bare key and a
namespaced one may not. `!` on an input is a parse error. The file is
read at each compose (three small files; a broken edit fails that one
exchange with the typed error — boot validates once at startup so a broken
install never starts).

*Alternative:* keep `config.yaml system_prompt:` and add per-surface lists
beside it. *Rejected:* two places for one thing; the struct's names are
already a special case of the array.

## D2 — Rendering

Sections in array order, each `<name>\n<body>\n</name>`, joined by one blank
line. Static body = the file's raw text trimmed (headings inside the file
are the owner's to keep or drop; the seeded files keep their `# Role` line
until the drafts land). Dynamic body = the input's text trimmed; empty →
the section is skipped. A section whose `engine.` prefix is not the running
engine is skipped without a word. `DynamicOnly` renders only the dynamic
sections — agent-named runs (the engine appends them to the agent's body).

The old builders lose their `## ` headings (the tag is the heading):
`Context`, `TaskAnalysis`, `Skills` return their bodies; `WardStep` is
new (the two "Ward step:" lines the wrapper wrote inline). The wrapper
checks the kind before the analysis call with every input empty and
`DynamicOnly` for agent-named runs, so an all-dynamic kind serves them.
Still appended outside the kind, as before: the research-continuation
text, the plan instructions and the retrieval hint.

## D3 — The inputs, and who supplies them

| Input | Supplied by | Supplied to |
|---|---|---|
| `recall` | the chat service (chat) / the wrapper (research) | both kinds |
| `task_analysis`, `ward_step`, `skills` | the wrapper | research |
| `roster` | the eino kit (returns `domain.ToolRosterMarker`; the engine or the chat exchange fills it) | research and quick_chat, `eino.roster` |
| `rubric`, `plan_protocol` | the analyst (its candidate chain renders the rubric; the plan protocol is the seeded file or the embedded paragraph) | intent_analysis |

A listed `$input` with no supplier is a typed error (fail closed); the
`engine.` prefix is how a kind names an input only one build supplies.

## D4 — The roster

`eino.roster: $roster` renders `<roster>` + the marker + `</roster>`; the
eino adapter (and the chat exchange) replaces the marker with the roster
it offers (unchanged). The hand build skips the section (namespaced).
`zh/domain.RosterNames` ends the roster section at `</roster>` as well as
at the next `## ` heading, so "advertised equals offered" stays exact.
Quick Chat lists the section too. Caveat for eino's ADK spine: it appends
the marker itself when a prompt lacks it, so deleting the line there
moves the roster to the end rather than removing it.

## D5 — The analyst

`intent_analysis.yaml` = `rubric: $rubric`, `plan_protocol: $plan_protocol`.
The analyst's candidate chain (inline body → the agent's prompt →
`intent-analysis` → the embedded default) is unchanged and supplies the
`rubric` input; the plan protocol input is the seeded file's text, the
embedded paragraph when the file is absent; a kind that cannot be
rendered degrades to the two tags composed directly (the analyst's
degrade-never-block rule). Compaction stays outside: its host rules are
non-editable by spec.

## D6 — Migration and seeds

Bootstrap seeds `kinds/{quick_chat,research,intent_analysis}.yaml` and
`prompts/intent-plan.md` write-once under `.prompt-kinds-seeded`. Before
writing, a non-default `system_prompt:` key is translated: role/soul/os/
tools/custom become the entries of both kinds in the retired order
(research gets `custom` too; chat does not; an unknown `os` mode is an
error; `tools` is `eino.tools`), then the method and the dynamic
entries; both translated kinds are parsed with the kind grammar before
anything is written; the generated kinds are parsed with the kind
so a selection that cannot translate fails bootstrap by name with no
file written and no marker left. The key is then ignored; boot
says so at every boot while it is non-default. `Default()` no longer
writes the key; an absent key is the shipped selection.
`Compose`, `Option`, `WithToolRoster` and `SystemPromptConfig`'s use are
removed (the struct stays only to read the key for the notice).

## D7 — Seeded arrays (the pruning, visible)

```yaml
# research.yaml (seeded)
- role!: role.md
- soul: soul.md
- os: os-linux.md            # written for the daemon's GOOS
- eino.tools: tools.md       # typed-era delegation guidance: eino only
- protocol: research-protocol.md
- method: method.md          # last of the static sections, as before
- context: $recall
- task_analysis: $task_analysis
- ward_step: $ward_step
- skills: $skills
- eino.roster: $roster
```

`quick_chat.yaml`: role!, soul, os, method, context, `eino.roster`. Under the hand build
the research prompt is role, soul, os, protocol, method and the dynamic
sections the wrapper fills — `tools.md` is gone from it, which is the
agreed pruning. Deleting a line is the whole edit — except on eino's ADK
spine, which appends the roster marker itself (D4).

## Risks

- **Chat's recall moves into the persona message.** One system message per
  request instead of two; providers that merge system messages see no
  change. Tests pin the old shape and are rewritten.
- **Tag-wrapped sections change the prompt text** for every model call.
  The headings-to-tags change is measured (bytes per kind) in ACCEPTANCE;
  the three-task live comparison is the owner's to run.
- **A listed input without a supplier fails closed** — right for the
  product, harsh for a home edited by hand; the error names the kind, the
  section and the input.
