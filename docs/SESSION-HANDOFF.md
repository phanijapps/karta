# Session Handoff — Karta, 2026-11-28 (night) — rail-peek + client-conformance SHIPPED; next: the CLI change (conformance suite first)

> Written at the end of the session that landed three things: the backend
> budget gate decision, `rail-peek`, and `client-conformance` (both
> proposed, reviewed, applied, verified, archived). Delete after reading.
> Decision records: `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change.** The two newest archives:
`openspec/changes/archive/2026-11-28-{rail-peek,client-conformance}/`
(proposal, design — with "Amended at implementation" headers —, tasks,
findings with G1/G2 rounds, signoff). `origin/feature/provider-plane-and-
model-catalog` is at `6dd7638` + **22 unpushed commits** (NOT pushed — the
operator pushes). The dev stack is RUNNING (restarted after `task
verify`). `openspec validate --specs` 37/37.

What this session shipped:

- **The budget gate (rule 4.3): 30 → 32 s** (`f93ebd1`). Measured, and the
  diagnosis corrected: `internal/uiprefs` costs the gate 14 ms (its ~1 s
  floor is `-race` only; the gate runs WITHOUT `-race`); what moved the
  number were the suites after the 30 s line (hook-runner's
  `internal/hook` 1.06 s, ui-preferences's handler tests, engine-adk-spine)
  on a ±1 s box — seven runs 29.1–31.1 s. `go-rules.md` 4.3 was stale at
  ≤ 25 s; synced, and it now says the gate has no `-race`. Headroom 0.9 s;
  **33 s is the operator's call** if a quiet-box run ever exceeds 32 —
  otherwise shed fixed cost (`provider` 4.9 / `mcpclient` 4.8–5.4 /
  `wardtool` 4.2 s), never another raise. Today's verify: 30.4 s.
- **`client-conformance`** (`84f5159`, archived `1c5974f`) — "same
  behavior" for web/desktop/CLI/A2A made mechanical: `internal/apiclient`
  (the generated Go client — 15,145 lines, 80 typed methods, hash-stable
  on regeneration, smoke-tested against `httptest`; rule 1.1 excludes it
  by path; `gen_hash` + a missing-file check); **rule 5.5** gates the
  edges (uiprefs a server-only leaf + its file names nowhere else in Go;
  every `cmd/*` but `zbotd` reaches the module only via `apiclient` — the
  plugin zone, one-line aliased and dot imports included; two negative-
  test rounds in findings); `backend/AGENTS.md` says "Clients Are
  Contract-Only" and **the second-client test** (a derivation a second
  client would need is a contract gap — fix the contract, never copy it);
  the prefs endpoint pair's daemon behavior lives in `api-contract`
  ("Preferences endpoints", incl. "No agent surface"); root `AGENTS.md`
  rule 1 names every daemon-written config path. No contract change.
- **`rail-peek`** (`744b915`, archived `1c5974f`) — the ward peek from the
  rail: hover intent (400 ms) or → opens a non-modal flyout with the
  expanded sidebar's own rows (ONE snippet) + "Open in sidebar"; a row
  activates the session and the rail stays a rail; the interaction table
  is a pure reducer (`app/rail-peek-rules.ts`, 9 unit rows), Sidebar
  performs its effects; ONE transient surface per control; WCAG 1.4.13;
  no save (proven through the page-side PUT counters around a
  post-toggle baseline), no request to open/close; it follows its icon on
  scroll and bottom-anchors under 200 px (MEASURED: the rail's footer
  leaves ≈181 px under the lowest icon — the plan's 160 could never flip).
  13 Playwright; the tooltip spec under a stepped clock, assertions
  unchanged. **The tests found five real defects** (findings.md
  "Implementation notes") — two were genuine a11y bugs: the flyout
  rendered in every ward's `<li>`, and the rail's label-hiding CSS reached
  through the `<li>` and left the rows 0×0 — **nameless in Chromium's own
  a11y tree**.
- `task verify` (stack stopped, no CONTRACT_CHANGE): gates OK, codegen ×2
  zero drift, vet/gofmt, golangci 0, Go `-race`, budget 30.4 s, chitta
  LadybugDB, build, svelte-check 0 errors, unit 59/59, Playwright 178.
  Exit 0.

## 2. Operator decisions (binding)

Unchanged: product/engine; D-U1…D-U7; D-T1…D-T6; D-P1–D-P6 + the D-P1
amendment. **Newly taken (operator, 2026-11-28: "Apply all")**:
rail-peek **D-R1–D-R7** as recommended, with the apply amendments recorded
in its design.md header (scroll → re-anchor; → on the flyout; the rail CSS
stops at the flyout's edge; the flyout renders only in the peeked ward's
`<li>`; `minUsableHeight` 200); client-conformance **D-C1–D-C6** as
recommended. The operator's own `.gitignore`/`AGENTS.md` edits were
committed on request (`c3628f5`).

## 3. Open items (prioritized)

1. **The CLI change** (`cmd/zbot`, Bubbletea). Its FIRST task is the
   **client conformance suite** — every adapter passes the same scenarios
   through its own transport; its first inputs are `frontend/src/shared/
   api/client.ts`'s derivations (`MutationFailure`, `ModelsFailureReason =
   … | "unknown" | "daemon"`). Build on `internal/apiclient` under rule
   5.5b; SSE read from the response body; `--address` is config; the
   second-client test is the build method (`backend/AGENTS.md`).
2. Then the **`desktop/`** Wails shell change (window geometry, native
   menu commands for the toggles, drag regions behind `shared/platform`).
3. Small: the chat's analysis chip clips at the 360 px centre floor; the
   6 px separator's WCAG 2.5.8 status is not machine-checked; the budget
   gate's 0.9 s headroom (see §1).
4. Then: soak on `adk`, delete the legacy loop (closes F-26); S2
   `intent-contract-v2`, the routing sibling (D7–D9); the receipts regex
   false positive; the operator's `research-agent.example.md` `tools: []`.
5. Follow-ups noted, not scheduled: unify the two generated Go packages
   (`apigen`, `apiclient`) if the duplicate models ever bite; the one-shot
   `tools/` mains are outside every gate (pre-existing).

## 4. House rules (learned the hard way, again)

- **The budget gate runs WITHOUT `-race`**; `task test:backend` has it and
  is unbudgeted. Attribute drift with a per-package run, never from a
  signoff's guess. Its ambient load is the desktop, not the idle stack:
  measure with the stack running; run `task verify` with it STOPPED
  (`for p in $(pgrep -f "[a]ir -c|[t]mp/air/zbotd|[v]ite.js"); do kill
  $p; done`; restart: `cd backend && setsid nohup env CGO_ENABLED=1
  ~/go/bin/air -c .air.toml > /tmp/air.log 2>&1 < /dev/null &` and
  `cd frontend && setsid nohup pnpm dev > /tmp/vite.log 2>&1 < /dev/null &`).
- **`scripts/backend-gates.sh` calls bare `task`** — `~/go/bin` must be on
  PATH (`PATH=$HOME/go/bin:$PATH`) or rule 5.3 fails with "codegen itself
  failed" while `task codegen` by hand is fine.
- **A new generated Go package needs three things**: rule 1.1's exclusion
  BY PATH, `gen_hash` + the `[[ -f ]]` check, `go-rules.md` 1.1/5.3 naming
  it. oapi-codegen `client: true` works on this contract (15,145 lines,
  stdlib + `oapi-codegen/runtime` only).
- **The dependency graph has a plugin zone OUTSIDE `internal/`**
  (`chitta`, `distiller`) that owns `~/.zbot` data — any "clients are
  contract-only" rule must match the whole module, never `internal/`.
- **Spec deltas assert only what the handler does.** G1 found two
  over-assertions drafted from memory (the theme slug is a PATTERN —
  catalog membership is the shell's fallback; PUT never reads the
  counter). Check the handler line by line.
- **A flyout that is a DOM child of a container inherits that container's
  CSS** — the rail's `.rail .session .meta { display: none }` reached
  through the ward `<li>` into the peek and left its rows 0×0 and
  NAMELESS in Chromium's a11y tree. Scope such rules with
  `:not(:global(.flyout) …)`. The fastest detector: Playwright's
  role-by-name lookup (accname uses RENDERED text) or
  `cdp.send('Accessibility.getFullAXTree')`.
- **Playwright 1.65's `toBeFocused` is `activeElement === node &&
  document.hasFocus()`** — when it fails while your probe says focused,
  look for a handler on the wrong element (ours: → only on the icon). The
  `pnpm` caret moved from the handoff's 1.58.
- **Step time with `page.clock`** (install → goto → `pauseAt`), make every
  "the pointer left" move `runFor(130)` itself — and NEVER pause the clock
  around axe (`analyze()` runs on page timers). A click/focus inside a
  flyout that lives in a scrolling list triggers the browser's own
  `scrollIntoView` of that list: close-on-scroll kills it — re-anchor
  instead, `focus({ preventScroll: true })`.
- **Playwright harness**: `tests/helpers.ts` stubs every preferences PUT
  INSIDE the page (`window.__prefPuts`, `__keepalivePuts`) — assert those,
  never the context route's `puts`; the preferences GET must be mocked or
  the store is "offline" and saves nothing; baseline the counters AFTER the
  rail toggle's own save; a research-row activation docks the right panel
  (a legitimate save). After Escape the pointer still rests on the icon —
  a re-hover is a leave + an enter.
- `openspec validate <name> --strict` takes the name positionally; strict
  fails on requirement text > 500 chars. Reviewers (`.pi/agents/
  zbot-reviewer.md`) are read-only with NO shell: diffs to `/tmp/*.diff`
  (regenerate after the last edit), cite files, SUPPLY the command output
  they ask for. Gates: terra (backend) + sol (frontend); expect a G1 (plan)
  and a G2 (DoD) round; the DoD round catches stale task text and
  unverified claims.
- Frontend: three-tier colours (`tests/unit/no-literal-colours.test.ts`);
  `node --test` needs `.ts` extensions in unit-tested modules' own imports
  (`allowImportingTsExtensions`); the rail exists only ≥ 768 CSS px.
- `backend/zbotd` is a TRACKED 40 MB build artifact: never commit a
  rebuild. **Stage explicitly** — never `git add -A`. Push when the
  operator says.

## 5. Key files

```
openspec/changes/archive/2026-11-28-{rail-peek,client-conformance}/{proposal,design,tasks,findings,signoff}.md
frontend/src/app/{WardPeek.svelte,rail-peek-rules.ts,Sidebar.svelte (the ward <li>: snippets + peek + focus handlers)}
frontend/tests/{rail-peek.spec.ts,unit/rail-peek-rules.test.ts}; frontend/tests/workspace-panels.spec.ts (tooltip test under page.clock)
backend/internal/apiclient/{oapi-codegen.yaml,gen.go,gen_test.go,AGENTS.md}; Taskfile.yml codegen (two Go steps); scripts/backend-gates.sh (1.1 :79, 5.5, gen_hash)
docs/development/{go-rules.md (1.1, 5.3, 5.5),ui-preferences.md}; backend/AGENTS.md ("Clients Are Contract-Only", "The Second-Client Test"); AGENTS.md rule 1
openspec/specs/{desktop-shell (16 req),api-contract (27 req)}/spec.md
frontend/src/app/{layout-rules,layout.svelte,preferences.svelte,appearance}.ts; frontend/src/entities/session/session.svelte.ts
openspec/changes/archive/2026-11-28-{workspace-panels,workspace-themes,ui-preferences}/
docs/architecture/frontend-shell.md; docs/product/product-context.md; frontend/AGENTS.md
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: the budget gate landed (30 → 32 s, measured; the gate runs
without -race), rail-peek and client-conformance SHIPPED and archived
(the ward peek from the rail; the generated Go client + the edge gates +
the second-client rule), the binding decisions, the open items, the house
rules, the file map.

First: propose the CLI change (openspec propose) — `cmd/zbot` on
`internal/apiclient` under rule 5.5b. Its FIRST task is the client
conformance suite (every adapter passes the same scenarios through its
own transport; client.ts's MutationFailure / ModelsFailureReason are its
first inputs). Apply the second-client test (backend/AGENTS.md): anything
the CLI would re-derive from raw events to match the UI is a contract gap.

Decisions already taken (D-U1…D-U7, D-T1…D-T6, D-P1–D-P6 + the D-P1
amendment, D-R1–D-R7, D-C1–D-C6) are not re-asked. If the budget gate
flakes on a quiet box, 33 s is my call — otherwise shed fixed cost.
Stage files explicitly — never `git add -A`. Push only when I say.
```
