# zbot (cmd/zbot)

Karta's terminal client — a **contract-only view** of the `zbotd` daemon
(cli-foundation): it reaches the daemon through the generated client
(`internal/apiclient`) and its SSE decoder (`internal/apiclient/sse`)
only, and formats what the contract answers. No derivation, no file under
the daemon's home, no read of the contract or the daemon's config for the
address (the fallback is the daemon's documented default bind, a constant
here).

- **Boundaries** (rule 5.5b, gated): imports of the backend module are
  limited to the `internal/apiclient` subtree (any file) and, in `_test.go`
  only, `internal/apiconformance` (the suite its tests run). External:
  cobra. The Bubbletea TUI is a later slice; lifecycle (`daemon
  start|status`) is `cli-lifecycle`.
- **Entrypoints**: `NewRootCmd()` — `zbot [--address URL]` (flag →
  `ZBOT_ADDRESS` → `127.0.0.1:8787`) with `health`, `sessions list|show|
  watch`, `wards list`, `prefs get`. `root.go` resolves the address and
  builds the client once; `api.go` is the `API` seam over the generated
  client (typed calls; `Stream` over the RAW method with the status +
  content-type check — never the `…WithResponse` variant, which reads the
  whole body); `commands.go` formats. Output goes to the command's writers.
- **Exit codes**: 0 ok · 1 daemon (`code: message` from a contract
  `Error`) or transport (`daemon unreachable at …`) · 2 usage · 130 Ctrl-C
  during `watch`.
- **Tests**: `root_test.go` (address precedence, usage errors),
  `commands_test.go` (a fake `API` drives every command), and
  `conformance_test.go` — opt-in (`ZBOT_CONFORMANCE=1`, `task
  test:conformance`): the manifest through the suite's driver, then the
  commands end to end against a throwaway daemon.
- Known gap this CLI lives with: `watch <unknown-id>` opens an empty
  stream like a quiet session (`events.unknown-session` in
  `contracts/conformance-scenarios.json`); it says so after 2 s.
