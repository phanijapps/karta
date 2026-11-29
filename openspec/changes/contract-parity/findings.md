# Findings — contract-parity

## G1 — adversarial review of the plan (zbot-reviewer, read-only, 2026-11-29)

No P0. Three P1, twelve P2; all fixed in the plan before apply.

| # | Sev | Finding (evidence) | Disposition |
|---|---|---|---|
| 1 | P1 | `allOf: [ChatExchange]` + `required: [error]` leaves `error` OPTIONAL in both generators — oapi-codegen renders a single-`$ref` allOf as an embedded struct (`Error *ProviderError`), openapi-typescript as an intersection | Fixed: a STANDALONE schema (object, additionalProperties false, the three properties, required) — Go `Error ProviderError`, TS `error` required; confirmed by the codegen diff at apply |
| 2 | P1 | `responses/ProviderFailure` is shared by four operations (`openapi.yaml:169, :958, :1034, :1097`) | Fixed: a NEW response component for `sendChatMessage`'s 502 only |
| 3 | P1 | A second client derivation of the warden id: `Chat.svelte:507` `activeId.startsWith('ward-')` | Fixed: `sessions.active?.is_warden` |
| 4 | P1 | `events.opens` becomes order-dependent after the 404 (it streams `default`, which the chat scenarios create first) | Fixed: the scenario creates its own session; the unknown-id scenario uses a fixed id |
| 5 | P2 | `default` before its first send is a 404 on the events endpoint (the row is created lazily) | Recorded in D-G3 + the spec (consistent with the detail endpoint); the `s.db == nil → 503` guard mirrored |
| 6 | P2 | The check must precede the header writes (a `writeError` after SSE headers appends JSON to a 200); no subscription leaks either way | Fixed: "first statement" |
| 7 | P2 | The Go site list was incomplete and "compile error" is no safety net (keyed literals): `:80, :177, :244, :322` | Fixed: all four named; `:322` (CancelSession) computes the marker; the tests are the net |
| 8 | P2 | `IsWardenID` by prefix, not the row (`LeaveWard` can clear a warden's ward) | Fixed: the prefix, with the reason in the comment |
| 9 | P2 | A 32-bit-overflow cursor panics the handler (`Atoi` succeeds, `offset+limit+1` wraps) | Fixed: `400` past `1<<31-1` or negative; pinned by the scenario |
| 10 | P2 | The TS loop must stop on a truncated page without `next_cursor` (optional in the contract) | Fixed |
| 11 | P2 | The warden test's mock row lacks `is_warden` (the label would fall back to the id); the injected `default` literal fails svelte-check | Fixed in 3.1/3.3 |
| 12 | P2 | The frontend coverage test hard-codes the cli-only set | Fixed: extended |
| 13 | P2 | The manifest's `chat.stream` TITLE (not its endpoint) says `/api/chat/stream` | Fixed: the title |
| 14 | P2 | The strict warning was avoidable: keep the MODIFIED body byte-identical and name the schema in the scenario | Fixed — `--strict` passes |

Correct, confirmed by the reviewer: the web client never streams an
unknown id (it connects only for a roster session, and both creation
paths re-list before selecting); cleared sessions keep streaming (no
soft-delete column); the CLI already fails fast on a non-200; the
doc-only cursor change is honest for pass-through clients (no Playwright
mock uses `cursor=`).
