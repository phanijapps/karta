# 38a — the analyst's endpoints go first

## Why
`GET/PUT /api/intent-analysis` and `POST /api/intent-analysis/test` served the Settings card of an analyst that never runs on the one engine: the card said "off for this build", the probe answered 503, and on a server without a config directory the GET panicked. The owner's direction retires the pre-run analyst (its analysis moves into the session as a skill and a classifier, later). 38 is three atomic changes — 38a the endpoints and the card (contract first), 38b the machinery (the wrapper's analysis path, the intent package's analyzer, the event kinds and the payload), 38c the seeds and the knobs left behind.

## What (contract + UI, so flagged)
- Contract 0.12.0: the two paths and the five schemas only they used (`IntentAnalysisSettings`, `IntentAnalysisEffective`, `IntentAnalysisStatus`, `IntentAnalysisTestRequest`, `IntentAnalysisTestResult`) are removed; clients regenerated.
- The server's three handlers, their setters and the boot lines that fed them go.
- The UI's Intent Analysis card, its client wrappers and its Playwright spec go.
- Kept for 38b: the `analysis_*` timeline kinds, `IntentAnalysisPayload` on the SSE surface and the session state (durable replay), the wrapper's bypassed analysis path and the `intent-analysis.json` settings file it still reads.

## Depends on
30-one-engine (the analyst already off), 31 (the kinds).
