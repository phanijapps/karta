# 38 — retire the pre-run analyst

## Why
With eino gone the analyst never runs: the wrapper's switch is off everywhere, the Settings card says "off for this build", the endpoints answer 503. The owner's future state moves intent analysis into the session as a skill plus a classifier. Dead machinery is clutter.

## What (contract + UI, so flagged)
- Removed: the wrapper's analysis path, `shards/engine/intent`'s analyzer/router, boot wiring, `/api/intent-analysis*` (contract first), the `analysis_*` event kinds and `IntentAnalysisPayload`, the `intent_analysis` prompt kind and `task_analysis` input, the Settings card and its tests, the intent-analyst agent seed.
- Kept: sessions titled from the goal's first line; the `analysis_bypassed` rows already in Timelines (durable replay tolerates retired kinds).
