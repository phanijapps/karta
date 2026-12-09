# Acceptance — 24-chat-through-the-engine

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

- [ ] **AC1 — The chat exchange records what ran.** A facade tool's inner
  name lands on the tool row and the event; the intent row keeps the
  wire name.

```bash
pass daemon ./chat TestSendFacadeToolRecordsInnerName && echo "AC1 MET"
```

- [ ] **AC2 — The command tool dispatches under inner names.** Hooks see
  them; the result names them; refusals are text.

```bash
pass engines/einohand . TestCommandToolDispatchesUnderInnerName && echo "AC2 MET"
```

- [ ] **AC3 — Wired by the build.** The hand build's chat plane offers
  one `bash` tool over the guarded set; the default build keeps its
  typed tools.

```bash
( cd daemon && GOWORK=off CGO_ENABLED=1 go test -race -count=1 -tags einohand -v -run '^TestHandBuildMountsEinohand$' ./boot/ 2>&1 | grep -q '^--- PASS: TestHandBuildMountsEinohand' && GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run '^TestDefaultBuildMountsEino$' ./boot/ 2>&1 | grep -q '^--- PASS: TestDefaultBuildMountsEino' ) && grep -q 'chatTools' daemon/boot/engine_einohand.go && ! grep -q 'chatTools =' daemon/boot/engine_eino.go && echo "AC3 MET"
```

- [ ] **AC4 — The chat proof on both products.** Quick Chat against a
  scripted model: one definition per request on the hand build; the
  exchange completes on eino.

```bash
( export PATH="$HOME/go/bin:$PATH"; task test:conformance:product >/tmp/ac24-4a.log 2>&1 && task test:conformance:product-hand >/tmp/ac24-4b.log 2>&1 ) && grep -q '^ok' /tmp/ac24-4a.log && grep -qE '^\s+--- PASS: TestScenarios/chat.one-schema-run' /tmp/conformance-product-hand.log && echo "AC4 MET"
```

- [ ] **AC5 — The documents and the record.** The three package
  documents name the facade; the change validates.

```bash
grep -q 'ExecutedAs' daemon/chat/AGENTS.md && grep -q 'NewCommandTool' engines/einohand/AGENTS.md && grep -q 'chatTools' daemon/boot/AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 24-chat-through-the-engine 2>&1 | grep -q 'is valid' ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

Run against a clean checkout of `main` `f7983ec`, each command exactly
as written; nothing printed on failure:

| AC | On `main` | Exit |
|---|---|---|
| AC1 | `TestSendFacadeToolRecordsInnerName` does not exist — no `--- PASS:` line | 1 |
| AC2 | `TestCommandToolDispatchesUnderInnerName` does not exist | 1 |
| AC3 | `grep -q 'chatTools' daemon/boot/engine_einohand.go` finds nothing | 1 |
| AC4 | both conformance runs pass on `main`, but `/tmp/conformance-product-hand.log` has no `chat.one-schema-run` subtest | 1 |
| AC5 | `grep -q 'ExecutedAs' daemon/chat/AGENTS.md` finds nothing | 1 |

## Plants (each restored byte-identical)

| Guard | Plant | What failed |
|---|---|---|
| 24.2 the exchange records what ran | back to the wire name on the row | "tool row names the capability that ran" |
| 24.2 the replay answers the call under the call's name (round 2, P1) | `windowToChatMessages` maps no wire names | "the replayed tool message names \"memory_remember\"; the paired call is bash" |
| 24.3 the facade runs the seam | the facade calling the inner tool's `Exec` directly | the result names `bash`, no hook ran |
| 24.4 the plane follows the kit (round 2, P2) | `wireChatToolPlane` returning the typed set | `TestHandChatPlaneOffersTheCommandTool`: the chat exchange offered the eight typed tools |
