# Session Handoff — Karta, 2026-11-29 (early) — cli-foundation SHIPPED; next: cli-lifecycle, then the gaps' contract change, then the TUI

> Written at the end of the session that landed `cli-foundation` after
> `rail-peek` and `client-conformance`. Delete after reading. Decision
> records: `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change.** The newest archives:
`openspec/changes/archive/2026-11-28-{cli-foundation,rail-peek,client-conformance}/`.
`origin/feature/provider-plane-and-model-catalog` is at `6dd7638` + **27
unpushed commits** (NOT pushed — the operator pushes). The dev stack is
RUNNING. `openspec validate --specs` 38/38.

What `cli-foundation` shipped (`6cdce88`, archived `fc817a9`):

- **The client conformance suite** — `backend/internal/apiconformance`:
  the REAL `zbotd`, built fresh with cgo (≈4 s once), started in a
  throwaway home in ≈0.7 s, 13 scenarios through the generated client in
  0.7 s, stopped cleanly; opt-in (`ZBOT_CONFORMANCE=1`, `task
  test:conformance` with `-race`, inside `task verify`); skips in 8 ms
  without the env var so the budget gate never pays. The fixture recipe
  is MEASURED (seven facts, below). Two-sided coverage: every id in
  `contracts/conformance-scenarios.json` has a Go scenario; every web id
  is tagged `@scenario:<id>` in a Playwright title
  (`frontend/tests/unit/conformance-coverage.test.ts`); 13 parity gaps
  recorded with their fixes — the next contract-first change's input.
- **`cmd/zbot`** (cobra): `health`, `sessions list|show|watch`, `wards
  list`, `prefs get`; address precedence `--address` → `ZBOT_ADDRESS` →
  the daemon's documented default bind (a constant); output through the
  command's writers; exit 0/1/2/130; `watch` explains an idle stream after
  2 s. Tested with a fake API and (opt-in) end to end against the
  throwaway daemon. `internal/apiclient/sse`: the decoder (no line cap,
  `ErrTruncated` on a cut frame, an `errs` channel end to end).
- **Gates**: 5.5b is the import-TOKEN awk (a decoy comment cannot hide a
  violation; `apiconformance` allowed in `_test.go` only); 1.1's
  exclusion narrowed to `gen.go` (the decoder is budgeted); 5.5a′ admits
  the suite's `Stat`; go-rules 5.5/5.6.
- **Reviews**: G1 (plan) 6 P1 → lifecycle split out to `cli-lifecycle`;
  G2 (DoD) 1 P1 (`watch` printed `context canceled` for an unreachable
  daemon) / 15 P2 → all fixed. **`-race` found a real race** in `watch`'s
  idle hint (a timer callback outliving the command). `task verify`
  (stack stopped): every stage green, the suite under `-race` inside it,
  178 Playwright, budget **31.3 s** at the 32 s line.

## 2. Operator decisions (binding)

Unchanged: product/engine; D-U1…D-U7; D-T1…D-T6; D-P1–D-P6 + the D-P1
amendment. **Taken (operator, 2026-11-29: "go recommended")**:
cli-foundation **D-L1–D-L8** as recommended — lifecycle (`daemon
start|status`) is its own slice; the fixture recipe; the transport pieces'
homes (non-test `daemon.go`/`driver.go` + AGENTS.md; the 1.1 exclusion
narrowed to `gen.go`; the 5.5b tuple on the import token); the JSON
manifest with `clients:`; the 13 scenarios + 13 gaps; cobra now; exit
codes + the address fallback. **Earlier this session (operator, 2026-11-28:
"Apply all")**:
rail-peek **D-R1–D-R7** as recommended, with the apply amendments recorded
in its design.md header (scroll → re-anchor; → on the flyout; the rail CSS
stops at the flyout's edge; the flyout renders only in the peeked ward's
`<li>`; `minUsableHeight` 200); client-conformance **D-C1–D-C6** as
recommended. The operator's own `.gitignore`/`AGENTS.md` edits were
committed on request (`c3628f5`).

## 3. Open items (prioritized)

1. **`cli-lifecycle`** — `zbot daemon start|status`. Its two known P1s
   (from cli-foundation G1): the daemon's `--home` is IGNORED by
   `uiPrefsHome()`/`distillationPath()` (`ZBOT_HOME` → `~/.zbot`), so the
   CLI must set `ZBOT_HOME` in the child's env; a detached child with piped
   stderr dies of SIGPIPE on its first log line — stdin → `/dev/null`,
   stderr → a log file the CLI owns, `--print-pid`. Plus the exe-dir
   extension lookup (`resolveVendored` gains the exe dir) and the fixture's
   cwd. The CLI is built on `internal/apiclient` under rule 5.5b.
2. **The gaps' contract-first change** (`CONTRACT_CHANGE=1`): the 13
   entries in `contracts/conformance-scenarios.json` — first the sync
   chat send's 502 `ChatExchange`-vs-`ProviderFailure` mismatch, the
   events endpoint's 404-that-is-200, the warden marker, the replay
   marker, the sessions cursor. Each removes a derivation from every
   client; the web client follows in the same change.
3. **The TUI slice** (Bubbletea + Lipgloss; the brief's stack) on
   `internal/apiclient` + `sse`, under 5.5b.
4. Small: the chat's analysis chip clips at the 360 px centre floor; the
   6 px separator's WCAG 2.5.8 status; **the budget gate at 31.3 s of 32**
   — the two new packages add ≈0 s to the budget gate (they skip) but
   ≈2 s of `-race` package floor to `task test`; a quiet-box rerun decides
   between "variance" and the operator's 33 s call.
5. Then: soak on `adk`, delete the legacy loop (closes F-26); S2
   `intent-contract-v2`, the routing sibling (D7–D9); the receipts regex
   false positive; the operator's `research-agent.example.md` `tools: []`;
   the tokenizer cache under `$HOME/.cache` (gap `tokenizer.cache-location`).

## 4. House rules (learned the hard way, again)

- **The fixture recipe for a throwaway daemon** (seven facts, probe-proven;
  `internal/apiconformance/daemon.go`): build with `CGO_ENABLED=1`; the
  config file is `<home>/config.yaml` (NOT `config/config.yaml`) and
  STRICT — `engine: eino` is mandatory; pin `wards.vault_root` (the default
  is the operator's Documents); the embedded core loads its OFFICIAL `fts`
  extension from `~/.lbdb/extension/<ver>/<platform>/fts/` — a fake `HOME`
  must be seeded from it (`task setup:chitta` is the prerequisite; an
  empty fake HOME fails with "fts is an official extension"); the vendored
  preload walks `third_party/ladybug-ext` relative to the CWD — start the
  daemon from `backend/`; the tokenizer cache follows `HOME`
  (`$HOME/.cache/tokenizer`), not `XDG_CACHE_HOME`; stop = cancel streams →
  SIGTERM → wait → SIGKILL (an open stream makes `Shutdown` time out and
  the daemon exit 1).
- **The budget gate runs WITHOUT `-race`**; `task test:backend` and now
  `task test:conformance` have it. Run `task verify` with the stack
  STOPPED — but kill it with a pattern that cannot match your own shell
  (`pgrep -f "zbot-suite-probe\.[A-Za-z0-9]+/zbotd"`-style; a bare
  `pkill -f` on the literal pattern killed the tool shell: exit 143).
  Restart: `cd backend && setsid nohup env CGO_ENABLED=1 ~/go/bin/air -c
  .air.toml > /tmp/air.log 2>&1 < /dev/null &` and `cd frontend && setsid
  nohup pnpm dev > /tmp/vite.log 2>&1 < /dev/null &`.
- **`scripts/backend-gates.sh` calls bare `task`** — `~/go/bin` on PATH.
  Every backend Taskfile task needs `dir: backend` (`test:conformance`
  forgot it; verify caught it). **`go build ./cmd/x/` without `-o` drops a
  binary in the cwd** — `backend/zbot` appeared; never commit it
  (`backend/zbotd` is the only tracked artifact).
- **errcheck's `check-blank` flags `_, _ = f()` too** — handle the error
  (`if _, err := fmt.Fprintln(w, …); err != nil { return err }`), and
  `case <-ch:` on an `error` channel is a discard: receive it by name.
  errorlint wants `%w` whenever the arg is an error — branch on nil first.
- **Any suite with goroutines runs under `-race`** — it found `watch`'s
  idle-hint race. **`Timer.Stop()` returns false for BOTH "fired" and
  "already stopped"** — never build a wait on it; a goroutine selecting on
  a signal / timer / ctx is the honest shape, and the command waits for it
  before returning (a caller reads its writers the moment RunE returns).
- **Rule 5.5b matches the import TOKEN** — the awk in the script; negative
  tests plant a decoy trailing comment, a non-test import of the suite, a
  one-line aliased import. A hand-written package inside a generated
  subtree needs rule 1.1's exclusion narrowed to the generated FILE.
- **The generated client's `…WithResponse` variant of a stream does
  `io.ReadAll`** — streams use the raw `Client` method + `sse.Stream`,
  with the status and content type checked BEFORE decoding; a stream's
  terminal error goes to an `errs` channel, never a discard. The streaming
  chat send shares `/api/chat/send` (selected by `Accept: text/event-stream`).
- **Two-sided coverage is per `clients:`** — the web client never calls
  `health`, `sessions.get`, the sync send; a tag on a cli-only id is a
  ledger of partial coverage (the manifest's `web_note` says so). The
  manifest is JSON (bare Node parses it; YAML would be a dependency).
- **Spec deltas assert only what the handler does** (G1 found two
  over-assertions in cli-foundation's predecessor plans); **a flyout that
  is a DOM child of a container inherits its CSS** (rail-peek: scope with
  `:not(:global(.flyout) …)`); **Playwright 1.65's `toBeFocused` is
  `activeElement === node && document.hasFocus()`**; **step time with
  `page.clock`**, never around axe; **the harness stubs preferences PUTs
  inside the page** — assert `window.__prefPuts`, baseline after the
  toggle's own save.
- `openspec validate <name> --strict` takes the name positionally;
  requirement text ≤ 500 chars. Reviewers are read-only with NO shell:
  diffs to `/tmp/*.diff` (regenerate after the last edit; untracked files
  need `git add -N`), SUPPLY the command output they ask for. Expect a G1
  (plan) and a G2 (DoD) round; the DoD round catches stale task text,
  doc-name drift and unverified claims. A commit message's counts must be
  taken from the archived spec, not the delta.
- Frontend: three-tier colours (`tests/unit/no-literal-colours.test.ts`);
  `node --test` needs `.ts` extensions in unit-tested modules' own
  imports. `backend/zbotd` is a TRACKED 40 MB artifact: never commit a
  rebuild. **Stage explicitly** — never `git add -A`. Push when the
  operator says.

## 5. Key files

```
openspec/changes/archive/2026-11-28-cli-foundation/{proposal,design,tasks,findings,signoff}.md + specs/cli/spec.md
backend/internal/apiconformance/{daemon,driver,scenarios,proc_unix,proc_windows}.go + scenarios_test.go + testdata/config.yaml   # the suite
backend/internal/apiclient/sse/sse.go; backend/cmd/zbot/{main,root,api,commands}.go + *_test.go                                       # the decoder + the CLI
contracts/conformance-scenarios.json; frontend/tests/unit/conformance-coverage.test.ts; frontend/tests/*.spec.ts (@scenario: tags)
Taskfile.yml (test:conformance, dir: backend, -race); scripts/backend-gates.sh (1.1 :80 gen.go, 5.5a′, 5.5b awk)
docs/development/{cli.md,go-rules.md (1.1, 5.5, 5.6),ui-preferences.md}; backend/AGENTS.md; docs/product/product-context.md
openspec/specs/{cli,desktop-shell (16 req),api-contract (27 req)}/spec.md
frontend/src/app/{WardPeek.svelte,rail-peek-rules.ts,Sidebar.svelte}; frontend/src/app/{layout-rules,layout.svelte,preferences.svelte,appearance}.ts
openspec/changes/archive/2026-11-28-{rail-peek,client-conformance,workspace-panels,workspace-themes,ui-preferences}/
docs/architecture/frontend-shell.md; frontend/AGENTS.md
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: cli-foundation SHIPPED and archived (the client conformance
suite against a real daemon in a throwaway home; cmd/zbot's observe
commands; the manifest with 13 parity gaps; two-sided coverage as tests),
after rail-peek and client-conformance; the binding decisions, the open
items, the house rules (the seven-fact fixture recipe among them), the
file map.

First: propose `cli-lifecycle` (openspec propose) — `zbot daemon
start|status` on internal/apiclient under rule 5.5b, with its two known
P1s handled (set ZBOT_HOME in the child's env — the daemon ignores --home
for ui.yaml/distillation; a detached child's stderr goes to a log file the
CLI owns, never a pipe) and the exe-dir extension lookup in
resolveVendored. Then propose the gaps' contract-first change
(CONTRACT_CHANGE=1) from contracts/conformance-scenarios.json.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L1–D-L8) are not
re-asked. Watch the budget gate: 31.3 s of 32 on the last verify — a
quiet-box rerun decides; 33 s is my call. Stage files explicitly — never
`git add -A`. Push only when I say.
```
