# Session Handoff — Karta, 2026-11-30 — the queue is EMPTY: contract-parity, daemon-parity-2, web-replay-parity, tui-observe all SHIPPED; what's left is yours to pick

> Written at the end of the session that closed the OpenSpec queue the
> operator set ("go finish the queues") after `cli-foundation` and
> `cli-lifecycle`. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change. The queue is empty.** The newest archives:
`openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity}/`
and `2026-11-29-tui-observe/`. `origin/feature/provider-plane-and-model-catalog`
is at `6dd7638` + **46 unpushed commits** (NOT pushed — the operator
pushes). The dev stack is RUNNING. `openspec validate --specs` 38/38.

What the four changes shipped, in order:

- **`contract-parity`** (`a74052a`): `ChatExchangeFailure` on the wire
  (the sync send's 502 is a typed `ChatExchange`, not a bare
  `ProviderFailure`); a stream for an unknown session is a real 404 (was
  a 200 that never ended); `is_warden` on `SessionSummary`; the sessions
  cursor is bounded (a declared 400 past the end). The web client lost
  the matching derivations in the same change.
- **`daemon-parity-2`** (`30f8f13`): `server.SetHome` (the resolved home
  reaches the server — `daemon.home-flag` closed); `chitta.extension_dir`
  (a config key; `~/go/bin/zbotd` finds its extensions from any cwd);
  `POST /api/admin/shutdown` + **`zbot daemon stop`** (graceful: SIGTERM →
  wait → the admin endpoint as the fallback); the tokenizer cache and the
  daemon's caches under the home (`tokenizer.cache-location` PARTIALLY
  closed — a launcher's `GO_TOKENIZER` still pins it; vendoring the lib's
  init is the follow-up).
- **`web-replay-parity`** (`eea5cff`, archived `d7183ad`): the
  **`replay_done`** control frame on the events stream (CONTRACT_CHANGE=1:
  `{type, last_event_id, count}`, its own SSE event name; the stream
  schema is `oneOf [TimelineEvent, ReplayDone]`); the web client ends its
  replay on it (the quiet timer stays as an older-daemon fallback); the
  chat service publishes its frames' identity (a pre-existing `id:""`
  defect); `before_seq` on the messages endpoint (the last page in one
  request); `ProviderMutationErrorCode` as a contract enum written by the
  daemon's five mutation sites. `analysis.precedence` DEFERRED (D-P5 — a
  wide engine change; the protocol is documented).
- **`tui-observe`** (`9324c77`, `2ea5bcc`, `3582125`; archived
  `2026-11-29-tui-observe`): **`zbot tui [--session <id>]`** — the
  Bubbletea terminal view over the same contract (the stable trio:
  bubbletea v1.3.10, lipgloss v1.1.0, bubbles v0.21.1): the session list
  (Chat, Ward Bots with the warden first, Research), the selected
  session's thread (replay → ONE `── live ──` line at the `replay_done`
  boundary → live; frames deduped by id; every contract kind has a mark),
  a one-line composer (the streaming send: deltas into the pending row,
  the terminal exchange replaces it IN PLACE, a typed or pre-stream
  failure as `✗ code: message`). Keys: `↑/↓ k/j`, Enter, `Tab/⇧Tab`, `i`,
  `Esc`, `n`, `r`, `q`/Ctrl-C (exit 0). A pure `tea.Model` — `View` reads
  nothing, all I/O in `tea.Cmd`s, **and a Cmd never touches the Model**
  (bubbletea runs each on its own goroutine). The seam: `tui.API`, the
  TUI's own narrow interface, satisfied by the CLI's `*genAPI` (a
  subpackage cannot import package main). Rule 5.5b holds (the subpackage
  imports `internal/apiclient` + `sse` + the trio). 5 unit tests + the
  opt-in conformance test against the throwaway daemon. The manifest: 16
  scenarios / **3 gaps** (`analysis.precedence` deferred,
  `tokenizer.cache-location` partial, **`chat.default-model` new** —
  `GET /api/chat/default-model` is not in the contract; the web client
  hand-rolls it at `client.ts:1213`; the TUI uses the catalog's first
  model).

