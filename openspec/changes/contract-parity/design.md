# Design

> Planning artifact. Decisions D-G1–D-G6 are RECOMMENDED; the operator
> takes them before apply, then they are recorded here as taken.

## Context (measured — file:line)

The sync send is `POST /api/chat/messages` (`openapi.yaml:1000`,
`operationId: sendChatMessage`; the STREAMING send is `/api/chat/send`,
`:1054`) — the manifest's endpoint strings for the two chat scenarios
were wrong and are corrected here. The 502 body today: `chatErrorView`
(`chat_handlers.go:433–443`) builds the exchange with `error`; the
contract's `ChatExchange` requires only `[messages, end_cursor]`
(`:2039`). The generated Go decodes 502 → `*ProviderFailure` whose fields
are plain strings — a `ChatExchange` JSON leaves them empty
(`gen.go:13194–13200`). The events handler subscribes then replays
(`engine_handlers.go:345–358`) with no existence check; the detail
handler has one: `s.db.Session(id)` → `404 not_found` (`:263–269`).
The warden id is minted at `store/sessions.go:31` (`"ward-" + ward`);
the three `apigen.Session{}` constructions are at
`engine_handlers.go:80, :244, :322`, the list's summary mapping nearby.
The cursor: `strconv.Atoi` with `400 invalid_request` on failure
(`:146–153`); `next_cursor` is emitted when truncated (`:191–193`). The
TS entity pages `5 × 100` with `String(page * 100)` and builds `isWarden`
(`session.svelte.ts:179, :95`). The MODIFIED "Chat send endpoint"
description is 561 characters in the main spec already; under MODIFIED
the validator forbids trimming existing text, so that one strict warning
is carried (recorded in findings).

## Goals / Non-Goals

**Goals:** four derivations removed from every client by the contract;
every fix proven by the suite through the generated clients; the manifest
shrinks. **Non-Goals:** the daemon-side and web-replay gaps (their own
changes); changing how the server reads the cursor (clients no longer
care); the streaming send's shape.

## Decisions — RECOMMENDED (operator to take)

- **D-G1 Scope:** the four contract-side gaps + the manifest corrections.
  The remaining nine split by where they live: `daemon-parity-2`
  (`daemon.home-flag`: thread the resolved home into `server.New`;
  `daemon.extension-discovery`: a `chitta.extension_dir` key;
  `daemon.shutdown`: an admin endpoint — a security call for the
  operator) and `web-replay-parity` (the five replay/analysis/transcript
  gaps — the web client's replay logic).
- **D-G2 The 502 shape:** a dedicated `ChatExchangeFailure` schema —
  `allOf: [ChatExchange]` + `required: [error]` — referenced by
  `sendChatMessage`'s 502. The TS client needs no logic change (it reads
  `body.error` already); the generated Go's `JSON502` becomes
  `*ChatExchangeFailure` with `Error` present — the suite's scenario
  flips from asserting the mismatch to asserting the typed code/reason.
- **D-G3 The unknown session:** `StreamSessionEvents` checks
  `s.db.Session(id)` before writing any header; 404 `not_found` with the
  typed body. The CLI's `watch` already fails fast on a non-200 (its
  `Stream` checks the status before decoding); the idle hint stays for
  quiet sessions; its docs stop naming the gap.
- **D-G4 The warden marker:** a REQUIRED `is_warden: boolean` on `Session`
  and `SessionSummary`; the store owns the convention —
  `func IsWardenID(id string) bool` beside the mint — and the server's
  view mappings call it. The TS entity uses `s.is_warden` (the one
  remaining use of the id convention is the daemon's). Backward
  compatibility: every existing row gets the field from its id — no
  migration.
- **D-G5 The cursor:** a description change only ("the `next_cursor` of a
  previous truncated response; pass it through unchanged; never construct
  it") + the TS entity pages with `res.nextCursor` (bounded at 5 pages as
  today). The suite pages a 120-session roster (created) with
  `next_cursor` and asserts a non-numeric cursor is `400 invalid_request`.
- **D-G6 The manifest:** gaps `chat.send.502-shape`,
  `events.unknown-session`, `session.warden-marker`, `sessions.cursor`
  removed; scenarios `events.unknown-session` [cli],
  `session.warden-marker` [cli, web — `sessions.spec.ts:349`'s
  "empty wards ensure their warden" tags it], `sessions.cursor` [cli]
  added; `chat.send.provider-failure` asserts the typed decode and its
  endpoint is `POST /api/chat/messages`; `chat.stream.provider-failure`'s
  is `POST /api/chat/send (Accept: text/event-stream)`.

## Risks / Trade-offs

1. **[A required boolean on every session representation]** → every
   handler that builds a session must set it; the generated types make
   an omission a compile error in Go, and the suite's scenarios cover
   list, detail and state. Old clients keep working (an extra field).
2. **[The cursor doc vs the offset implementation]** → stated honestly
   in the contract ("today a decimal offset; clients pass it through");
   making it truly opaque is a later daemon change if ever wanted.
3. **[The 404 changes the events endpoint's observable behavior]** →
   declared in the change (`CONTRACT_CHANGE=1`), and the web client never
   opens an unknown session (it navigates from the list) — its
   EventSource `onerror` path is unchanged for existing sessions.
4. **[The MODIFIED requirement carries a strict warning]** → the main
   spec's own length; recorded, not trimmed.
5. **[Scope creep: the other nine gaps]** → named changes, not this one.

## Migration Plan

Contract-first: the yaml, `task codegen`, the handlers, the TS entity,
the manifest + suite. All additive except the 502's declared shape (which
matches what the server already sends). Rollback = revert; the TS
client's `body.error` read works against either declaration.
