# Proposal

## Why

Every fresh research run on the hand build pays an intent-analysis call
before its first real step: 44–73 s and 11–15k output tokens per run in
the owner's last three (two or three validation attempts each) — for
answers the hand build no longer consumes. The recommended skills, agents
and MCP tools feed typed inventories it does not offer; the ward
recommendation is overridden by the model's own `karta ward list`; the plan
is the model's script. The one output it did consume on 2026-12-09 —
complexity L → 16 steps — is what stopped the personal-wiki run at
16/16, after the model spent six steps chunking a 300-line builder around
the 16 KiB command bound.

The owner's direction: a ward is not needed for every research task; ward
creation and use are guided by the research prompt, statically; the research
ward template is four things — `wiki/`, `.attachments/`, `src/`, `AGENTS.md`;
and the work is done by script, which is where the tokens go down.

## What Changes

- **No analyst on the hand build.** The intent wrapper's existing
  switch (`Enabled`) is off under einohand: no pre-run call, a typed
  `analysis_bypassed` event naming why, the run starts on the first model
  call. Under eino the analyst and its budget are unchanged; one thing
  moves for both builds: a session that ends without a primary intent
  (a bypass, a failed analysis) is now titled from the goal's first line
  where before it stayed untitled.
- **The budget is a default the model is told.** Without an analysis the
  step budget is the engine's default (32); the wrapper supplies a `budget`
  input and the hand build's research kind lists it: *"Step budget: 32
  steps."* (a step is one model turn — usually one command)
- **Plain commands get their own bound**: 64 KiB for a script; a mediated
  `karta` command keeps 16 KiB. Today's seven-step builder is one step.
- **The research kind on the hand build** carries the ward guidance as a
  static section: `protocol` becomes `eino.protocol` (eino's wording, eino's
  tool names) and `einohand.protocol: hand-research.md` says when a ward is
  worth creating, the three verbs, and "do the work by script". Existing
  homes' kinds migrate when their lines are still the shipped ones.
- **The research archetype template** becomes `AGENTS.md`, `ward-conf.yaml`
  (the layout: `wiki/` the deliverable, `.attachments/` images and files,
  `src/` sources) and those three directories — from eleven entries. A
  vault whose `.templates/research` is still byte-identical to the old
  seed is carried forward; an edited one is never touched; existing wards
  keep their layout (they are the owner's).

**Not in this change.** The analyst under eino; the generic archetype;
the research continuation path (it already tolerates "original purpose
unavailable"); the UI beyond the Settings card's two sentences.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `intent-analysis`: on the hand build the pre-run analysis is bypassed
  with a reason; the step budget is the engine's default, told to the model.
- `system-prompt`: the research kind's ward guidance is a static section
  per engine; the budget input.
- `ward-v2`: the research archetype's layout is the four-entry template;
  unmodified older templates upgrade, edited ones and existing wards do not.

## Impact

`shards/engine/intent` (the budget input; the bypass reason),
`daemon/boot/intentwiring.go` (Enabled per engine), `shards/engine/config`
(the seeded research kind, `hand-research.md`, the kind's migration),
`engines/einohand` (the script bound), `agent-jk/wards` (the template, its
upgrade, the linter's fixtures), `agent-jk/wardtools` (the creation test),
conformance. No contract shape change (the `IntentAnalysisPayload` description names
the hand build; three generated artifacts carry it); one Settings-card
sentence ("off for this build or by config.yaml").
