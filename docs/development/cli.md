# The CLI (`zbot`)

Karta's terminal client: a **contract-only view** of the `zbotd` daemon.
It reaches the daemon through the generated client
(`backend/internal/apiclient`) and its SSE decoder only, and prints what
the contract answers — nothing is derived, nothing under `~/.zbot/` is
opened, and the daemon's address never comes from its configuration.

```
cd backend && go build -o /tmp/zbot ./cmd/zbot    # or: task build (zbotd) + go build ./cmd/zbot
/tmp/zbot --help
```

## Where it talks

`--address URL`, else `ZBOT_ADDRESS`, else the daemon's documented default
bind (`http://127.0.0.1:8787`, a constant in the CLI). A bare `host:port`
gets `http://`.

## Commands (the foundation slice)

| Command | What it prints | Exit |
|---|---|---|
| `zbot health` | `service zbotd · status ok · version …` | 0 |
| `zbot sessions list` | one line per session: id · type · ward · status · title · updated; `… truncated (next cursor …)` when the list is | 0 |
| `zbot sessions show <id>` | the session's state (type, status, ward, intent analysis, executions) and its transcript, paged to the end | 0 / 1 (typed 404 → `not_found: no such session`) |
| `zbot sessions watch <id>` | one line per streamed event — the replay first, then the live frames — until the stream ends or Ctrl-C | 0 / 130 (Ctrl-C) |
| `zbot wards list` | one line per ward: name · title · lint · findings · archetype | 0 |
| `zbot prefs get` | the stored layout, appearance and reserved epoch as the daemon returns them (saves nothing) | 0 |

Exit codes: **0** ok · **1** daemon (`code: message` from a contract
`Error`) or transport (`daemon unreachable at <address>: …`) · **2** usage
(unknown command, bad flag, bad address) · **130** Ctrl-C during `watch`.

`watch` on an unknown id opens an empty stream exactly like a quiet
session (the daemon's events endpoint does not answer 404 — the
`events.unknown-session` gap); the CLI says so after 2 s.

Not yet (their own slices): `daemon start|status` (`cli-lifecycle`) and
the Bubbletea TUI.

## The client conformance suite

"Same behavior" across web, desktop, CLI and future adapters is a TEST,
not a hope: every cross-client behavior is an id in
`contracts/conformance-scenarios.json`; the Go suite
(`backend/internal/apiconformance`) runs each id through the generated
client against the REAL daemon — built fresh, started in a throwaway home
(`ZBOT_HOME`, a fake `HOME`, a temp vault and cache, a free loopback port),
stopped afterwards; `cmd/zbot`'s tests run the same manifest and then the
commands end to end.

```
task test:conformance        # ZBOT_CONFORMANCE=1 go test ./internal/apiconformance/ ./cmd/zbot/
```

It is opt-in (the budget gate never pays for the build) and part of
`task verify`. Prerequisite: `task setup:chitta` once — the daemon's
embedded core loads its official `fts` extension from `~/.lbdb/`, which
the fixture copies into its fake HOME. Nothing under your `~/.zbot` or
`~/Documents` is written.

### Tagging a web test

Every manifest id that lists `web` must be tagged `@scenario:<id>` in at
least one Playwright test title, and every tag must name a manifest id —
`frontend/tests/unit/conformance-coverage.test.ts` fails otherwise
(`pnpm test:unit`). Adding a scenario: add the id to the manifest, a
`Scenario` in `backend/internal/apiconformance/scenarios.go`, and the tag
on the Playwright title that covers it.

### Gaps

The manifest's `gaps` list names what the web client derives today that a
second client would have to copy, with the proposed contract fix — the
input to the next contract-first change. The CLI records them; it never
copies them.
