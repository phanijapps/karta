# Tasks

## 0. Decisions (operator) — D-G1…D-G6 in design.md

- [ ] 0.1 Decided (operator): D-G1…D-G6 as recommended, or amended here —
  scope (the four contract-side gaps; the other nine → `daemon-parity-2`
  and `web-replay-parity`), the 502 as `ChatExchangeFailure`, the 404
  before the stream, `is_warden` required from the store's convention,
  the cursor as a doc change + pass-through, the manifest edits. Verify:
  the taken wording recorded here and in design.md.

## 1. The contract first

- [ ] 1.1 `contracts/openapi.yaml`: `ChatExchangeFailure` (allOf
  ChatExchange, required `error`) referenced by `sendChatMessage`'s 502;
  `is_warden` (boolean, required) on `Session` and `SessionSummary`; the
  sessions `cursor` description; the events endpoint's 404 description
  ("before the stream is opened"). Verify: `task codegen` regenerates
  `apigen/gen.go`, `apiclient/gen.go`, `schema.d.ts` (zero drift on a
  second run); `go build ./...`; `pnpm check` — every missing `IsWarden`
  is a compile error to fix in 2.1.

## 2. Handlers and the store

- [ ] 2.1 `store.IsWardenID(id)` beside the mint (`sessions.go:31`) +
  a unit test; the server's session view mappings (list summary, detail,
  create, state's `session`) set `IsWarden` from it. Verify: handler
  tests — a warden session lists/reads with `is_warden: true`, others
  false.
- [ ] 2.2 `StreamSessionEvents`: `s.db.Session(id)` → `404 not_found`
  before any header. Verify: a handler test — unknown id → 404 JSON, no
  `text/event-stream`; a known id still streams.

## 3. The clients and the manifest

- [ ] 3.1 TS entity: page with `res.nextCursor` (no `page*100`); `isWarden:
  s.is_warden`. Verify: `pnpm check`; `sessions.spec.ts` green (the warden
  row, the roster).
- [ ] 3.2 `cmd/zbot`: `watch`'s hint/doc wording (an unknown id is now the
  typed 404); `cmd/zbot/AGENTS.md`, `docs/development/cli.md`. Verify: the
  conformance test's "unknown id" expectation (already the typed 404 via
  `show`; add `watch`).
- [ ] 3.3 The manifest: remove the four gaps; add `events.unknown-session`
  [cli], `session.warden-marker` [cli, web], `sessions.cursor` [cli];
  flip `chat.send.provider-failure` (typed decode; endpoint
  `POST /api/chat/messages`); fix `chat.stream.provider-failure`'s
  endpoint. Verify: the Go coverage test + the frontend coverage test
  green; `@scenario:session.warden-marker` on `sessions.spec.ts:349`.
- [ ] 3.4 `internal/apiconformance`: the three scenarios + the flipped
  chat one. Verify: `ZBOT_CONFORMANCE=1 go test -race
  ./internal/apiconformance/ ./cmd/zbot/` green.

## 4. Docs

- [ ] 4.1 `backend/AGENTS.md` ("The Second-Client Test": the warden
  marker and the cursor as CLOSED examples — "were derivations, now
  fields"); `docs/development/cli.md`; `docs/product/product-context.md`
  if it names the convention. Verify: no stale "gap" claim.

## 5. Final gate (integration only)

- [ ] 5.1 `task lint:backend`, `task gates:backend`, zbot-reviewer (terra);
  every P0/P1 fixed, P2s dispositioned in findings.md.
- [ ] 5.2 `CONTRACT_CHANGE=1 task verify` with the dev stack stopped
  (restart after); the contract diff recorded in findings.md. Verify:
  green, or the exception in signoff.md.

## Workflow follow-up

- `openspec archive contract-parity -y`; audit `api-contract` (MODIFIED +
  ADDED); `openspec validate --specs`. Then `daemon-parity-2` and
  `web-replay-parity`; then the TUI (Bubbletea + Lipgloss — the
  operator's decision, 2026-11-29). Update `docs/SESSION-HANDOFF.md`.
  Stage explicitly; push only when the operator says.
