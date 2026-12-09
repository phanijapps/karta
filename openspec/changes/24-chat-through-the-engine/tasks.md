# Tasks

Quick Chat through the engine's surface: under the einohand build the
lean exchange offers einohand's one tool. No contract change; chat keeps
its exchange. Per commit: the touched units green; every guard
plant-falsified (one "planted:" clause per task).

## 1. The surface

- [ ] 24.1 Worktree `factory/24-chat-through-the-engine` from `main`.
- [ ] 24.2 `zh/domain/tool.go`: `Result.ExecutedAs`; `daemon/chat`: the
  tool row and event record it when set. Measures: chat's
  `TestSendFacadeToolRecordsInnerName` (intent row keeps the wire name,
  tool row and event carry the capability). Planted: the chat change
  reverted (the row reads `bash`).
- [ ] 24.3 `engines/einohand/command_tool.go`: `NewCommandTool` over the
  engine's parse → dispatch path; refusals as text, failures as errors.
  Measures: `TestCommandToolDispatchesUnderInnerName` (hooks see the
  inner name; the result names it; the four refusal codes; a failing
  inner tool is an error). Planted: the facade calling the tool's `Exec`
  directly (hooks see `bash`, the test names it).
- [ ] 24.4 `daemon/boot`: `engineKit.chatTools`; `wireChatToolPlane`
  wraps the guarded set when set; `engine_einohand.go` mounts the command
  tool. Measures: `TestHandBuildMountsEinohand` (the chat tools are one
  `bash`), `TestDefaultBuildMountsEino` (nil — typed tools stand).

## 2. Proof

- [ ] 24.5 The conformance scenario `chat.one-schema-run` (DaemonOnly):
  a quick-chat exchange against a scripted loopback model — on the hand
  build every request carries exactly one definition and the help round
  is a `bash` tool row; on eino the exchange completes. The research
  scenario shares the model; `waitForProvider` checks the base URL (a
  listing of the same name from a closed fake was stale).
  Measures: both conformance runs pass. Planted: a second definition
  offered (the research plant already proves the model's count).
- [ ] 24.6 The real UI: a Quick Chat on the hand product in a throwaway
  home — the scripted model logs `tools=["bash"]` on both requests and
  the transcript holds the `bash` tool row with help's answer.

## 3. Documents and close

- [ ] 24.7 `daemon/chat/AGENTS.md` (the facade's row), `daemon/boot/AGENTS.md`
  (the kit hook), `engines/einohand/AGENTS.md` (the command tool), the
  root map's einohand line.
- [ ] 24.8 Read-only review; every P0/P1 re-verified by running; `task
  verify` green (both builds); the one-shot prints `ALL ACS MET`; each
  AC's FAIL on `main` recorded.
