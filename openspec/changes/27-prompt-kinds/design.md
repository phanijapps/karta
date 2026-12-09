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

Key grammar: `[engine.]name[!]` — `name` is `[a-z][a-z0-9_]*`; `engine` is
an engine name (`eino`, `einohand`); `!` = required. Value grammar: a
prompt file stem (letters, digits, `_`, `-`; the registry resolves
`config/prompts/<stem>.md`), `$input` (`[a-z][a-z0-9_]*`), or inline text
after `|` (literal, trimmed). A key may not repeat in a kind. The file is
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
new (the two "Ward step:" lines the wrapper wrote inline).

## D3 — The inputs, and who supplies them

| Input | Supplied by | Supplied to |
|---|---|---|
| `recall` | the chat service (chat) / the wrapper (research) | both kinds |
| `task_analysis`, `ward_step`, `skills` | the wrapper | research |
| `roster` | the eino kit (returns `domain.ToolRosterMarker`; the engine fills it at model time) | research, `eino.roster` |
| `rubric` | the analyst (its candidate chain renders it) | intent_analysis |

A listed `$input` with no supplier is a typed error (fail closed); the
`engine.` prefix is how a kind names an input only one build supplies.

## D4 — The roster

`eino.roster: $roster` renders `<tools>` + the marker + `</tools>`; the
eino adapter replaces the marker with the roster it offers (unchanged). The
hand build skips the section (namespaced). `zh/domain.RosterNames` ends the
roster section at `</tools>` as well as at the next `## ` heading, so
"advertised equals offered" stays exact.

## D5 — The analyst

`intent_analysis.yaml` = `rubric: $rubric`, `plan_protocol: intent-plan.md`.
The analyst's candidate chain (inline body → the agent's prompt →
`intent-analysis` → the embedded default) is unchanged and supplies the
`rubric` input; the plan protocol is read from the seeded file, the embedded
paragraph when the file is absent (the analyst's degrade-never-block rule).
Compaction stays outside: its host rules are non-editable by spec.

## D6 — Migration and seeds

Bootstrap seeds `kinds/{quick_chat,research,intent_analysis}.yaml` and
`prompts/intent-plan.md` write-once under `.prompt-kinds-seeded`. Before
writing, a non-default `system_prompt:` key is translated: role/soul/os/
tools/custom become the entries of both kinds in the old order (research
gets `custom` too; chat does not), the method and the dynamic entries
follow. The key is then ignored; boot says so once when it is non-default.
`Compose`, `Option`, `WithToolRoster` and `SystemPromptConfig`'s use are
removed (the struct stays only to read the key for the notice).

## D7 — Seeded arrays (the pruning, visible)

```yaml
# research.yaml (seeded)
- role!: role.md
- soul: soul.md
- os: os-linux.md            # written for the daemon's GOOS
- method: method.md
- protocol: research-protocol.md
- context: $recall
- task_analysis: $task_analysis
- ward_step: $ward_step
- skills: $skills
- eino.tools: tools.md       # typed-era delegation guidance: eino only
- eino.roster: $roster
```

`quick_chat.yaml`: role!, soul, os, method, context. Under the hand build
the research prompt is role, soul, os, method, protocol and the dynamic
sections the wrapper fills — `tools.md` is gone from it, which is the
agreed pruning. Deleting a line is the whole edit.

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
