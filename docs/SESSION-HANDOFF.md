# Session Handoff — Karta, 2026-11-28 (next: workspace-panels slice 0)

> Written at the end of the 2026-11-27/28 session. Everything the next
> session needs to continue cold. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8 = the context budget
> as landed), `docs/architecture/intent-analysis-enhancement-plan.md` (the
> analyst: S1 done, S2–S4 open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**One active OpenSpec change — `workspace-panels`** (proposed, decisions
D-U1…D-U7 all taken as recommended, implementation NOT started). Ten
changes archived since the 11-26 handoff, all `task verify`-green, all
pushed: `origin/feature/provider-plane-and-model-catalog` at `05c4ac5`+.

What this session shipped (two changes, both archived and live-verified):
- **`engine-adk-spine`** — the engine runs on the Eino ADK middleware
  spine (`engine_loop: adk` is the default; `legacy` stays selectable for
  one soak cycle): tool-result caps (12 KB, original bytes offloaded under
  a per-run `os.Root`, `karta_read_file` byte ranges), skills on demand
  (`karta_skill`), in-run compaction through the NEW kernel policy
  `internal/compaction` behind `domain.Compactor`, `reasoning_effort` per
  agent, delegation as one task tool per agent (`delegate_<agent>`), children
  on the spine. Research record §8 has the measurement protocol + the live
  numbers (a 91 KB read cost the next step +3.1k instead of +23k).
- **`hook-runner`** — `internal/hooks` runs `~/.zbot/hooks/*.yaml` by the
  exit-code contract (0 allow / 2 block / other or timeout warn); every seam
  fires (Pre/PostToolUse in THE tool-call seam on both run paths,
  SessionStart/End, SubagentStop, PreCompact via the compaction bridge);
  every decision a durable `hook_decision` event. Operator reference:
  `docs/development/hooks.md`. The operator's `~/.zbot/hooks/` is empty.

`task verify` is green on the tip (30 backend packages under -race, 109
e2e). The dev stack is RUNNING (backend :8787 via air, frontend :9245 via
vite) — stop it before `task verify` (§4).

## 2. Operator decisions (binding)

Product/engine (unchanged from the 11-26 handoff, plus this session's):
analyst = one validated decision; sub-agents share the root's tool plane;
nested delegation off behind `delegation.max_depth` (1); the nudge opt-in
per agent; honesty contract upgrades unmodified copies; **D1–D9** of
engine-adk-spine (per-agent tools, legacy one soak cycle, scoped skills,
cheap summarizer — SET in config.yaml: `compaction.summarizer:
ollama/glm-5.3-flash:cloud`, per-agent effort, plantask out, model
routing = sibling change after S2 with Ollama cloud-first).

UI — **workspace-panels D-U1…D-U7, all recommended, DECIDED 2026-11-28**:
scope = slices 0–1 + closure in this change (persistence → its own
`ui-preferences` proposal, contract-first; hover-peek → `rail-peek` after a
soak; Wails chrome → the `desktop/` change); shortcuts ⌘/Ctrl+B (left
expanded↔rail), ⇧⌘/Ctrl+Shift+B (hide/show), ⌘/Ctrl+J (right); sizing
policy: each panel's effective width = preference capped by window − other
panel's effective width − centre floor 360, defaults 260/48/320, ranges
200–480 / 280–560, collapsing never grows the other past its preference;
rail = wards only, a ward icon expands + opens (`selectWard`), the dot is
an overlaid badge on a 24px icon box; static live dots; ONE shared session
stream owned by the session entity (Chat + Context are views), global tab
preference (effective = preference ?? session-type default), the panel view
still unmounts when closed; `aria-expanded` = expanded or drawer-open.

## 3. Open items (prioritized)

1. **Implement `workspace-panels`** — start at task 1.1 (the layout store
   with the derived rules on the worked numbers), then 1.2 a11y, 1.3 focus,
   1.4 the shared stream, 1.5 docs → phase gate (sol) → slice 1 (separators,
   states, shortcuts) → closure (reviewer, `task verify`, archive). The
   design has the transition table, the sizing policy and the e2e contracts
   to keep; `findings.md` has the two research lanes + the adversarial
   review (G1) with every disposition.
2. **Then**: `ui-preferences` (daemon-owned `~/.zbot/config/ui.yaml`,
   `GET/PUT /api/ui/preferences`, contract-first, `CONTRACT_CHANGE=1`;
   re-word the desktop-shell offline scenario to "the SHELL writes no
   browser storage"); `rail-peek`; the `desktop/` Wails shell change.
3. **Soak on `adk`, then delete the legacy loop** (removes `runLoop`,
   `buildMessages`' legacy half, `engine_loop`, the `LoopLegacy` suite
   fixture; closes F-26 — key models on provider+model+token+BaseURL). A
   from-scratch measurement (fresh topic, new ward) before that is optional.
4. **S2 `intent-contract-v2`**, then the routing sibling (D7–D9).
5. Small: the receipts regex false positive (`clock.now ✗ not on disk`);
   the operator's `research-agent.example.md` still says `tools: []` (= no
   tools) — fix by hand; runs append to the canonical page + `log.md` but
   not `plan.md`/`spec.md`; the duplicate report storage; the summarizer's
   usage not booked (engine-adk-spine G4 F8).

## 4. House rules (learned the hard way, again)

- `task verify` with the dev stack STOPPED — and `pgrep -f "vite.js"`
  matches YOUR OWN shell (exit 143). Use the bracket trick:
  `for p in $(pgrep -f "[a]ir -c|[t]mp/air/zbotd|[v]ite.js"); do kill $p; done`
  Restart: `cd backend && setsid nohup env CGO_ENABLED=1 ~/go/bin/air -c
  .air.toml > /tmp/air.log 2>&1 < /dev/null &` and `cd frontend && setsid
  nohup pnpm dev > /tmp/vite.log 2>&1 < /dev/null &`. `task` is
  `~/go/bin/task` (the gates script calls bare `task` — PATH it).
- `backend/zbotd` is a TRACKED 40 MB build artifact: never commit a rebuild.
- **Stage explicitly** — never `git add -A`. Push when the operator says.
- Contract-first: `CONTRACT_CHANGE=1` after a contract edit; YAML plain
  scalars cannot contain `: `; regenerate + commit before verify.
- Reviewers are read-only, no git: diffs to `/tmp/*.diff`, cite current
  files. Gates: terra (backend) + sol (frontend); the final pass is the
  DEFINITION-OF-DONE pass — expect it to catch open tasks and stale wording.
  Expect 3–5 passes on a new seam; fix with a test per finding.
- Parallel research lanes: a ```js workflow block + `runs.all([...])`,
  children read-only (`zbot-reviewer`); a child may `contact_supervisor`
  for a binding-rule conflict (one did: browser storage vs `~/.zbot`) —
  answer it, don't let it guess.
- `openspec archive -y` once printed only the status — rerun if the
  "archived as" line is missing; then audit the synced specs' `### Requirement`/
  `#### Scenario` headers (MODIFIED deltas keep every original scenario;
  the validator refuses to drop one — copy it in, body edits are fine).
- The eino ADK facts (engine/eino/AGENTS.md): a tool endpoint error FAILS
  the run; a tool-less inventory degrades to a single call (the placeholder);
  a tool-free completion IS terminal (the nudge is a continuation run);
  the compiled node's tools are name slots — execute against the live plane.
- Hooks: the environment is inherited (an `api_key_env` credential is
  readable by a hook) — operator trust, documented.
- Live verification: `frontend/tests/_live/karta-live.mjs` (a real run;
  `OUT=`, `GOAL=`) and `karta-shots.mjs` (screenshots) — they cost tokens
  on the default model (`zai/glm-5.3-flash`).

## 5. Key files

```
openspec/changes/workspace-panels/{proposal,design (transition table, sizing policy, D-U1–D-U7),tasks,findings (lanes A/B + G1)}.md
frontend/src/app/{App,Sidebar,ContextPanel}.svelte   # the shell (grid 260/44/300; breakpoints 768/1280)
frontend/src/entities/session/session.svelte.ts      # activeId, expandedWard, selectWard (expand + activate)
frontend/src/shared/sse/timeline.svelte.ts           # the timeline FACTORY (one EventSource per call; `seen` unbounded)
frontend/src/shared/ui/Modal.svelte                  # the drawers' lifecycle (trap, Escape, focus return)
frontend/tests/shell.spec.ts, sessions.spec.ts, branding.spec.ts, run-legibility.spec.ts, delegation-tools.spec.ts  # the DOM contracts
backend/internal/engine/eino/{adkrun,hooks,contextbudget,mw_*}.go; backend/internal/compaction; backend/internal/hooks
openspec/changes/archive/2026-11-27-{engine-adk-spine,hook-runner}/   # signoff.md, findings.md in each
docs/development/hooks.md; docs/architecture/run-quality-research.md §8
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: what shipped (the ADK spine + the hook runner), the binding
decisions (incl. the UI decisions D-U1…D-U7, all taken), the open items,
the house rules, and the file map.

Then read the active change openspec/changes/workspace-panels/ in full:
proposal.md, design.md (the layout model, the transition table, the sizing
policy with the worked numbers, the decisions), tasks.md (slice 0 → 1 →
closure), findings.md (research lanes A/B with file:line evidence and the
adversarial review G1 — every objection already disposed), and the
desktop-shell spec delta. Then the code it touches: frontend/src/app/
{App,Sidebar,ContextPanel}.svelte, frontend/src/entities/session/
session.svelte.ts, frontend/src/shared/sse/timeline.svelte.ts,
frontend/src/shared/ui/Modal.svelte, frontend/tests/shell.spec.ts, and
frontend/AGENTS.md + .agents/skills/svelte5-fsd-frontend/SKILL.md (Svelte 5
runes, FSD). Load the better-accessibility, better-layout and better-ui
skills before writing UI.

Implement workspace-panels under the playbook, starting at task 1.1 (the
app-owned layout store with the derived rules — unit-test the worked
numbers: 768 with left 480 → 408; 1280 with 480/560 → 360/560; the rail
never grows the right past its preference), then 1.2 a11y (static live
dots, APG tabs, truthful rail, rail 48 with the overlaid badge), 1.3 focus
recovery, 1.4 ONE shared session stream owned by the session entity
(Chat and Context become views; connection-count and
collapse-during-stream tests), 1.5 docs → phase gate (gpt-6.1-sol) →
slice 1 (overlaid SplitHandle with pointer + keyboard, the width states
and transition table, shortcuts with the policy in the design) → closure
(final zbot-reviewer, task verify with the dev stack stopped, archive with
the scenario audit). Keep every e2e DOM/ARIA contract listed in
findings.md; add the missing internal-collapse test; screenshots of the
rail, a resized layout and a drawer go in findings.md.

Decisions are already taken (design.md "Decisions"); do not re-ask them.
Stage files explicitly — never `git add -A`. Push only when I say.
```
