# Tasks

## 0. Decisions (operator) — D-W1–D-W4 in design.md

- [x] 0.1 Decided (operator, 2026-11-29: "go finish the queues"): D-W1–D-W4
  AS RECOMMENDED; `analysis.precedence` deferred with its reason.

## 1. The contract first

- [ ] 1.1 `contracts/openapi.yaml`: the `ReplayDone` schema + the events
  endpoint's description (the control frame; the seam obligation);
  `before_seq` on `GET /api/chat/messages` (mutually exclusive with
  `after_seq`); `ProviderMutationErrorCode` + `ProviderMutationFailure`
  referenced by the provider create/update/delete 400/409. Verify:
  `task codegen` (zero drift); the generated names in all three bindings.

## 2. Handlers and the store

- [ ] 2.1 `store.Tail` + `chat.TailIn`; `SyncChatMessages` honours
  `before_seq` (400 when both cursors are set). Verify: store/chat/handler
  tests — the last page, paging further back, the exclusivity 400.
- [ ] 2.2 `StreamSessionEvents` writes `replay_done` after the replay.
  Verify: a handler test (a session with ≥1 event: the frame follows the
  replayed events and precedes the tail; `count` and `last_event_id`
  match).

## 3. The clients

- [ ] 3.1 Web: `timeline.svelte.ts` listens for `replay_done` → ends the
  replay at once (the quiet timer stays as the fallback);
  `client.ts`'s `MutationFailure.code` derives from the generated enum.
  Verify: `pnpm check`; the providers specs; a Playwright test driving a
  `replay_done` frame through the fake-`EventSource` harness.
- [ ] 3.2 CLI: `watch` dedupes by id (bounded) and prints the marker;
  `show` fetches the tail with one `before_seq=0` request and prints
  `… N earlier messages`. Verify: unit tests (recorded frames with a
  repeat + the control frame; the tail request's params); the conformance
  test's `show` on a session with >100 messages… (created through the
  sync send — needs a provider; instead: a transcript-paging scenario in
  the suite with messages inserted via the chat stub? → the suite's
  `transcript.paging` scenario gains the tail case using the fixture's
  daemon — messages require a send; the chat stub in the suite is real
  (no provider) → 502 persists the user row ✓ one row per send: 3 sends
  → 3 user rows; `before_seq=0&limit=2` → the last two).
- [ ] 3.3 The manifest: four gaps closed; `analysis.precedence` marked
  deferred with the reason; the suite's scenarios extended
  (`events.opens` asserts the control frame; `transcript.paging` asserts
  the tail). Verify: both coverage tests; the suite under `-race`.

## 4. Docs

- [ ] 4.1 `docs/development/cli.md` (`watch`'s marker; `show`'s tail);
  `backend/AGENTS.md` ("The Second-Client Test": the control frame and
  the typed codes as closed examples; the deferral). Verify: no stale
  claim.

## 5. Final gate (integration only)

- [ ] 5.1 `task lint:backend`, `task gates:backend`, zbot-reviewer (terra);
  every P0/P1 fixed, P2s dispositioned in findings.md.
- [ ] 5.2 `CONTRACT_CHANGE=1 task verify` with the dev stack stopped
  (restart after). Verify: green, or the exception in signoff.md.

## Workflow follow-up

- `openspec archive web-replay-parity -y`; audit `api-contract`;
  `openspec validate --specs`. Then the TUI (Bubbletea + Lipgloss).
  Update `docs/SESSION-HANDOFF.md`. Stage explicitly; push only when the
  operator says.
