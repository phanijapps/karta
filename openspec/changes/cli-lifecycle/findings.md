# Findings — cli-lifecycle

## G1 — adversarial review of the plan (zbot-reviewer, read-only, 2026-11-29)

No P0. Five P1, ten P2; every one fixed in the plan before apply.

| # | Sev | Finding (evidence) | Disposition |
|---|---|---|---|
| 1 | P1 | Readiness could report success with a dead pid, and "still running" for an exited process — a bind failure surfaces only through `errCh` after the "listening" line (`main.go:370–379`) | Fixed: refuse a busy address BEFORE spawning (through `API.Health`); a `Wait` goroutine's `done` checked between polls ("zbotd exited (status N)" + appended lines, exit 1); "still running" only if it is; spec scenarios "A daemon already answers" and "The daemon exits before it answers" |
| 2 | P1 | Foreground Ctrl-C could SIGKILL (`exec.CommandContext`'s default) and test (a) could not tell | Fixed: `exec.Command` never `CommandContext`; an explicit SIGTERM via `proc_unix.go`; test (a) asserts the REAPED exit status 0, 15 s bound |
| 3 | P1 | Test (d)'s "operator's `~/.zbot/config` unchanged" is vacuous under the fake HOME | Fixed: assert the env-less target (`<fakeHome>/.zbot` absent); the real-home snapshot stays as belt-and-braces |
| 4 | P1 | A failed detached test would leak a session-leader daemon and make the 8787 skip permanent and silent | Fixed: the printed pid group-killed from `t.Cleanup` BEFORE any Fatal-able assertion; the skip names what listens; reaped via `os.FindProcess(pid).Wait()` |
| 5 | P1 | The planned `ui.yaml` assertion in `cmd/zbot` would fail gate 5.5a′ | Fixed: `apiconformance` exports `UiPrefsFiles(home)`; the suite keeps the gate tight |
| 6 | P2 | "`task build` leaves `backend/zbotd`" is false — `go build ./...` discards | Fixed in D-M5, the proposal, tasks and (at apply) cli.md + the `--daemon` message |
| 7 | P2 | Resolve symlinks; skip the exe entries when `exeDir` is empty; the exe dir outranks the cwd walk (version-coupled) | Fixed: `EvalSymlinks`; the empty case pinned; the new order |
| 8 | P2 | A relative or `~` `--home` makes flag, env and log agree only by accident | Fixed: absolutized once; a leading `~` is a usage error |
| 9 | P2 | Appending makes "the last 20 lines" the previous run's | Fixed: `Stat` before `Start`; only this run's lines (+N earlier); 0o600 |
| 10 | P2 | Say how readiness polls (the typed client, never `http.Get`); never read `config.yaml` for the bind; foreground has no tail; "detached requires --home" is a usage error | Fixed: D-M4 |
| 11 | P2 | `SeedFakeHome(fakeHome) error` cannot skip; the fresh-home scenario needs a stated skip | Fixed: `SeedFakeHome(ctx, tb, fakeHome)` skips itself; the scenario says "where the daemon's setup step has been done" |
| 12 | P2 | `cmd/zbot`'s `TestMain` exits before `m.Run()` without `ZBOT_CONFORMANCE=1` — its unit tests NEVER run under `task test` (a defect in cli-foundation as shipped) | Fixed: in scope — the exit is dropped; each opt-in test skips itself |
| 13 | P2 | Two spec sentences over-constrain ("formatting of the contract's answers" vs the pid/log tail; the flag+env workaround written as the permanent rule) | Fixed: scoped to "commands that ask the daemon"; the home rule restated as the invariant |
| 14 | P2 | Test mechanics: zombies vs `kill(pid, 0)`; the operator's `ZBOT_HOME`/`ZBOT_ADDRESS` reaching the child; a `_windows.go` symbol in a Linux unit test | Fixed: reap with `Wait()`; `t.Setenv` clears both; the Windows message defined in `lifecycle.go` |

Parent's own pre-answers (the reviewer has no shell): the only
home-resolution paths besides `ResolveHome` are the two server files
(`ui_preferences_handlers.go:36–40`, `distillation_handlers.go:18–22`) —
the other `os.UserHomeDir` sites derive the vault default, the fastembed
cache and an MCP path, none the daemon home; `os.Executable()` resolves a
symlinked invocation on Linux (`/proc/self/exe`), macOS may not — hence
`EvalSymlinks`.