## 2. Operator decisions (binding)

Unchanged: product/engine; D-U1…D-U7; D-T1…D-T6; D-P1–D-P6 + the D-P1
amendment; D-R1–D-R7; D-C1–D-C6; D-L1–D-L8; D-M1–D-M6. **Taken this
session (operator: "go finish the queues" / "go recommended" / "apply")
—as recommended**: contract-parity D-G1–D-G6; daemon-parity-2 D-N1–D-N6;
web-replay-parity D-W1–D-W6 (+ the D-P5 deferral protocol);
**tui-observe D-T1–D-T6** (operator: "I wish the tui is bubbletea") with
the G1 amendments (the catalog's first model; the boundary marked once;
Enter sends from a one-line draft) and the G2 amendments (the Cmd/Model
rule; session-scoped composer messages; a 10-minute send deadline).
**Parked at the operator's interest, NOT started** (proposed names):
`memory-layer-hardening` (the vector lane off by default; the startup
race) and `agent-behavior-hardening` (delete the legacy loop — closes
F-26; pin fabrication).

## 3. Open items (prioritized)

1. **`chat.default-model`** — the one NEW contract gap: add
   `GET /api/chat/default-model` to `contracts/openapi.yaml`
   (CONTRACT_CHANGE=1), regenerate, route the web client through the
   generated client, point the TUI at it. Small, contract-first, closes
   the manifest's open gap list to the two known deferrals.
2. **TUI slice 2** (if the operator wants the TUI grown): a multi-line
   draft; reconnect on a dropped events stream (`stream ended` is shown;
   `r` re-opens); scrollback beyond the last 500 lines; analysis
   arbitration across reconnects (the stream is the truth in slice 1 —
   D-T3).
3. **The parked hardening pair** above — propose one at a time.
4. Small: the chat's analysis chip clips at the 360 px centre floor; the
   6 px separator's WCAG 2.5.8 status; **the budget gate at 30.9–32.3 s
   of 32 across today's runs — warm and quiet it is 31.0 s; the heavy
   package is `internal/mcpclient` ≈ 5.3 s (the next shave if anything
   lands)**; the daemon log is not rotated.
5. Then: soak on `adk`; S2 `intent-contract-v2`, the routing sibling
   (D7–D9); the receipts regex false positive; the operator's
   `research-agent.example.md` `tools: []`; vendoring the tokenizer
   lib's init (the rest of `tokenizer.cache-location`).

## 4. House rules (learned the hard way, again)

**New this session (the TUI and the reviews):**

