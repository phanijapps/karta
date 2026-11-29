# Design

> Planning artifact. Decisions D-M1–D-M6 are RECOMMENDED; the operator
> takes them before apply, then they are recorded here as taken.

## Context (measured — file:line)

**The daemon's command line** is one flag: `-home` (`cmd/zbotd/main.go:52`);
its address comes only from `config.yaml` `server.address` (`:321`), so a
CLI cannot choose it — it can only EXPECT one. A fresh home bootstraps a
VALID config (`engine: eino`, `engine_loop: adk`, `server.address:
127.0.0.1:8787` — probe, 2026-11-28; `config/defaults.go:29`), so `daemon
start --home <empty>` works on first run. Two server files resolve the home
as `ZBOT_HOME` → `~/.zbot` and ignore `--home` (`ui_preferences_handlers.
go:32–41`, `distillation_handlers.go:17–24`); `config.ResolveHome` is flag →
env → `~/.zbot` (`config/resolve.go:23–33`). The daemon logs to stderr
after startup (`main.go:372`); a Go program dies of SIGPIPE on an
unhandled `EPIPE` on fd 1/2 (`os/signal` docs) — a detached child whose
stderr is the CLI's pipe dies on its first log line once the CLI exits.
SIGINT/SIGTERM are the daemon's graceful shutdown (`main.go:54–57,
365–369`). `resolveVendored` walks `third_party/ladybug-ext` relative to
the cwd (`chitta/internal/ladybug/db.go:486–489`), honoring `ExtensionDir`
first (`:480`), which nothing sets. The suite's fixture builds the daemon
with cgo into a temp dir and seeds a fake HOME from `~/.lbdb`
(`internal/apiconformance/daemon.go`); `task build` leaves the daemon at
`backend/zbotd` (a tracked artifact — never commit a rebuild).

## Goals / Non-Goals

**Goals:** start and check the daemon from the CLI without the two traps
(the ignored `--home`, the SIGPIPE); a daemon that starts from any cwd
when run from where `task build` puts it; the lifecycle proven by tests
that run the real daemon through the real command. **Non-Goals:**
`daemon stop` (no endpoint — SIGTERM the printed pid; gap
`daemon.shutdown`); the `chitta.extension_dir` key (gap
`daemon.extension-discovery`); a Windows detached mode; installing or
supervising the daemon (launchd/systemd units).

## Decisions — RECOMMENDED (operator to take)

- **D-M1 Scope.** `daemon start [--home DIR] [--daemon PATH] [--address
  URL] [--foreground] [--timeout 15s]` and `daemon status`. The binary is
  `--daemon`, else `zbotd` on `PATH`. `--address` is the address the CLI
  EXPECTS (the daemon's documented default bind unless given) — the
  daemon's own config decides where it listens.
- **D-M2 The child's environment — never re-implement a resolution
  rule.** With `--home`: pass `--home <dir>` AND set `ZBOT_HOME=<dir>`
  (the P1: two files honor only the env). Without it: set nothing; the
  daemon resolves flag → env → `~/.zbot` itself, and whatever `ZBOT_HOME`
  the operator has is inherited. `HOME` is left alone (the tokenizer cache
  and `~/.lbdb` are the operator's). cwd is inherited — plus D-M5 makes it
  not matter for `backend/zbotd`.
- **D-M3 Detached on POSIX.** `Setsid` (a new session), stdin →
  `/dev/null`, stdout + stderr appended to `<home>/zbotd.log` — the CLI's
  OWN redirection (the SIGPIPE P1). The home for the log: `--home` if
  given, else the daemon's resolution — which the CLI must not
  re-implement… so without `--home` the log goes to the daemon's stderr as
  the operator's environment routes it? No — a detached child with an
  inherited stderr that is a terminal pipe has the same SIGPIPE hazard
  when the terminal closes. Decision: detached mode REQUIRES `--home`
  (the log needs a home); `--foreground` works without one. The pid is
  printed. `--foreground`: attached, Ctrl-C → SIGTERM, the daemon's
  graceful shutdown, exit 130 after it exits. Windows: `--foreground`
  only (detached answers "unsupported on Windows; use --foreground").
  The one file the CLI creates under the home is that log (the spec's
  carve-out); it is read only for the timeout message.
- **D-M4 Readiness.** Poll `/healthz` at `--address` every 100 ms up to
  `--timeout`; success prints `zbotd <pid> at <address>` and exits 0;
  timeout prints the log's last 20 lines, says the process is still
  running with its pid, exits 1, and NEVER kills it (a slow start may
  still succeed; the operator decides). `status` = `health`'s output with
  exit 1 when unanswered.
- **D-M5 The exe-dir extension lookup.** `resolveVendored` becomes
  `resolveVendoredFrom(exeDir, file)` searched in order: `ExtensionDir`,
  the cwd walk (unchanged), `<exeDir>/third_party/ladybug-ext`,
  `<exeDir>/../third_party/ladybug-ext`; `resolveVendored` calls it with
  `os.Executable()`'s directory. `backend/zbotd` therefore starts from
  any cwd; `~/go/bin/zbotd` still does not (the config key is the gap).
  A unit test pins the order on a temp tree.
- **D-M6 Tests.** The suite's fixture exports `BuildDaemon(ctx, tb)` and
  `SeedFakeHome(fakeHome) error` (used by its own fixture too). In
  `cmd/zbot/lifecycle_test.go` (opt-in, `ZBOT_CONFORMANCE=1`): a temp
  home with `config.yaml` pinning a free port and `vault_root`, a seeded
  fake HOME, then (a) `daemon start --foreground` under a cancelable ctx
  — health answers, cancel → the daemon exits; (b) detached `daemon
  start` prints `zbotd <pid> at <address>`, `status` is healthy, the log
  file exists under the home, SIGTERM the pid → it exits; (c) a FRESH home
  (no config) with the default bind — skipped when something already
  listens on 8787 (the dev stack); (d) `--home` reaches every file: after
  a `PUT /api/ui/preferences` through the started daemon, `ui.yaml` is
  under the given home and the operator's `~/.zbot/config` entry count is
  unchanged. Unit tests (no daemon): the child's env/args matrix, the
  log path rule, Windows's message, the timeout message's shape.

## Risks / Trade-offs

1. **[A detached daemon outlives the terminal with no supervisor]** → by
   design for slice 1 (a desktop app's daemon); the pid is printed; `stop`
   is SIGTERM until an endpoint exists (gap).
2. **[The default bind collides with a running dev stack]** → the test
   for the fresh-home default is skipped when 8787 is taken; the operator
   passes `--address` or a config with another bind.
3. **[The exe-dir lookup changes a chitta package]** → the LadybugDB
   suite (`task test:chitta:ladybug`) keeps passing; `ExtensionDir` wins.
4. **[The log grows unbounded]** → no rotation in slice 1 (noted in the
   doc); the operator's logrotate can take the path.
5. **[The `--home`-required-for-detached rule surprises]** → the error
   says why and points at `--foreground`.

## Migration Plan

Additive; the daemon change is a lookup order. Rollback = revert.
