# Findings — cli-foundation

## G1 — adversarial review of the plan (zbot-reviewer, read-only, 2026-11-28)

No P0. Six P1, fifteen P2; every one fixed in the plan before apply or
recorded. The parent's probe (a fresh daemon in `/tmp`) had already found
three of the P1s' facts; the review found the other three and the gap
list's real diagnoses.

| # | Sev | Finding (evidence) | Disposition |
|---|---|---|---|
| 1 | P1 | The fixture's `config.yaml` could not load: `engine` is mandatory (`config.go:292–294`), strict `KnownFields` (`:286–290`); the file is `<home>/config.yaml` (`resolve.go:53`); the build needs cgo; `test:conformance` lacked `{{.CGO}}` | **Probe-confirmed** (three failed attempts first): the recipe in design D-L2 — `engine: eino` + address + vault root, `CGO_ENABLED=1`, `{{.CGO}}` in the task; shipped as `testdata/config.yaml` |
| 2 | P1 | `daemon start --home X` would write `ui.yaml`/`ui.epoch`/`distillation.json` into the operator's real `~/.zbot/config/` — `uiPrefsHome()` and `distillationPath()` resolve `ZBOT_HOME`→`~/.zbot` and ignore `--home` (`ui_preferences_handlers.go:32–41`, `distillation_handlers.go:17–24`) | Lifecycle moved to its own slice; `cli-lifecycle` will set `ZBOT_HOME` in the child env; gap `daemon.home-flag` recorded (fix: thread the resolved home into `server.New`) |
| 3 | P1 | `internal/apiconformance` had no `AGENTS.md` (rule 5.2 fails on day one) and the fixture/driver must be NON-test files for `cmd/zbot`'s tests to import them; a 4.1 exemption is wrong (the package has tests) | Fixed: D-L3 + tasks 2.2 |
| 4 | P1 | Two-sided coverage is unsatisfiable for `health` and `sessions.get` — the web client never calls them (`client.ts:302–366`) | Fixed: manifest `clients:`; the tag required only for web ids |
| 5 | P1 | `chat.send.no-provider` mis-described: the sync endpoint answers 502 with a `ChatExchange` (`chat_handlers.go:76–85`) while the contract declares `ProviderFailure` (`openapi.yaml:1030–1031`) — the typed decode yields empty `Code`/`Reason` | Renamed `chat.send.provider-failure` (asserts what the server does); gap `chat.send.502-shape` (fix: contract 502 → `ChatExchange`, `CONTRACT_CHANGE=1`) |
| 6 | P1 | A detached daemon with piped stderr dies of SIGPIPE on its first log line after the CLI exits; the test had no pid to stop | Lifecycle slice: stdin → `/dev/null`, stderr → a log file the CLI owns, `--print-pid`; tests use `--foreground` or the pid |
| 7 | P2 | The hand-written `sse` package would hide inside rule 1.1's generated-code exclusion | Fixed: the exclusion narrows to the file `internal/apiclient/gen.go` |
| 8 | P2 | `~/.cache/fastembed` is READ when warm (`chitta/embed.go:179–184`); the keyring is not touched at startup but a managed-provider scenario would prompt it | Recorded: the fake HOME makes the cache cold; no managed-provider scenarios |
| 9 | P2 | "Operator's `~/Documents/wards` mtime unchanged" is vacuous without the dir | Fixed: snapshot `ReadDir` + mtimes when present; assert not created when absent |
| 10 | P2 | Shutdown with an open stream times out (5 s) and exits 1 — `Shutdown` does not cancel request contexts (`main.go:365–369`, `engine_handlers.go:360–362`) | Fixed: the stop sequence (cancel streams → SIGTERM → Wait → SIGKILL; exit 1 accepted only with a stream open) |
| 11 | P2 | Decoder omissions: data-only frames + `[DONE]` (`openai_handlers.go:223–245`); typed errors before the stream; the `…WithResponse` variant does `io.ReadAll` (`gen.go:14280–14282`); `events.unknown-session` (contract 404 vs server 200-empty, `engine_handlers.go:334–358`) | All in D-L3/D-L5/D-L8; gap `events.unknown-session` |
| 12 | P2 | Mock-vs-real parity overstated | Fixed: D-L4 says the tag is a coverage ledger, not a shared-server proof |
| 13 | P2 | 5.5b's `grep -v` chain drops a violating line whose trailing comment names an allowed package | Fixed: the import-token awk (tasks 4.1) + that negative test; the rule-5.1 false positive (a doc comment naming `zbot/backend/cmd/zbotd`) and rule 2.2 (`ctx` from the caller) noted in 2.2 |
| 14 | P2 | Gap mis-diagnoses: `models.failure-reason` is not a gap (transport labels); `provider.mutation-failure` is untyped codes | Re-diagnosed in D-L5 |
| 15 | P2 | Seven candidate gaps the plan missed: warden marker, seam dedupe, replay marker, analysis precedence, transcript tail, sessions cursor, events unknown-session | All added (D-L5) |
| 16 | P2 | "The contract's loopback default" contradicts `backend/AGENTS.md`; the fallback is unavoidable and is the daemon's documented bind | Fixed: "the daemon's documented default bind, a constant in `cmd/zbot`" |
| 17 | P2 | Slice size — lifecycle is the least coupled and carries two P1s | Fixed: lifecycle → `cli-lifecycle` |

Probe facts (parent, `/tmp`, nothing in the repo): fresh home →
`/healthz` in ≈0.7 s; SIGTERM stop <2 s; the official `fts` extension is
loaded from `~/.lbdb/extension/0.22.0/linux_amd64/fts/` (strace); the
vendored preload is cwd-relative (`db.go:486–489`); the tokenizer cache
follows `HOME` (`$HOME/.cache/tokenizer`), not `XDG_CACHE_HOME`.
