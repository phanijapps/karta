# Session Handoff — Karta, 2026-11-28 (evening) — rail-peek PROPOSED, awaiting D-R1–D-R7 + apply

> Written at the end of the short session that followed the 2026-11-28
> handoff: the budget gate was decided and landed, and `rail-peek` was
> proposed and reviewed. Everything the next session needs to continue
> cold. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8 = the context budget as
> landed), `docs/architecture/intent-analysis-enhancement-plan.md` (the
> analyst: S1 done, S2–S4 open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**One active OpenSpec change — `rail-peek`, PROPOSED, nothing implemented**
(`openspec/changes/rail-peek/`: proposal, design, specs/desktop-shell delta
— 3 ADDED requirements, tasks, findings G1). `openspec validate rail-peek
--strict` → valid. Decisions **D-R1–D-R7 are recommended, not yet taken**
(design.md "Decisions"; tasks.md 0.1). `origin/feature/provider-plane-and-
model-catalog` is at `6dd7638` + 14 unpushed commits (NOT pushed — the
operator pushes). The dev stack is RUNNING (never stopped this session).
The operator's own uncommitted edits — `.gitignore` (ignores
`AGENTS.local.md`) and the `AGENTS.local.md` pointer line in `AGENTS.md` —
were left unstaged on purpose.

What this session landed:

