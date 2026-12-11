# 38c — the analyst's contract and surface

## Why
38a took the analyst's endpoints, 38b its machinery. The contract still carried its shape: four `analysis_*` event kinds, `IntentAnalysisPayload` on every timeline event and in the session state, the analysis block of a research session's original intent — and the UI still rendered the Task Analysis chip, popover, card and context trail from them. Nothing writes those rows any more; the surface described a product that no longer exists.

## What (contract + UI, so flagged)
- Contract 0.13.0: `IntentAnalysisPayload`, `IntentAnalysisEvent` and `IntentModelProposal` removed; `SessionState` loses `intent_analysis` and `intent_analysis_event`; `OriginalResearchIntent` is the goal and the analysis availability; `TimelineEventKind` loses the four `analysis_*` kinds; `TimelineEvent` loses `intent_analysis`.
- The daemon never replays the analyst's rows (the four kinds and the legacy `intent_analysis` one stay in the database), never puts a payload on the wire, and its state carries only the goal and the availability.
- The UI: the Task Analysis chip's decision, the popover's analysis sections, the context panel's analysis trail and recommended skills, and the session entity's decision ordering are gone. What stays is run telemetry — the goal plan, provisional progress and the original research purpose — behind a chip labelled **Run details**.
- Kept for 38d: the domain types (the database's rows), the store's analysis writes (tests only), the seeds, the knobs.

## Depends on
38a, 38b.
