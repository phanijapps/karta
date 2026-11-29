# Tasks

## 0. Decisions (operator) — D-M1…D-M6 in design.md

- [ ] 0.1 Decided (operator): D-M1…D-M6 as recommended, or amended here —
  scope (start|status; no stop), the child's env rule (ZBOT_HOME with
  --home, nothing without), detached on POSIX requires --home (the log),
  readiness/timeout semantics (never kill on timeout), the exe-dir
  lookup order, the test plan. Verify: the taken wording recorded here
  and in design.md.

## 1. The daemon's exe-dir extension lookup

- [ ] 1.1 `chitta/internal/ladybug/db.go`: `resolveVendoredFrom(exeDir,
  file)` with the order ExtensionDir → cwd walk → `<exe>/third_party/
  ladybug-ext` → `<exe>/../third_party/ladybug-ext`; `resolveVendored`
  calls it with the executable's directory. Verify: a unit test on a temp
  tree pins the order; `task test:chitta:ladybug` green; `task
  gates:backend` OK.

## 2. The fixture's exported helpers

- [ ] 2.1 `internal/apiconformance`: export `BuildDaemon(ctx, tb)` and
  `SeedFakeHome(fakeHome) error`; the fixture uses them. Verify: the suite
  green; AGENTS.md's entrypoints updated.

## 3. `zbot daemon start|status`

- [ ] 3.1 `cmd/zbot/lifecycle.go` + `proc_unix.go` / `proc_windows.go`:
  `daemon start` per D-M2/M3/M4 (args/env matrix; detached = Setsid +
  stdin /dev/null + stdout/stderr appended to `<home>/zbotd.log`, requires
  `--home`; `--foreground` attached with Ctrl-C → SIGTERM; `--timeout`;
  the pid printed; the timeout message with the log tail, exit 1, nothing
  killed); `daemon status` (= health, exit 1 when unanswered). Verify:
  unit tests over the env/args matrix, the log-path rule, the Windows
  message and the timeout message's shape; `GOOS=windows go vet`.
- [ ] 3.2 The opt-in lifecycle tests per D-M6 (foreground + cancel;
  detached + status + log + SIGTERM; the fresh home on the default bind,
  skipped when 8787 is taken; `--home` reaches every file incl. `ui.yaml`
  with the operator's `~/.zbot/config` unchanged). Verify:
  `ZBOT_CONFORMANCE=1 go test -race ./cmd/zbot/` green; `task
  test:conformance` green.

## 4. Docs

- [ ] 4.1 `docs/development/cli.md` (the lifecycle commands, the log,
  the `--home` rule, `--daemon`, stopping by pid); `backend/AGENTS.md`
  ("Clients Are Contract-Only" gains the log carve-out sentence);
  `cmd/zbot/AGENTS.md` (the lifecycle entrypoints). Verify: the commands
  run as written.

## 5. Final gate (integration only)

- [ ] 5.1 `task lint:backend`, `task gates:backend`, zbot-reviewer
  (terra); every P0/P1 fixed, P2s dispositioned in findings.md.
- [ ] 5.2 `task verify` with the dev stack stopped (restart after); no
  `CONTRACT_CHANGE`. Verify: green, or the exception in signoff.md.

## Workflow follow-up

- `openspec archive cli-lifecycle -y`; audit `cli` (MODIFIED + ADDED);
  `openspec validate --specs`. Then the gaps' contract-first change, then
  the TUI. Update `docs/SESSION-HANDOFF.md`. Stage explicitly; push only
  when the operator says.
