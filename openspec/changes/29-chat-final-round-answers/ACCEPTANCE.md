# 29 — acceptance

Each AC was run on a clean detached worktree of `main` (`e02e3c2`) with only
the new test file copied in, before the fix existed; then on the branch.
`pass` runs `go test -race -count=1` in the named module dir and greps the
`^--- PASS:` line of each named test.

```bash
pass() ( cd "$1" && go test -race -count=1 -run "^(${2// /|})$" . 2>&1 | grep -E "^--- PASS: (${2// /|}) " ; )
```

## AC1 — a final-round tool call still answers

```bash
pass daemon/chat TestSendFinalRoundToolCallStillAnswers TestSendStreamFinalRoundToolCallStillAnswers && echo "AC1 MET"
```

## AC2 — the spent answer closes the send

```bash
pass daemon/chat TestSendFinalRoundSpentAnswer && echo "AC2 MET"
```

## AC3 — a preamble is not the answer

```bash
pass daemon/chat TestSendFinalRoundTextWithTheCallIsNotTheAnswer && echo "AC3 MET"
```

## Each one FAILED on `main` first

| AC | On `main` | Exit |
|---|---|---|
| AC1 | as copied: `chat_test.go: undefined: roundsSpentAnswer` (build); with a stub constant: `send: chat: tool rounds exhausted` | 1 |
| AC2 | as copied: the same build failure; with the stub: `send: chat: tool rounds exhausted` | 1 |
| AC3 | as copied: the same build failure; with the stub: `send: chat: tool rounds exhausted` | 1 |

`chat: tool rounds exhausted` is the error the owner's Quick Chat showed.

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 29.2 the final round carries the note | the note removed from the request | `the final round's request does not end with the note` |
| 29.2 a final-round call is not executed | the call falls through to execution | `the final round's tool call leaked into the transcript` |
| 29.2 the model is told once before the spent answer | spent at the first final-round call | `the send must end with the answer` |
| 29.2 a preamble is not the answer | text riding the first final-round call becomes the answer | `a preamble became the answer` |
| 29.2 the spent answer is written | an empty answer instead | `the send must end with the spent answer` |

Each restored byte-identical (`cmp`); the package green after.
