# 38d — the seeds and knobs the analyst left

## Why
38a–38c took the analyst's endpoints, machinery, contract and surface. What it left behind is inert: seeds every fresh home still received (the analyst's rubric `intent-analysis.md`, its plan protocol `intent-plan.md`, its kind `intent_analysis.yaml`, its agent `agents/intent-analyst.md`, and the eino engine's `tools.md`/`research-protocol.md` that no kind has named since 31), config knobs parsed and validated but read by nothing (`intent_analysis:`, `skills.injection`), `Capability.Title/Prompt/Descriptions` written by every publisher and read by nobody, and two prompt renderers with no input to render. Dead weight, and the seeds put an analyst in every new home.

## What (backend only)
- **Retired keys:** `intent_analysis:` and `skills.injection` join `engine`/`engine_loop` (30): parsed so a home that carries them still loads — whatever their old value said — named by `Config.RetiredConfigKeys`, said once at boot, never read or validated.
- **Seeds:** no analyst on a fresh home — not its rubric, plan protocol, kind or agent; not `tools.md` or `research-protocol.md`. The embedded seed files and the `tools.md` upgrade path are deleted. A home that already has them keeps them (seeds never delete); the analyst's agent file is named once at boot as retired.
- **Gone:** `Capability.Title/Prompt/Descriptions` and every writer; `sysprompt.TaskAnalysis`, `WardStep` and `KindIntentAnalysis`; `IntentConfig.On`, the injection modes.
- **Kept:** the domain's analysis types and the store's analysis writes (the database's rows — old homes' history); `registry.SystemAgentIntentAnalyst` (a reserved name an old home's agent file still holds); `modelrouting`'s validators (F7); the compaction, delegation-handoff, method, hand-research, role, soul and os seeds.

## Depends on
38a, 38b, 38c.