- **A `tea.Cmd` never touches the `Model`.** Bubbletea runs every Cmd on
  its own goroutine; `Update` copies the values a Cmd needs (the ctx,
  the program, the ids) into it, and anything the Cmd must hand back
  (a stream's cancel) returns as a message. `-race` passing is NOT
  evidence — nothing interleaved in the tests. **Every stream message
  names its session**; `Update` renders it only while that thread is
  open (a send that outlives a move to another thread ends silently).
- **Never `tea.NewProgram` in a unit test, and never run a stream Cmd
  there**: `Program.Send` to a never-run program BLOCKS FOREVER (unbuffered
  `msgs`, `ctx` never cancelled) — the earlier tests "passed" while
  leaking goroutines. Drive `Update`/`View` with the messages directly;
  the conformance test pumps real frames by hand.
- **A package-level `TestMain` that exits 0 without the opt-in runs ZERO
  tests and prints `ok`.** The TUI's did; `task verify`'s `test` task was
  green on an empty run. Gate the opt-in per test (`t.Skip`), never in
  `TestMain`. Check `-v` for the SKIP/PASS lines of a new package once.
- **Charmbracelet: the stable trio is bubbletea v1 + lipgloss v1 +
  bubbles** (v2 is a different API). "▸" is three BYTES and one rune —
  pad/slice marks and text by RUNES. `KeyRunes` carries any number of
  runes ("hi" is one message). The SSE **event name is the kind** for
  timeline frames; a chat delta's data `kind` is its sub-kind. A
  `-race` test binary of a bubbletea package costs ≈1 s of runtime startup
  (an empty test too) — the budget gate runs WITHOUT `-race` and never
  sees it.
- **A fixture user must `t.Cleanup(func() { d.Stop(ctx) })`** — the TUI's
  conformance test forgot it and leaked one throwaway daemon per run
  (five were found alive; `pgrep -f "[a]piconformance-bin-"`).
- **Rule 1.1's 500-LOC budget counts `_test.go`? No — but `model.go`
  hit it at 511**: split by cohesion (`render.go`: frames → lines).
- **The budget gate is a WARM-run budget**: the first run after edits
  rebuilds test binaries and can read 32.3 s where three warm runs read
  31.0 — warm it (`go test ./...` once) before judging; never raise the
  line on a cold reading.

**Carried forward (still true):**

- **The fixture recipe for a throwaway daemon** (seven facts, probe-proven;
  `internal/apiconformance/daemon.go`): build with `CGO_ENABLED=1`; the
  config file is `<home>/config.yaml` (NOT `config/config.yaml`) and
  STRICT — `engine: eino` is mandatory; pin `wards.vault_root`; the
  embedded core loads its OFFICIAL `fts` extension from
  `~/.lbdb/extension/<ver>/<platform>/fts/` — a fake `HOME` must be seeded
  from it (`task setup:chitta` is the prerequisite); the vendored preload
  walks `third_party/ladybug-ext` relative to the CWD — start the daemon
  from `backend/`; the tokenizer cache follows `HOME`, not
  `XDG_CACHE_HOME`; stop = cancel streams → SIGTERM → wait → SIGKILL.
- **A FOREGROUND child shares YOUR process group** — signal a direct child
  through its handle; `Setsid` + the group kill only for detached
  children. **`exec.CommandContext`'s cancellation is SIGKILL**. **`case
  <-ch:` on an `error` channel is a discard** (errcheck).
- **A detached-start test registers its reaper BEFORE any assertion that
  can `Fatal`**; reap with `Wait()`/`kill(pid, 0) == ESRCH`. **A test
  binary makes a portable stand-in for a daemon that exits at once** —
  never `/bin/true`.
- **The budget gate runs WITHOUT `-race`**; `task test:backend` and `task
  test:conformance` have it. Run `task verify` with the stack STOPPED —
  kill it with a bracket pattern that cannot match your own shell:
  `pgrep -f "[a]ir -c|[t]mp/air/zbotd|[v]ite.js"` (a bare `pkill -f` on the
  literal pattern killed the tool shell: exit 143). Restart: `cd backend
  && setsid nohup env CGO_ENABLED=1 ~/go/bin/air -c .air.toml > /tmp/air.log
  2>&1 < /dev/null &` and `cd frontend && setsid nohup pnpm dev >
  /tmp/vite.log 2>&1 < /dev/null &`.
- **`scripts/backend-gates.sh` calls bare `task`** — `PATH="$HOME/go/bin:$PATH"`.
  Every backend Taskfile task needs `dir: backend`. **`go build ./cmd/x/`
  without `-o` drops a binary in the cwd** — never commit it
  (`backend/zbotd` is the only tracked artifact).
- **errcheck's `check-blank` flags `_, _ = f()` too**; errorlint wants
  `%w` whenever the arg is an error — branch on nil first.
- **Any suite with goroutines runs under `-race`.** **`Timer.Stop()`
  returns false for BOTH "fired" and "already stopped"** — never build a
  wait on it.
- **Rule 5.5b matches the import TOKEN** — the awk in the script; a
  package inside a generated subtree needs rule 1.1's exclusion narrowed
  to the generated FILE.
- **The generated client's `…WithResponse` variant of a stream does
  `io.ReadAll`** — streams use the raw `Client` method + `sse.Stream`,
  with the status AND content type checked BEFORE decoding (both streams);
  a stream's terminal error goes to an `errs` channel. The streaming chat
  send shares `/api/chat/send` (selected by `Accept: text/event-stream`).
  The events stream: replay → ONE `replay_done` control frame (own SSE
  event name) → live; seam repeats dedupe by frame id (a stated client
  obligation). `sse.Stream`'s contract: the CALLER closes the body via
  cancel; `errs` carries ≤1 terminal error, closed before `out`.
- **Two-sided coverage is per `clients:`**; the manifest is JSON.
  **Spec deltas assert only what the handler does.**
- `openspec validate <name> --strict` takes the name positionally;
  requirement text ≤ 500 chars. Reviewers are read-only with NO shell:
  diffs to `/tmp/*.diff` (regenerate after the last edit; untracked files
  need `git add -N`), SUPPLY the command output they ask for. Expect a G1
  (plan) and a G2 (DoD) round; **a python heredoc edit with `assert
  count==1` per pair skips the WHOLE file's edit when one anchor misses —
  re-check which files applied.**
- Frontend: three-tier colours; `node --test` needs `.ts` extensions in
  unit-tested modules' own imports. **Stage explicitly** — never `git add
  -A`. Push when the operator says.

## 5. Key files

```
openspec/changes/archive/2026-11-29-tui-observe/{proposal,design,tasks,findings,signoff}.md + specs/cli/spec.md
backend/cmd/zbot/tui/{api.go (the seam),messages.go,model.go,render.go,view.go,commands.go,run.go,AGENTS.md,model_test.go,conformance_test.go}
backend/cmd/zbot/{tui_cmd.go,api.go (CreateSession, FirstModel, StreamChat),root.go,AGENTS.md}
openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity}/… + specs/{api-contract,cli}/spec.md
backend/internal/apiclient/sse/sse.go; backend/internal/apiconformance/daemon.go (BuildDaemon, StartDaemon, Stop)
contracts/conformance-scenarios.json (16 scenarios / 3 gaps); contracts/openapi.yaml (replay_done, before_seq, is_warden, ChatExchangeFailure, ProviderMutationErrorCode, admin shutdown)
docs/development/{cli.md (the TUI section),go-rules.md (1.1, 4.3, 5.5, 5.6)}; backend/AGENTS.md
openspec/specs/{cli (6 req),desktop-shell (16 req),api-contract (32 req)}/spec.md   # counts from `openspec validate --specs`
Taskfile.yml (test:conformance: apiconformance + cmd/zbot + cmd/zbot/tui, -race, dir: backend); scripts/backend-gates.sh
openspec/changes/archive/2026-11-28-{cli-foundation,cli-lifecycle,rail-peek,client-conformance}/
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: the queue is EMPTY (contract-parity, daemon-parity-2,
web-replay-parity and tui-observe — the Bubbletea TUI — are shipped,
verified and archived; the manifest has 16 scenarios and 3 gaps), the
binding decisions, the open items, the house rules (a tea.Cmd never
touches the Model; no tea.NewProgram in unit tests — Send blocks forever;
never gate an opt-in in TestMain; the fixture's t.Cleanup(d.Stop); the
warm-budget rule; the seven-fact fixture recipe among them), the file
map.

There is no queued change: ask me what to pick. The candidates are in
§3: (1) chat.default-model — the new contract gap, small and
contract-first; (2) TUI slice 2; (3) the parked hardening pair
(memory-layer-hardening, agent-behavior-hardening); (5) the older
backlog. Do not start one without my word.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L…, D-M…,
D-G…, D-N…, D-W…, D-T1–T6) are not re-asked. Watch the budget gate:
30.9–32.3 s of 32 across today's runs, 31.0 s warm and quiet; warm it
before judging; 33 s is my call. Stage files explicitly — never `git add
-A`. Push only when I say (46 commits are waiting).
```
