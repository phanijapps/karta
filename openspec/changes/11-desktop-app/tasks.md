# Tasks

A thin shell with a thick obligation: nothing of the daemon moves, and the
window must never be the reason the tree stops being headless-testable.
Per commit: the touched units green; the oracles are `task gates`,
`task test:desktop` (the sidecar tests and the real-product run) and the
operator's own eyes on the window.

## 1. The module and the process manager

- [x] 1.1 Worktree. `desktop/` as module `zbot/desktop` (go.mod with
  `github.com/wailsapp/wails/v3 v3.1.0`, `replace zbot/daemon => ../daemon`
  like the other clients). **Not a `go.work` member** — measured during
  1.1: with it in the workspace, MVS selects a charmbracelet/x/ansi →
  clipperhouse/displaywidth pair that does not type-check here, breaking
  the cross-module deadcode run for every other module. go.work and the
  dev-workspace spec record it; `desktop/AGENTS.md` and `desktop/sidecar/AGENTS.md`
  saying what lives where and why it is a client.
- [x] 1.2 `desktop/sidecar` — plain Go, no cgo, no Wails: `Start(ctx, Spec)`
  resolves the binary (beside the executable, `-daemon` override), starts
  it with `-home`, passes its output through to the shell's stderr while
  keeping the last lines; `WaitReady(ctx)` polls `apiclient.GetHealth` until
  200 or the deadline and returns the address; `Stop()` is `SIGTERM`, a
  10 s wait, `SIGKILL`, reaps, idempotent. Errors name the binary, the
  deadline and the last output lines.
- [x] 1.3 The sidecar's tests (`-tags nogui`), with a fake daemon that is
  the test binary re-executed (`KARTA_FAKE_DAEMON=1`): ready → address;
  never ready → timeout error with the output; Stop reaps and is
  idempotent; the child gets the `-home` the shell was given.

## 2. The window

- [x] 2.1 `desktop/main.go` behind `//go:build !nogui` (+ a `nogui` stub
  that says how to build the window): flags `-home`, `-daemon`,
  `-timeout` parsed before anything GUI; `application.New` with one
  webview window (Karta, 1440×900, min 1024×700) showing an inline
  "Starting Karta" page; on readiness `SetURL(address)`; on failure an
  inline page with the error and how to run the product from a terminal.
- [x] 2.2 Shutdown owned: window close and `SIGINT`/`SIGTERM` both call
  `Stop` before the process exits; `ApplicationShouldTerminateAfterLastWindowClosed`.
- [x] 2.3 `task build:desktop`: `build:agent-jk` (UI embedded) then
  `go build -tags $(DESKTOP_TAGS)` into `desktop/bin/`, the product copied
  beside the shell; `DESKTOP_TAGS ?= gtk3` with the prerequisite comment.

## 3. The rules and the tasks

- [x] 3.1 `scripts/gates.sh` rule 6.5: desktop's production closure under
  `zbot/` is exactly `zbot/desktop` + `zbot/daemon/apiclient`; nothing
  imports `zbot/desktop`. Plant-falsified both ways (a shard import under
  desktop; a desktop import elsewhere), fail-closed on `go list` error and
  empty closure.
- [x] 3.2 `scripts/hygiene-gates.sh`: MODULES += `desktop`; the lint row
  lints desktop with the tag (a run without the headers fails closed, never
  counts zero); panics exempts `desktop/main.go` by name; deadcode measures
  from the `karta` root too.
- [x] 3.3 Taskfile: `build:desktop`, `test:desktop` (`go test -race -tags
  nogui ./...` then the env-gated real-product run), `lint:desktop`; `lint`,
  `verify` and the test/LOC/AGENTS.md gates cover the module.
- [x] 3.4 `go-rules.md` 6.5; root `AGENTS.md` map (`desktop/` landed) and
  Verification (the placeholder replaced by `build:desktop` +
  `test:desktop`); README "Run it" gains the window.

## 4. The record

- [x] 4.1 The real-product run (`KARTA_DESKTOP_CONFORMANCE=1`, inside
  `test:desktop`): the sidecar starts the real `agent-jk` in a throwaway
  home, `/healthz` → address, `GET /` serves the embedded shell, `Stop`
  returns after exit and the port is closed. Prints `desktop conformance: ok`.
- [x] 4.2 Spec delta `desktop-app` validated **2026-12-06:** the one-shot printed `ALL ACS MET` (exit 0, 15 min 08 s) on `182f0dc` — five ACs then `task verify` with `build:desktop` + `test:desktop` inside.; the AC one-shot prints
  `ALL ACS MET` on `task verify`.
- [x] 4.3 Each AC verified to FAIL first **2026-12-06:** each AC's block FAILED alone on `main`@`415e18d` (recorded in ACCEPTANCE.md) and PASSES on the branch; three AC forms amended from running them (ACCEPTANCE.md). The operator path was also run for real under Xvfb: the window started the product in a throwaway home, `/healthz` 200 after ~1 s, `GET /` served the shell, exactly one `karta` and one `agent-jk`, SIGTERM → both gone, port closed; a root-window capture shows the product's UI rendered in the window., then pass (ACCEPTANCE.md).

## 5. Review and hardening

- [ ] 5.1 Read-only `zbot-reviewer` over the change scope; every P0/P1 fixed,
  each finding re-verified by running.
- [ ] 5.2 `task verify` green after the fixes.
