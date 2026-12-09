# Tasks

Quick Chat through the engine's surface: under the einohand build the
lean exchange offers einohand's one tool. No contract change; chat keeps
its exchange. Per commit: the touched units green; every guard
plant-falsified (one "planted:" clause per task).

## 1. The surface

- [x] 24.1 **2026-12-08:** worktree `factory/24-chat-through-the-engine` from `main`; each AC's FAIL on `main` recorded in `ACCEPTANCE.md`.Worktree `factory/24-chat-through-the-engine` from `main`.
- [x] 24.2 **2026-12-08:** `Result.ExecutedAs` (`json:"-"`); the chat exchange records it on the tool row and event, and — round 2 — the replayed tool message answers each call under the WIRE name the call used (`windowToChatMessages` maps call id → function name from the intent rows), so a provider never sees a mismatched pair. `TestSendFacadeToolRecordsInnerName` (two sends). Planted twice: the row back to the wire name; the replay naming the capability (`cce7ee8`, round 2).`zh/domain/tool.go`: `Result.ExecutedAs`; `daemon/chat`: the
  tool row and event record it when set. Measures: chat's
  `TestSendFacadeToolRecordsInnerName` (intent row keeps the wire name,
  tool row and event carry the capability). Planted: the chat change
  reverted (the row reads `bash`).
- [x] 24.3 **2026-12-08:** `NewCommandTool` over `resolveBash` — the ONE path a bash call takes, shared with the engine's `runBash` (round 2: no copy); a `Description` option so a plane says what IT can do (chat's description names the memory verbs, not wards or delegation); a lost durable write is logged, never silent. `TestCommandToolDispatchesUnderInnerName`. Planted: the facade calling the inner tool's `Exec` directly (`7264bc7`, round 2).`engines/einohand/command_tool.go`: `NewCommandTool` over the
  engine's parse → dispatch path; refusals as text, failures as errors.
  Measures: `TestCommandToolDispatchesUnderInnerName` (hooks see the
  inner name; the result names it; the four refusal codes; a failing
  inner tool is an error). Planted: the facade calling the tool's `Exec`
  directly (hooks see `bash`, the test names it).
- [x] 24.4 **2026-12-08:** `engineKit.chatTools`; `wireChatToolPlane` wraps the guarded set when set; `engine_einohand.go` mounts the command tool. `TestHandChatPlaneOffersTheCommandTool` (round 2: through the REAL plane — the exchange offers exactly one `bash`; `chatForTest` now hands the adopted kit to the plane), `TestHandBuildMountsEinohand`, `TestDefaultBuildMountsEino`. Planted: the plane returning the typed set (`b7045ce`, round 2).`daemon/boot`: `engineKit.chatTools`; `wireChatToolPlane`
  wraps the guarded set when set; `engine_einohand.go` mounts the command
  tool. Measures: `TestHandBuildMountsEinohand` (the chat tools are one
  `bash`), `TestDefaultBuildMountsEino` (nil — typed tools stand).

## 2. Proof

- [x] 24.5 **2026-12-08:** `chat.one-schema-run` (DaemonOnly) passes on both products; the research scenario shares the model; `waitForProvider` compares whole URLs (round 2: a prefix match was the staleness it was meant to catch) (`8669c9f`).The conformance scenario `chat.one-schema-run` (DaemonOnly):
  a quick-chat exchange against a scripted loopback model — on the hand
  build every request carries exactly one definition and the help round
  is a `bash` tool row; on eino the exchange completes. The research
  scenario shares the model; `waitForProvider` checks the base URL (a
  listing of the same name from a closed fake was stale).
  Measures: both conformance runs pass. Planted: a second definition
  offered (the research plant already proves the model's count).
- [x] 24.6 **2026-12-08:** the real UI on the hand product in a throwaway home: a Quick Chat exchange whose two requests the scripted model logged with `tools=["bash"]`, the transcript holding the `bash` tool row with help's answer; screenshot `/tmp/karta-hand/chat-web.png`.The real UI: a Quick Chat on the hand product in a throwaway
  home — the scripted model logs `tools=["bash"]` on both requests and
  the transcript holds the `bash` tool row with help's answer.

## 3. Documents and close

- [x] 24.7 **2026-12-08:** the three package documents and the root map's einohand line; round 2: the docs say what the UI does (the thread draws bubbles; the Work tab shows the step), the facade's description is stated, `chat.one-schema-run` is named where the suite is documented.`daemon/chat/AGENTS.md` (the facade's row), `daemon/boot/AGENTS.md`
  (the kit hook), `engines/einohand/AGENTS.md` (the command tool), the
  root map's einohand line.
- [x] 24.8 **2026-12-08:** `task verify` green on `ad6f99e` (`/tmp/ac24-verify4.log`, VERIFY_EXIT=0; 24 scenarios on each product, `chat.one-schema-run` among them); one-shot `ALL 5 ACS MET` on `ad6f99e`. Review: round 1 found 2 P1 (both fixed failing-test-first) and 9 P2 (all taken); round 2 found 0 P0/P1 and 5 P2 (all taken). One `task verify` run (`/tmp/ac24-verify3.log`) stopped on `zh/compose` `TestFailureIsStickyAndLeavesNothing` — a package 24 does not touch, untouched since change 10; 0 failures in 340 isolated reruns, a load-ordering race in that test (the state reads `Failed` before the effect's dispose runs) — left as a follow-up, not fixed inside 24.Read-only review; every P0/P1 re-verified by running; `task
  verify` green (both builds); the one-shot prints `ALL ACS MET`; each
  AC's FAIL on `main` recorded.
