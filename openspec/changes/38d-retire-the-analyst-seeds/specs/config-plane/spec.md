# config-plane delta (38d)

## REMOVED Requirements

### Requirement: Bootstrap seeds the example roster

**Reason**: its last clause seeded the pre-run analyst's system agent under its own marker; the analyst is retired (38a–38d) and a fresh home receives none.

**Migration**: the roster seeding itself continues unchanged under the requirement added below; a home that already has `agents/intent-analyst.md` keeps it and hears once at boot that it is retired.

### Requirement: Engine run path and context budget knobs

**Reason**: it described `engine_loop` (retired by 30) and `skills.injection` (retired by 38d — skill rows, never bodies); the live knobs move to the requirement added below, the retired keys to theirs.

**Migration**: a home that still carries `engine_loop` or `skills.injection` loads; boot names the keys once.

## ADDED Requirements

### Requirement: Bootstrap seeds the example roster, never the analyst

Bootstrap SHALL seed EXAMPLE content in exactly two places, write-once and crash-atomically (a file is published only complete): the agent example roster (`agents/*.example.md`) and the example prompt-craft skills (`skills/<name>/SKILL.md` plus bundled `references/`). Seeding is ONCE PER HOME, gated by a marker file: fresh homes AND pre-marker homes (upgrades) gain their missing examples; a failed seeding run leaves no marker so the next bootstrap retries the missing files. After the marker exists, bootstrap seeds nothing — user edits survive byte-for-byte and a deleted example is NOT recreated. Seeded skills SHALL parse under the strict SKILL.md loader. No system agent is seeded (38d). The research and builder agent seeds carry the honesty contract (`require_tool_use: true` plus the post-honesty wording), written once per home from their byte-identical earlier copies.

#### Scenario: User-owned examples survive re-bootstrap
- **WHEN** a user edits or deletes a seeded example agent or skill and bootstrap runs again
- **THEN** the edit is preserved byte-for-byte (edited files) and the deleted example is not recreated

#### Scenario: Seeded skills load cleanly
- **WHEN** the registry loads a freshly bootstrapped home
- **THEN** every seeded skill parses under the strict SKILL.md loader (name + description frontmatter) with zero load errors

#### Scenario: Unmodified research/builder seeds upgrade once
- **WHEN** bootstrap runs on a home whose research-agent and builder-agent files are byte-identical to the pre-honesty seeds
- **THEN** both are replaced with the honesty-contract seeds once and the marker drops; a user-edited copy is left untouched

#### Scenario: A fresh home receives no analyst
- **WHEN** bootstrap runs on a missing home
- **THEN** no `agents/intent-analyst.md`, `prompts/intent-analysis.md`, `prompts/intent-plan.md`, `kinds/intent_analysis.yaml`, `prompts/tools.md` or `prompts/research-protocol.md` is written

### Requirement: The context budget knobs

The daemon config SHALL strictly decode under `compaction`: `summarizer` (optional qualified `provider/model` for in-run summaries; empty = the run's own model) and `tool_result_cap` (size in BYTES; absent = 12 KB); under `skills`: `semantic_model` (optional qualified `provider/model`; empty = the cheapest configured model); under `compaction`: `freehand_models` (qualified model → a one-word policy name). Unknown or malformed values SHALL fail loading, naming the key.

#### Scenario: A malformed value fails loudly
- **WHEN** config sets `compaction.summarizer: just-a-name`
- **THEN** loading fails naming the key

#### Scenario: An invalid value fails loudly
- **WHEN** config sets `compaction.tool_result_cap: -1`
- **THEN** loading fails naming the field

### Requirement: Retired config keys are named once

`engine`, `engine_loop` (30), `intent_analysis` and `skills.injection` (38d) SHALL be parsed so a home that carries them loads — their values never validated or read — and boot SHALL name every one present exactly once.

#### Scenario: A home with retired keys loads
- **WHEN** config sets `intent_analysis: {enabled: false}` and `skills.injection: inline`
- **THEN** loading succeeds and boot prints one line naming both keys

#### Scenario: A clean home hears nothing
- **WHEN** config names no retired key
- **THEN** boot prints no such line
