# 38a — design

## D1 — Contract first, removal is a version bump
The paths and their schemas leave `contracts/openapi.yaml`; the version moves to 0.12.0 — within 0.x the minor is the breaking signal ("evolution is additive within a major version"). `task codegen` regenerates the Go server types, the conformance client and the UI's schema; the drift check in `task verify` compares.

## D2 — Only what the endpoints used
The five schemas had no other reference; `IntentAnalysisPayload`, `IntentAnalysisEvent` and the `analysis_*` kinds stay — they are the timeline's, read by the UI's replay, and retire with the machinery (38b).

## D3 — The card, and no new UI tests
The card is deleted with its client wrappers and its spec; `Advanced.svelte` loses one line. No Playwright test replaces it — the owner's rule: backend, not UI testing. `svelte-check` and the build prove the tree compiles; a grep proves no reference survives.

## D4 — What stays, on purpose
The wrapper's bypassed analysis path (`TestAnalysis` still has its tests; `PacketEstimate` went with the derivation that called it), `config.ReadIntentSettings` and the `intent-analysis.json` file it reads, the config keys `intent_analysis.*`, the seeds (`tools.md`, `research-protocol.md`, `intent-analysis.md`, the intent-analyst agent) and `Capability.Title/Prompt/Descriptions`: 38b and 38c. Each removal keeps the tree green on its own.
