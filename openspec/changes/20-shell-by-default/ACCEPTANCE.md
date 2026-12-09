# Acceptance — 20-shell-by-default

Exactly five, each a command. Each FAILED on `main` before implementation
(recorded below); each must pass on the branch; the one-shot must print
`ALL ACS MET`.

`pass` runs the named top-level tests with `-race` and requires every
`--- PASS: <name> (` line (the module directory is the `pass` directory):

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

- [ ] **AC1 — A plain command runs.** Dispatched as `shell` in the
  session's scratch directory; `not_offered` without the capability; no
  `ward_required`.

```bash
pass engines/einohand . TestPlainCommandRuns TestPlainCommandWithoutTheCapability && echo "AC1 MET"
```

- [ ] **AC2 — `karta` from scripts.** Through the real bridge: an inner
  call runs under its name with the run's policy, is recorded as a
  `script:` row and a nested frame, is not replayed to the model; exit
  codes; a call after the run exits 4.

```bash
pass engines/einohand . TestKartaCallableFromScripts TestScriptCallsAreRecordedNotReplayed && echo "AC2 MET"
```

- [ ] **AC3 — The verbs and the texts.** Ward verbs, MCP verbs, refusals
  without change numbers, the shell-first description.

```bash
pass engines/einohand . TestWardVerbs TestMCPVerbs TestRefusalsNameThePresent TestBashDescriptionLeadsWithTheShell && echo "AC3 MET"
```

- [ ] **AC4 — The real product.** A research run on the hand build whose
  scripted model runs a plain command, `karta ward list`, then a script
  calling `karta help`: tool rows `shell` (×2) and `wards`, the help text
  through the real client and bridge, no refusal, no startup noise; and a
  Quick Chat exchange whose plain command runs as `shell` in the chat's run
  directory; every scenario passes.

```bash
( cd daemon && ZBOT_CONFORMANCE_TARGET=product-hand ZBOT_CONFORMANCE=1 go test -race -count=1 -v ./apiconformance/ > /tmp/ac20-4.log 2>&1 && grep -q -- '--- PASS: TestScenarios/research.shell-by-default' /tmp/ac20-4.log && grep -q -- '--- PASS: TestScenarios/chat.shell-by-default' /tmp/ac20-4.log && ! grep -q -- '--- FAIL: TestScenarios/' /tmp/ac20-4.log ) && echo "AC4 MET"
```

- [ ] **AC5 — The hand build's wiring, the ward step, the documents.** The
  research inventory offers `shell` and the ward tools; `karta ward use`
  through the engine path binds the session and a restart re-enters; the
  research kind's ward step names each engine's verb; the documents;
  the change validates.

```bash
( cd daemon && GOWORK=off CGO_ENABLED=1 go test -race -count=1 -tags einohand -v -run '^TestHandBuildOffersShellAndWardTools$|^TestHandWardUseBindsTheSession$' ./boot/ > /tmp/ac20-5.log 2>&1 && grep -q '^--- PASS: TestHandBuildOffersShellAndWardTools' /tmp/ac20-5.log && grep -q '^--- PASS: TestHandWardUseBindsTheSession' /tmp/ac20-5.log ) && pass shards/engine ./intent TestWardStepPerEngine && grep -q 'shell is the default' engines/einohand/AGENTS.md && grep -q '__karta' daemon/boot/AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 20-shell-by-default ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

Run against a clean detached worktree of `main` `f1a0ad6` with only the new
test files copied in; each command exactly as written:

| AC | On `main` | Exit |
|---|---|---|
| AC1 | `./shell_test.go:34:46: undefined: ShellInner` | 1 |
| AC2 | `./shell_test.go:34:46: undefined: ShellInner` | 1 |
| AC3 | `./shell_test.go:34:46: undefined: ShellInner` | 1 |
| AC4 | no `research.shell-by-default` / `chat.shell-by-default` in the hand build's scenarios | 1 |
| AC5 | `wardhosts_hand_test.go`: `undefined: newWardHosts`; `wardstep_kind_test.go`: `undefined: KartaWardStep` | 1 |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 20.2 a plain command runs | the plain branch back to a `ward_required` refusal | `the plain command did not run` |
| 20.3 script calls are recorded | the `script:` row not appended | `script rows = 0, want 1` |
| 20.3 the model never replays them | the `script:` skip removed from `compose` | `compose replayed a script row` |
| 20.3 the run's policy holds inside scripts | the bridge dispatching without the hook runner | `script output lacks "remember refused (3)"` — the blocked write ran |
| 20.4 `karta ward use` | the verb unmapped | `[not_available] `karta ward use` is not available in this build` |
| 20.5 refusals name the present | `arrives in change 22` again | `refusal 0 = "… arrives in change 22"` |
| 20.3 frames nest under the step | `ParentID` not set | `inner frame not nested under the shell step` |
| 20.6 the shell works without a ward | the run-directory fallback disabled | `shell: no active ward and no run directory` |
| 20.3 the bridge closes with the run | `closeBridge` not called | `the run's socket survived the run` |
| 20.4 the verbs are the product's names (round 1, P0) | `ward read` → `ward_read` again | `[not_offered] `ward_read` is not offered to this run` |
| 20.4 help reaches the ward verbs (round 1, P1) | the ward family back among the later ones | `karta help ward = [not_available] `karta ward` is not available in this build` |
| 20.3 distinct `script:<n>` ids under fan-out (round 1, P1) | the id read outside the lock | `WARNING: DATA RACE` at bridge.go |
| 20.3 a plane opens no bridge (round 1, P1) | the `events == nil` guard off | `chat shell = [tool_failed] the karta bridge did not start` |
| 20.6 the shim stays in the run directory (round 1, P1) | the shim written into the ward | `the shim was written into the ward …/wards/stock-analysis` |
| 20.7 an existing home's ward step (round 1, P1) | the migration skipped | `the unprefixed line was not carried` |
| 20.6 the chat model never sees a script row (round 1, P1) | the window's skip removed | `a script row reached the chat model: {Role:tool Content:{"items":[{"record":{"content":"INNER-SECRET"}}]}` |
| 20.3 in flight when the run ends (round 1, P1) | the post-dispatch re-check removed | `1 script row(s) landed after the run ended`; with the nil channel and the cancel removed too: `panic: send on closed channel` |
| 20.6 the local-only policy on ward_use/ward_create (round 2, P1) | the guard off | `call 1 on a non-local run = "ok:ward_use"` |
| 20.4 help knows mcp tools and the later families (round 2, P2) | the `mcp tools` help case removed; plan/goal back among the unknown | `karta help mcp tools = [not_available] …not a Karta command`; `karta help plan = karta plan commands this run may use:` |
| 20.3 a lost reply is the run ending (round 2, P2) | EOF read as a success | `a lost reply = 0, want 4` |

| 20.7 the migration keeps the owner's mode (round 3, P2) | the rewrite chmods 0644 | `the rewrite changed the mode to -rw-r--r--` |

Each restored byte-identical (`cmp`); the touched packages green after.
Three guards are defence the tests cannot single out deterministically and
are recorded, not planted: the record under the bridge's lock (round 2;
its observable — nothing lands after the run — is falsified by the
re-check plant above), `execInner`'s early return when the run ended
between the pre-hook and the tool and the post-hook skip (round 3: a
window of microseconds between the cancel and the close), and the race
path in `bridgeFor` (round 3: unreachable today — tool calls run
serially — and made moot by each bridge owning its socket's name).
