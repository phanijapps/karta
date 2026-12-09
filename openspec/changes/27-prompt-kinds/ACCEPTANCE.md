# Acceptance — 27-prompt-kinds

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

- [ ] **AC1 — A kind renders as tags, in order, fail-closed.** Load,
  order, required, engine-namespaced skip, dynamic skip, dynamic-only, and
  every typed error.

```bash
pass shards/engine ./sysprompt TestKindRender TestKindErrors && echo "AC1 MET"
```

- [ ] **AC2 — The research kind through the wrapper.** A root run's prompt
  is the research kind with `<context>`, `<task_analysis>`,
  `<ward_step>`, `<skills>` in the kind's order; an agent-named run gets
  the dynamic sections only.

```bash
pass shards/engine ./intent TestResearchKindThroughTheWrapper TestAgentRunGetsDynamicSectionsOnly && echo "AC2 MET"
```

- [ ] **AC3 — Quick Chat is one system message.** The chat exchange's
  system message is the quick-chat kind with `<context>` from recall.

```bash
pass daemon ./chat TestQuickChatKindOneSystemMessage && echo "AC3 MET"
```

- [ ] **AC4 — The analyst's kind.** The plan protocol comes from
  `intent-plan.md`; absent, the embedded paragraph.

```bash
pass shards/engine ./intent TestAnalystKindPlanProtocol && echo "AC4 MET"
```

- [ ] **AC5 — Seeds, migration, the documents.** The kinds and the plan
  protocol seed write-once; a retired `system_prompt:` key is translated
  once and noticed; the documents name the kinds; the change validates.

```bash
pass shards/engine ./config TestPromptKindsSeed TestRetiredSystemPromptKeyTranslated && grep -q 'prompt kinds' AGENTS.md && grep -q 'config/prompts/kinds' daemon/boot/AGENTS.md && grep -q 'quick_chat' daemon/chat/AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 27-prompt-kinds ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

Run against a clean detached worktree of `main` `23f3f4b` with only the test
files copied in; each command exactly as written:

| AC | On `main` | Exit |
|---|---|---|
| AC1 | `sysprompt/kinds_test.go:47:13: undefined: LoadKind` | 1 |
| AC2 | `intent/wrapper_test.go:84:73: undefined: sysprompt.Inputs` | 1 |
| AC3 | `chat/chat_test.go:311:6: svc.SetPromptComposer undefined` | 1 |
| AC4 | `intent/wrapper_test.go:84:73: undefined: sysprompt.Inputs` | 1 |
| AC5 | `FAIL zbot/shard/engine/config [setup failed]` (the seeds do not exist) | 1 |

## Measured (static, by construction)

Counted from the seeded prompt files (role 145, soul 108, os-linux 105,
tools 395, method 521, research-protocol 251 words); a tag pair costs
about as many bytes as the `## Heading` it replaces:

| Kind | Before (`main`) | After (seeded kinds) | Why |
|---|---|---|---|
| quick_chat | 1,274 words | **879** | `tools.md` (delegate_agent brief guidance) has no place in a chat exchange |
| research, eino build | 1,525 words | 1,525 | the same sections; `tools` becomes `eino.tools` |
| research, einohand build | 1,525 words | **1,130** | `eino.tools` skipped: the hand build offers no typed tools |

The three-task live comparison (quiz, the morning chat, a finance
research) is the owner's to run on their provider; its procedure: the
same goal under `main`'s prompt and under the kinds, comparing task
success, blind voice ratings, total input tokens and p95 latency.

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 27.2 a section for another engine is skipped | the `engine.` prefix ignored | `kind "quick_chat" section "roster": input $roster has no supplier` (the hand build saw eino's section) |
| 27.2 a required section must resolve | the required check removed | `rendered nothing` instead of `required file config/prompts/nosuch.md is missing` |
| 27.2 a listed input needs a supplier | the missing supplier skipped | `err = <nil>` |
| 27.2 dynamic-only | `DynamicOnly` ignored | the agent run carried `<role>` |
| 27.3 every input supplied, analysis or not | `promptInputs` without the empty base | `RunGoal: … input $task_analysis has no supplier` on a bypassed run (two tests that ranged a nil channel hung first — they now fail at once) |
| 27.5 the plan protocol is a file | the snapshot read disabled | `system =` without the owner's text |
| 27.6 write-once | an existing file replaced on publish | `without the marker an edited kind was overwritten` |
| 27.2 Quick Chat advertises on eino (round 1, P1) | the seeded quick_chat without `eino.roster` | `quick_chat.yaml lacks "- eino.roster: $roster"` |
| 27.2 a value that is not a stem is an error (round 1, P2-1) | the stem check disabled | `required file config/prompts/Role.md is missing` — a near-stem read as a file |
| 27.2 `!` on an input (round 1, P2-3) | the parse-time rule removed | `input $recall has no supplier` instead of the parse error |
| 27.3 an all-dynamic kind serves agent runs (round 1, P2-5) | the pre-check without `DynamicOnly` | `rendered nothing` on an agent run |
| 27.5 a broken kind degrades (round 1, P2-7) | the fallback removed | `Analyze: kind intent_analysis: broken` |
| 27.6 an untranslatable selection fails by name (round 1, P2-9) | the generated-kind parse skipped | `… must fail naming system_prompt: <nil>` |
| 27.6 an absent key is the default (round 1, P2-10) | zero ≠ default | `an absent key is the default selection` |
| 27.2 text only after `|` (round 2, P2-10) | a plain multi-word value accepted as text | `err = <nil>` where "text goes after" was owed |
| 27.5 the degrade is reported (round 2, P2-2) | the hook not called | `the degrade must be reported, got []` |
| 27.6 both kinds parsed before anything is written (round 2, P2-1) | the pre-write check removed | `… must fail naming system_prompt: <nil>` (files written) |
| 27.6 the retired order (round 2, P2-4) | — | pinned: protocol precedes method, as before |
| 27.4 an empty roster leaves no empty tag (round 2, P2-11) | the whole section kept | `"<roster>\n\n</roster>"` left in the prompt |

| 27.2 null/bool/int are not values (round 3, P2-7) | the scalar-tag check disabled | `err = <nil>` where "needs a value" was owed |
| 27.2 text only after `\|`, even one word (round 3, P2-8) | the literal branch after the stem rule | `a \| block is text: "<role>…"` (the note section lost) |
| 27.2 one document per kind (round 3, P2-7) | the second-document check removed | `err = <nil>` where "one document" was owed |
| 27.4 no persona-less exchange (round 3, P2-10) | the empty-prompt guard removed | `a prompt that strips to nothing must fail the exchange: <nil>` |

Each restored byte-identical (`cmp`); the touched packages green after.
