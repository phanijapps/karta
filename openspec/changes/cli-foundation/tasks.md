# Tasks

## 0. Decisions (operator) — D-L1…D-L8 in design.md

- [ ] 0.1 Decided (operator): D-L1…D-L8 as recommended, or amended here —
  scope (foundation slice; TUI later), the real-daemon black-box suite
  (opt-in, in verify), the transport pieces' homes + the 5.5b tuple, the
  manifest beside the contract + two-sided coverage by title tags, the
  12 scenarios + 3 gaps, lifecycle (start/status; no stop), cobra now,
  exit codes. Verify: the taken wording recorded here and in design.md.

## 1. The SSE decoder

- [ ] 1.1 `backend/internal/apiclient/sse/`: `Decoder` over an `io.Reader`
  — frames of `{Event, Data, ID}`; comment lines, multi-line `data:`,
  keep-alives, a truncated tail (no partial frame emitted). Verify:
  `sse_test.go` on recorded frames (incl. one cut mid-write), green under
  `-race`; `AGENTS.md` for the package (rule 5.2).

## 2. The conformance suite

- [ ] 2.1 `contracts/conformance-scenarios.yaml` with the 12 scenario ids
  + titles + endpoints and the 3 gaps (design D-L4/D-L5). Verify: parses;
  ids unique (a unit check in 2.4).
- [ ] 2.2 `backend/internal/apiconformance/`: `Daemon` fixture (build
  `./cmd/zbotd` into a temp dir in `TestMain`; `config.yaml` with the
  free-port address and `wards.vault_root`; `ZBOT_HOME`; wait for
  `/healthz`; stop at the end; 3 retries on a fresh port), the `Driver`
  interface (`Do`, `Stream`), `GoClientDriver` over `internal/apiclient`
  + `…/sse`. Skipped unless `ZBOT_CONFORMANCE=1`. Verify:
  `ZBOT_CONFORMANCE=1 go test ./internal/apiconformance/ -run Fixture`
  starts and stops a daemon; the temp vault exists; the operator's
  `~/Documents/wards` mtime is unchanged.
- [ ] 2.3 One Go test per manifest scenario (design D-L5), each a
  subtest named by id; a `TestManifestCoverage` that fails on an id
  without a scenario. Verify: `ZBOT_CONFORMANCE=1 go test
  ./internal/apiconformance/` green; removing a scenario's subtest makes
  the coverage test fail (recorded in findings).
- [ ] 2.4 `Taskfile.yml`: `test:conformance` (`ZBOT_CONFORMANCE=1 go
  test -count=1 ./internal/apiconformance/ ./cmd/zbot/`), added to
  `verify` after `budget:backend`. Verify: `task verify` runs it; the
  budget gate's number is unchanged (the package skips by default).
- [ ] 2.5 Two-sided coverage: `@scenario:<id>` tags on the Playwright
  titles that cover the slice's ids (sessions list/state/transcript,
  preferences GET/PUT incl. 409, models list, health, wards, events
  open); `frontend/tests/unit/conformance-coverage.test.ts` parses
  `contracts/conformance-scenarios.yaml`, greps `tests/*.spec.ts` titles,
  fails on an untagged id or an unknown tag. Verify: the unit test fails
  when a tag is removed; passes on the tree.

## 3. `cmd/zbot`

- [ ] 3.1 Cobra root `zbot [--address URL] [--home DIR]` with the
  precedence flag → `ZBOT_ADDRESS` → the contract's loopback; the
  generated client built once; exit codes per D-L8. Verify: unit tests
  of the address resolution; `go build ./cmd/zbot/`.
- [ ] 3.2 Commands: `health`, `sessions list`, `sessions show <id>`
  (state + the transcript's last page), `sessions watch <id>` (the
  decoder over the raw stream; one line per frame; SIGINT → 130),
  `wards list`, `prefs get` — formatting only. Verify: `cmd/zbot`'s
  tests run the suite through the CLI's own client path
  (`ZBOT_CONFORMANCE=1 go test ./cmd/zbot/`); a recorded-frame test for
  `watch`'s output.
- [ ] 3.3 `daemon start [--foreground] [--daemon PATH]` (exec; detached
  via `Setsid`; prints the address once `/healthz` answers) and
  `daemon status`. Verify: a test starts the daemon through the command
  in a temp home and `status` reports healthy; `--foreground` runs
  attached until the context is cancelled.
- [ ] 3.4 `backend/cmd/zbot/AGENTS.md` (rule 5.2): responsibility
  (contract-only view), boundaries (rule 5.5b's allow-list; never a file
  under the home), entrypoints (the commands). Verify: the reviewer's
  content check.

## 4. Gates and rules

- [ ] 4.1 Rule 5.5b's allow-list as a tuple: `internal/apiclient` subtree
  in any file; `internal/apiconformance` only in `_test.go`. Verify:
  gates pass on the tree; negative tests — a `cmd/zz-probe` importing
  `internal/apiconformance` from a non-test file, and from a test file
  (allowed) — recorded in findings.
- [ ] 4.2 `docs/development/go-rules.md` 5.5 (the tuple; the suite's
  opt-in), 4.1 (the `apiconformance` exemption like `contracttest`);
  `backend/AGENTS.md` ("Clients Are Contract-Only" names the suite and
  the decoder; the CLI section). Verify: the text matches the gate.

## 5. Docs

- [ ] 5.1 `docs/development/cli.md` (operator): install, the commands,
  `--address`, the suite (`ZBOT_CONFORMANCE=1`), the manifest and how to
  tag a Playwright test. `docs/product/product-context.md`: the CLI's
  foundation slice exists (observe + lifecycle; the TUI is next).
  Verify: the commands in the doc run as written.

## 6. Final gate (integration only)

- [ ] 6.1 `task lint:backend`, `task gates:backend` (PATH with
  `~/go/bin`), zbot-reviewer (terra) with the diff + command output;
  every P0/P1 fixed, P2s dispositioned in findings.md.
- [ ] 6.2 `task verify` with the dev stack stopped (restart after); the
  conformance suite runs inside it; no `CONTRACT_CHANGE`. Verify: green,
  or the exception recorded in signoff.md.

## Workflow follow-up

- `openspec archive cli-foundation -y`; audit the new `cli` spec;
  `openspec validate --specs`.
- Slice 1 (the TUI) proposes on top; the gap list becomes a contract-first
  change (`CONTRACT_CHANGE=1`).
- Update `docs/SESSION-HANDOFF.md`. Stage explicitly; push only when the
  operator says.
