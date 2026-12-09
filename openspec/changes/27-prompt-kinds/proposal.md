# Proposal

## Why

The system prompt is assembled by three mechanisms nobody designed as a
whole: `sysprompt.Compose` (a config struct `role/soul/os/tools/custom`
rendered as `## Headings`, with `method` appended unconditionally in code and
a roster marker placed by an option), the intent analyst (a Go template over
`intent-analysis.md` with a plan-protocol paragraph hard-coded in
`analyzer.go`), and compaction's own reader. The per-surface differences live
in Go conditionals (`leanCfg.Custom = nil`, `WithToolRoster()`) — the owner
cannot see what a request carries without reading code. The owner's rule:
**one prompt for research, one for Quick Chat, one for the analysis — each a
YAML array, each key a tag — and keep it simple.** Under einohand, typed
tools and skill injection are immaterial; the arrays make that visible.

## What Changes

- **Prompt kinds.** `~/.zbot/config/prompts/kinds/<kind>.yaml` — one file per
  prompt kind (`quick_chat`, `research`, `intent_analysis`), an ordered array
  of sections. Each entry is `key: value`: the key names the tag
  (`[engine.]name[!]` — an `engine.` prefix includes the section only when
  that engine runs; `!` marks a section that must resolve); the value is a
  prompt file stem (`role.md`), `$input` (a section the caller fills at
  request time; an empty result skips the section), or inline text after `|`.
  Rendered as `<name>…</name>`, in array order. One composition function
  replaces the struct, the headings, the marker option and the analyst's
  hard-coded paragraph.
- **Static sections are files, dynamic sections are named inputs, nothing
  else.** Quick Chat: role, soul, os, method, `context: $recall`. Research:
  the same plus protocol, `context`, `task_analysis`, `ward_step`, `skills`
  (the wrapper's builders), and — eino only — `eino.tools`, `eino.roster`
  (`$roster` = the marker the engine fills with the live inventory;
  Quick Chat lists `eino.roster` too, so 15's advertisement holds on the
  chat plane).
  Agent-named runs render the research kind's dynamic sections only (the
  agent's own body stays the identity); Quick Chat lists `eino.roster` too,
  so 15's advertisement holds on the chat plane. Intent analysis:
  `rubric: $rubric` (the analyst's candidate chain, unchanged) and
  `plan_protocol: $plan_protocol` — the analyst supplies the seeded,
  editable `intent-plan.md` (the paragraph leaves `analyzer.go`), the
  embedded paragraph when the file is absent; a kind that cannot be
  rendered degrades to the same two tags.
- **Fail closed, loud, typed.** A malformed kind, a duplicate key, a required
  section that does not resolve, or a listed `$input` nobody supplies is a
  typed error naming the kind, the section and the file; boot fails on it,
  and a later broken edit fails that exchange (as a broken prompt does today).
  A section for another engine is skipped silently (it is intentional); an
  empty dynamic result skips the section (today's optional-missing rule).
- **One-time migration, no dual support.** The kinds seed write-once. An
  install with a non-default `system_prompt:` key gets it translated into the
  two YAMLs before they are written — a selection that cannot be translated
  fails bootstrap by name; afterwards the key is ignored with a notice at
  every boot while it remains (an absent key is the shipped selection). `Compose`'s struct, the `Option` type and the `## ` headings
  go.
- **Pruning made visible.** The seeded arrays carry only what both builds
  need; `tools.md` (typed-era delegation guidance) becomes `eino.tools`, so
  the hand build's prompt no longer describes a tool it does not offer. The
  owner's home is migrated to the same arrays. Drafts of a ~300-word
  role/soul/method set travel in this change for the owner to adopt when the
  transcript comparison says so.

Quick Chat's recall moves from a second system message into the kind's
`<context>` section — one system message per request.

**Not in this change.** Dropping the analyst on the hand build (needs
`karta ward list`, change 20); rewriting the persona's words (drafts only);
compaction's instruction (its host rules are non-editable by spec — a kind
would make them editable); the eino build's own prompt content beyond what
the arrays make explicit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `system-prompt`: composition is per-kind YAML arrays rendered as tags;
  role is the required section; dynamic sections are declared inputs; the
  roster is an eino-namespaced input; a fresh home seeds the kinds.
- `intent-analysis`: the analyst's prompt is a kind; the plan protocol is a
  seeded prompt file with the embedded default as fallback.

## Impact

`shards/engine/sysprompt` (kinds loader + renderer; `Compose` retired),
`shards/engine/config` (seeds, migration, the retired key's notice),
`shards/engine/intent` (the wrapper renders the research kind; the analyst
renders its kind), `daemon/boot` (wiring: kinds dir, engine name, inputs),
`daemon/chat` (the quick-chat kind, one system message), `zh/domain`
(`RosterNames` ends at `</roster>`), `engines/eino` (unchanged behaviour).
No contract change, no UI change.