- **The backend budget gate (rule 4.3) — DECIDED, 30 → 32 s** (`f93ebd1`).
  Measured, not guessed: three warm runs 30.9 / 30.1 / 29.1 s (two FAILED
  the 30 s line) with the stack idle; **`internal/uiprefs` costs this gate
  14 ms** (0.014 s without `-race`, 1.035 s with) — and the gate runs
  `go test` WITHOUT `-race`, so the previous handoff's "~1 s -race package
  floor" diagnosis was wrong for this gate. What moved the number: the
  suites that landed after the 30 s line — hook-runner (`internal/hook`
  **1.063 s**, measured; a package the 28→30 raise never saw),
  ui-preferences's handler tests (~0.2 s, its signoff), engine-adk-spine
  — on a box with ±1 s variance (seven runs that day: 29.1–31.1 s).
  `scripts/backend-gates.sh` carries the ledger (the lost 20→25 line
  restored; the 30→32 entry names what moved the number; headroom 0.9 s
  over the day's max; the next move if a quiet-box run exceeds 32 is
  shedding fixed cost — `provider` 4.9 / `mcpclient` 4.8–5.4 / `wardtool`
  4.2 s — not another raise). `docs/development/go-rules.md` 4.3 was
  stale at **≤ 25 s** — synced to 32 and now states the gate's no-`-race`
  condition (rule 3.1's race run is unbudgeted). Verified after the final
  edit: `task budget:backend` OK (30.3 s), `task gates:backend` OK, codegen
  zero drift.
- **`rail-peek` — the proposal** (`55d3876`): a non-modal flyout from the
  48 px ward rail, opened by **hover intent (400 ms)** or **→ from the
  focused icon**; content = the expanded sidebar's own ward rows through a
  shared `{#snippet}` + "Open in sidebar" (an empty ward: "Start its
  warden" first); a row activates that session and **the rail stays a
  rail**; transient by construction (no store, no `ui.yaml` write, no
  request to open/close); APG: a hover with focusable content is a dialog
  popup, never a tooltip — `aria-haspopup="dialog"`, `role="dialog"`, no
  `aria-expanded` (D-U4's "never claims expanded" stands), no trap; the
  text tooltip yields while open and **Escape dismisses both**; the
  interaction table is a pure reducer (`app/rail-peek-rules.ts`,
  `node --test` row by row); placement needs no measurement
  (`peekPlace`). HTML `interestfor` rejected (Chrome 149 only — the Wails
  WebViews). **Adversarial review G1 (zbot-reviewer)**: no P0, three P1
  plan defects fixed before apply (Escape popped the tooltip back; "the 29
  tests stay as written" was a timing bet → the tooltip spec steps time
  with `page.clock`, assertions unchanged; the transience proof was
  vacuous → assert the page-side stub counters) and 18 P2s dispositioned
  in findings.md.

## 2. Operator decisions (binding)

Unchanged: product/engine (analyst = one validated decision; sub-agents
share the root's tool plane; nested delegation off; the nudge opt-in;
honest-contract upgrades; D1–D9 of engine-adk-spine; `compaction.
summarizer: ollama/glm-5.3-flash:cloud`); workspace-panels D-U1…D-U7;
workspace-themes D-T1…D-T6; ui-preferences D-P1–D-P6 with the D-P1
amendment (the clock-free `(epoch, seq)` write order).
**Pending: rail-peek D-R1–D-R7 as recommended** (design.md) — scope =
ward icons only; 400 ms hover intent + →, focus alone = tooltip; content
= the expanded block + Open in sidebar; semantics as above; transient;
placement right of the icon, hang-from-top / bottom-anchor under 160 px,
width `LEFT.default`; code cut = reducer + `WardPeek.svelte` + the shared
snippet + Sidebar wiring. Also the operator's call: **33 s** instead of 32
if the budget gate still flakes on a quiet box (one constant; the ledger
already records the data).

## 3. Open items (prioritized)

1. **Take D-R1–D-R7 (or amend), record them in tasks.md 0.1 + design.md,
   then `openspec apply rail-peek`** — tasks 1.1 → 5.2; the final gate
   (reviewer sol, `task verify` with the stack stopped, archive + scenario
   audit — ADDED only, nothing lost).
2. Then the **`desktop/`** Wails shell change (window geometry, native
   menu commands for the toggles, drag regions behind `shared/platform`).
3. Small, carried: the chat's analysis chip clips at the 360 px centre
   floor (chat-surface follow-up); the 6 px separator's WCAG 2.5.8 status
   is not machine-checked (axe tags exclude 2.2); the budget gate's 0.9 s
   headroom (see §1).
4. Then: soak on `adk`, delete the legacy loop (closes F-26); S2
   `intent-contract-v2`, the routing sibling (D7–D9); the receipts regex
   false positive; the operator's `research-agent.example.md` `tools: []`.

## 4. House rules (learned the hard way, again)

- **The budget gate runs WITHOUT `-race`** (`go test -count=1 ./...`);
  `task test:backend` has `-race` and is unbudgeted. Attribute drift with
  a per-package run — `go test -count=1 ./... | awk '/^ok/ {…}'` — never
  from a signoff's guess. Its "ambient load" is the desktop (chrome,
  ChatGPT, kwin), not the idle dev stack: a measurement with the stack
  running is representative; `task verify` still runs with the stack
  STOPPED (`for p in $(pgrep -f "[a]ir -c|[t]mp/air/zbotd|[v]ite.js"); do
  kill $p; done`; restart: `cd backend && setsid nohup env CGO_ENABLED=1
  ~/go/bin/air -c .air.toml > /tmp/air.log 2>&1 < /dev/null &` and
  `cd frontend && setsid nohup pnpm dev > /tmp/vite.log 2>&1 < /dev/null &`).
- **`scripts/backend-gates.sh` rule 5.3 calls bare `task`** — `~/go/bin`
  must be on PATH or it fails with "task codegen itself failed" while
  `task codegen` run by hand is fine (a false alarm; `PATH=$HOME/go/bin:
  $PATH ~/go/bin/task gates:backend`).
- **`openspec validate <name> --strict`** takes the name positionally (not
  `--change`); strict fails on requirement text > 500 chars — move edge
  cases into scenarios. Reviewers (`.pi/agents/zbot-reviewer.md`) are
  read-only with NO shell: write diffs to `/tmp/*.diff`, cite current
  files, and SUPPLY the command output they ask for (G1 asked for the
  per-package timings and the post-edit budget runs).
- **Playwright harness**: `tests/helpers.ts` stubs every
  `/api/ui/preferences` PUT INSIDE the page (`window.__prefPuts`,
  `window.__keepalivePuts`) — asserting the context route's `puts` is
  empty is vacuous; assert the page-side counters. `page.clock.install()`
  + `clock.runFor(ms)` steps timers deterministically — a paused clock
  never fires a grace the test waits for. Playwright matches routes in
  REVERSE registration order; specs mock `/api/wards`, `/api/sessions`
  themselves (a spec leaning on the running daemon fails under verify).
- **WKWebView (the Wails macOS shell) does not focus buttons on click** —
  a transient surface's `focusout` must ignore `relatedTarget === null`
  or it unmounts the button before its `click` fires; Chromium (the test
  engine) cannot catch it — enforce by a reducer unit case.
- **The rail exists only at ≥ 768 CSS px** (`LEFT.dockAt`): the 320 px /
  200 % reflow cases have no rail (`#left-sidebar` count 0); the peek's
  only narrow case is the 768 px window.
- Frontend: colours are a three-tier system — primitives ONLY in
  `shared/styles/themes.ts`, roles in components, text on `*-text` roles
  (`tests/unit/no-literal-colours.test.ts`). `pnpm test` runs
  `node --test tests/unit/*.test.ts` first (erasable TS only). Never give
  a class a Tailwind utility's name. `untrack` an effect's callback that
  reads an object `$derived`. Measure a separator's box after the 160 ms
  transition. A route-mocked SSE body ends → the EventSource reconnects
  after ~3 s; the fake-`EventSource` harness gives full control.
- `backend/zbotd` is a TRACKED 40 MB build artifact: never commit a
  rebuild. **Stage explicitly** — never `git add -A`. Push when the
  operator says. Gates: terra (backend/state) + sol (frontend); the final
  DoD pass catches stale wording and counts — expect 2–3 passes. A
  reviewer chain that keeps finding deeper races is a signal the fix
  belongs in the contract — decide, record, stop.
- Live verification: `frontend/tests/_live/karta-live.mjs` (real run; costs
  tokens), `karta-shots.mjs`, `workspace-shots.mjs` (mocked, no run).

## 5. Key files

```
openspec/changes/rail-peek/{proposal,design,tasks,findings}.md + specs/desktop-shell/spec.md   # ACTIVE
scripts/backend-gates.sh (--budget ledger); docs/development/go-rules.md 4.3                   # the gate, 32 s
frontend/src/app/Sidebar.svelte (rail tooltip machinery :42–124, ward row :177–190, children :203–227)
frontend/src/app/{layout-rules,layout.svelte,preferences.svelte,appearance}.ts; frontend/src/app/WardPeek.svelte  # the last one: to be created
frontend/src/entities/session/session.svelte.ts (WardGroup :25–32, selectWard :300–316); frontend/tests/{helpers.ts,workspace-panels.spec.ts}
openspec/changes/archive/2026-11-28-{workspace-panels,workspace-themes,ui-preferences}/          # the three shipped changes
frontend/src/shared/styles/{tokens.css,palette.ts,themes.ts}; frontend/src/shared/ui/{SplitHandle,ResizeMenu}.svelte
docs/architecture/frontend-shell.md; docs/product/product-context.md; frontend/AGENTS.md
backend/internal/engine/eino/{adkrun,hooks,contextbudget,mw_*}.go; backend/internal/compaction; backend/internal/hooks; backend/internal/uiprefs
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: the budget gate DECIDED and landed (30 → 32 s, measured; NOT
uiprefs — the gate runs without -race; go-rules 4.3 synced), and
`rail-peek` PROPOSED and reviewed (openspec/changes/rail-peek — proposal,
design with the interaction table as a pure reducer, a 3-requirement
desktop-shell delta, tasks, findings G1), plus the binding decisions, the
open items, the house rules, and the file map.

First: take the rail-peek decisions D-R1–D-R7 (design.md "Decisions") as
recommended or amend them; record them in tasks.md 0.1 and design.md.
Then `openspec apply rail-peek` and work tasks 1.1 → 5.2 in order (the
reducer and its unit tests first; the tooltip spec gets page.clock with
its assertions unchanged; prove transience through the page-side stub
counters). Final gate: zbot-reviewer, `task verify` with the dev stack
stopped, archive + scenario audit.

Decisions already taken (D-U1…D-U7, D-T1…D-T6, D-P1–D-P6 + the D-P1
amendment) are not re-asked. If the budget gate still flakes on a quiet
box, 33 s is my call — otherwise shed fixed cost, don't raise again.
Stage files explicitly — never `git add -A`; my .gitignore/AGENTS.md edits
are mine to commit. Push only when I say.
```
