# 29 — acceptance

Each AC was run on a clean detached worktree of `main` (`e02e3c2`) with only
the two new test files copied in (`chat_test.go`, `chat_stream_test.go`),
before the fix existed; then on the branch.
`pass <module dir> <package> <tests…>` runs `go test -race -count=1 -v` and
greps the `^--- PASS: <name> (` line of each named test.

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — a final-round tool call still answers

```bash
pass daemon/chat . TestSendFinalRoundToolCallStillAnswers TestSendStreamFinalRoundToolCallStillAnswers TestSendFinalRoundCallWithStopReasonIsTold TestSendFinalRoundUsageRidesTheAnswer TestWithNote && echo "AC1 MET"
```

## AC2 — the spent answer closes the send

```bash
pass daemon/chat . TestSendFinalRoundSpentAnswer TestSendFinalRoundTextAfterTheNoteIsTheAnswer TestSendFinalRoundProviderFailureKeepsRows && echo "AC2 MET"
```

## AC3 — a preamble is not the answer

```bash
pass daemon/chat . TestSendFinalRoundTextWithTheCallIsNotTheAnswer && echo "AC3 MET"
```

## Each one FAILED on `main` first

| AC | On `main` | Exit |
|---|---|---|
| AC1 | as copied: `chat_test.go: undefined: roundsSpentAnswer` (build); with a stub constant: `send: chat: tool rounds exhausted` (sync), `stream send: chat: tool rounds exhausted` (stream), `a stray call with finish_reason stop became the answer`, `send: … exhausted` (usage) | 1 |
| AC2 | as copied: the same build failure; with the stub: `send: chat: tool rounds exhausted` ×2, `want the typed failure, got chat: tool rounds exhausted` | 1 |
| AC3 | as copied: the same build failure; with the stub: `send: chat: tool rounds exhausted` | 1 |

Every test exits 1 on `main` — all eight.

`chat: tool rounds exhausted` is the error the owner's Quick Chat showed.

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 29.2 the final round carries the note | the note removed from the request | `the retry carries 0 notes, want 1` |
| 29.2 the retry shows the dropped call refused (round 1) | the pair removed from the retry | `the retry carries 0 dropped calls, want 1` |
| 29.2 a stray call is a call whatever its finish reason (round 1) | decided by `finish_reason` again | `a stray call with finish_reason stop became the answer` |
| 29.2 text riding the last call is the answer (round 1) | the text replaced by the spent answer | `the text riding the call must be the answer` |
| 29.2 `withNote` never mutates the caller (round 3) | `request[0]` rewritten in place | `the caller's prompt was mutated` |
| 29.2 a final-round call is not executed | the call falls through to execution | `the final round's tool call leaked into the transcript` |
| 29.2 the model is told once before the spent answer | spent at the first final-round call | `the send must end with the answer` |
| 29.2 a preamble is not the answer | text riding the first final-round call becomes the answer | `a preamble became the answer` |
| 29.2 the spent answer is written | an empty answer instead | `the send must end with the spent answer` |

Each restored byte-identical (`cmp`); the package green after.

## Review round 1 (`zbot-reviewer`, read-only over fd2b83c)

No P0/P1; 6 P2, all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2-1 design D4 kept the guard, D1 said `==` | both rewritten: the dead guard is removed, the loop is terminal; `>=` on the final round and the retry | — |
| P2-2 a final-round call under `finish_reason: stop` became the answer | on the final round a call is a call whatever its finish reason | `TestSendFinalRoundCallWithStopReasonIsTold` |
| P2-3 the retry carried no new information | the retry's request alone shows the dropped assistant call answered by a `tool` message (`No tool can run now — answer in text.`) — a well-formed pair | `TestSendFinalRoundToolCallStillAnswers` (the pair asserted) |
| P2-4 test gaps | usage rides the answer row; text after the note is the answer; a provider failure on the final round keeps its typed failure and rows; the call count and the single note pinned | `TestSendFinalRoundUsageRidesTheAnswer`, `…TextAfterTheNoteIsTheAnswer`, `…ProviderFailureKeepsRows`, `…ToolCallStillAnswers` |
| P2-5 a trailing system message was an unverified provider assumption | the note rides the leading system message (the system prompt's last lines, or a leading system message when there is none) — the request shape every call already has | `…ToolCallStillAnswers` (position 0, role system, once) |
| P2-6 ACCEPTANCE precision | two test files named; the stream fatal line | — |

Not fixed (recorded): a store failure after an intent commits on a
non-final round still leaves an unpaired call — pre-existing, outside the
final round.

## Review round 2 (`zbot-reviewer`, read-only over f892d11)

Round 1 confirmed; no P0/P1; 4 P2, all fixed:

| Finding | Fix | Test |
|---|---|---|
| P2 the merged-into-prompt branch of `withNote` was untested | both shapes tested directly; the caller's prompt and request are not mutated | `TestWithNote` |
| P2 the note's presence on the first final round and its absence before the cap were unpinned | every request of a send is recorded and checked: none before the cap, exactly one on each final-round request, the dropped pair only on the retry | `TestSendFinalRoundToolCallStillAnswers`, `TestSendToolRoundCap` |
| P2 a stale pre-round-1 sentence in tasks 29.2 | removed | — |
| P2 (pre-existing) the package document named `cmd/zbotd/researchpath.go` | `boot/researchpath.go` | — |

## Review round 3 (`zbot-reviewer`, read-only over fada766 — closing)

Round 2 confirmed; no P0/P1; 2 P2, both fixed:

| Finding | Fix | Test |
|---|---|---|
| P2-1 the `AGENTS.md` path fix round 2 recorded was not in the tree (the edit was lost to an aborted script) | `daemon/chat/AGENTS.md:9` → `boot/researchpath.go` | — |
| P2-2 `TestWithNote`'s "not mutated" assertions could not fail (a struct copy and a slice header) | the request is kept in a variable and its element asserted; the plain request's element too | `TestWithNote` |
