# shards/engine/sysprompt

Composes Karta's system prompts from **prompt kinds** (27): one YAML array
per prompt kind under `config/prompts/kinds/` (`quick_chat`, `research`,
`intent_analysis`), every section rendered as a tag. This package is the
one mechanism where there were three (a config struct with `##` headings,
the analyst's hard-coded paragraph, a roster marker placed by an option).

## The kind file

Each entry is `key: value`, in array order:
- the key names the tag: `[engine.]name[!]` — `eino.roster` only when the
  eino engine runs; `role!` must resolve or the exchange fails;
- the value is a prompt file stem (`role.md` → `config/prompts/role.md`,
  read through the registry snapshot; a single word is always a stem —
  anything else is a typed error), `$input` (a section the caller fills
  at request time; empty → no section; `$` needs no YAML quotes), or
  inline text written after `|` (a literal block — a plain multi-word
  value is an error, never text).
- a tag renders once per engine: two engines may share a name, a bare
  key and a namespaced one may not; `!` on an input is a parse error.

## Responsibility

- `kinds.go` — `LoadKinds`/`LoadKind` (parse + validate), `Kind.Render`
  (tags in order; another engine's sections skipped; typed `KindError`
  naming the kind, the section and the file or input), `Renderer`
  (re-reads the kind per render: an edit applies to the next request),
  `Validate` (boot's once-over so a broken install never starts).
- `sysprompt.go` — the dynamic bodies the kinds list as inputs:
  `TaskAnalysis`, `Skills`, `Context`, `RecallBody`, `WardStep` — no
  `##` headings, the tag is the heading. Skills enter a run ONLY here:
  runtime provisioning, no load_skill tool (spec: system-prompt).

## Who supplies which input

`recall`, `task_analysis`, `ward_step`, `skills` — the goal-run wrapper
(`shards/engine/intent`); `recall` — Quick Chat's composer
(`daemon/boot/researchpath.go`); `roster` — the eino build (the marker
`engines/eino` fills with the inventory it offers); `rubric`,
`plan_protocol` — the analyst.

## Boundaries

- Imports registry + domain (downward); never engine, server, or client
  code. The kinds are read from disk; nothing else does I/O.

## Key entrypoints

`LoadKinds`, `LoadKind`, `ParseKind` (the config translator's check too),
`Kind.Render`, `DynamicOnly`, `NewRenderer`, `Validate`, `TaskAnalysis`,
`Skills`, `Context`, `RecallBody`, `WardStep`.
