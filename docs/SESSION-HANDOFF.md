# Session Handoff — Karta, 2026-11-30 — MEMORY YOU CAN SEE (memory-browse shipped after G1/G1b/G2/G2b/G2c/G2d; the ontology is data; the capability is Alaya, semantic recall is on); the queue is empty; next: distill-relations on the operator's word

> Written at the end of the session that shipped `knowledge-ontology` and
> `memory-browse` (operator: "memory layer + recall — (1) embeddings, (2)
> dynamic ontology, (3) better graph relationships", then "go and also plan
> for UI to browse the memory"), after `memory-recall-embeddings`, the two
> renames (Chitta → Khosha → Alaya), the TUI and the three parity changes.
> Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped),
> `docs/architecture/memory-graph-ladybugdb.md`.

## 1. Where everything stands

**No active OpenSpec change. The queue is empty.** The newest archives:
`openspec/changes/archive/2026-11-29-memory-browse/` and
`2026-11-29-knowledge-ontology/` (before them: `memory-recall-embeddings`,
the two renames, `tui-observe`, the three parity changes). `origin/feature/provider-plane-and-model-catalog`
is at `0f85030` + **102 unpushed commits** (NOT pushed — the operator
pushes). The dev stack is STOPPED (verify ran with it stopped) — restart it
first (§3). `openspec validate --specs` 39/39. Budget gate **28.7–29.9 s of
32** warm — the next slice plans its shave.

**Memory you can see** (`memory-browse`, archived; G1 8P1/2P2 + G1b 2P1/4P2,
G2 8P1/3P2 + G2b 5P1/2P2 + G2c 3P1/3P2 + G2d ready). Contract **0.5.0**:
four read-only routes over Alaya — `GET /api/memory/records` (the agent's
own hybrid recall with its filters; each hit with score and lanes; top-N),
`GET /api/memory/records/{id}/history` (the revision chain both ways, bound
20, `truncated` judged at the actual ends), `GET /api/knowledge/entities`
(prefix, the coarse root — `other` included — or a precise type expanded to
descendants; or browse), `GET /api/knowledge/entities/{id}` (the depth-1
dossier; a nil or non-matching anchor is 404). The GET policy of every
other read (`memory-browse-exposed`, the operator's decision — the daemon
and the frontend run on `0.0.0.0`; the loopback-only refusal was
withdrawn); `Cache-Control: no-store` on every response; the query is
never logged; a fixed message for anything but the operator's own
validation words. Every
generated binding failure on EVERY route is a typed 400 (one
`ErrorHandlerFunc`); `400` declared on every bound operation. **The Memory
view** — a main-navigation row beside Wards: Search (what a `memory_recall`
would find, as cards with provenance — "Open session" only for a resolvable
session — confirmations, entity chips → Graph, the revision chain, filters,
the refine prompt) and Graph (browse; centred on an entity: the depth-1
neighbourhood drawn beside a keyboard-operable list, parallel verbs grouped
under one neighbour, the records referencing it, breadcrumb + back — Back at
the root returns to the listing). Honest states; the "as of" stamp moves
only for data on screen; debounced search with abort + latest-request guards
on every async path (a newer navigation aborts and invalidates a pending
lookup). In the Work tab, **"Memories returned by recall"** — per call,
strictly parsed, delegated recalls too. `alaya.BrowseRecall/BrowseHistory/
BrowseAbout` are the agent's reads minus the resource-index kinds, below
`Dispatch`; the server consumes a narrow `AlayaReader` bound in `cmd/zbotd`.
The conformance fixture seeds memory through the real distillation and
revision paths (`zbotd --seed-memory`, refusing an existing database —
current or legacy name — before anything opens or renames it); scenarios
`memory.search` and `knowledge.entities` (20 scenarios / 3 gaps). **A latent
defect fixed on the way**: the exposed-bind detector read `:8787` (every
interface) as loopback — it now fails closed (only `localhost` and a loopback
IP are loopback).

**The ontology is data** (`knowledge-ontology`, archived; six review
rounds): an `OntologyType` registry (schema v5, identity `(kind,key)`) seeded
with the seven entity roots and ten relation roots; legacy names retired,
readable, non-assignable; `Entity.type` the coarse root, `ontology_type` the
precise key; the distiller proposes ≤ 3 entity types per session (enforced
by the service), votes match name + parent + definition, promotion at the
third with the crossing batch assigning; one correction completion then a
named failure; caps visible with a sticky `accepted_limit` block; one
transaction per session under `s.mu` through the commit; contract 0.4.0
with six typed 409s; the eighth tool `knowledge_schema`; the Knowledge types
card. Rollout proven on a clone of the operator's graph (24 types = 17 roots
+ 7 legacy relation labels) and on a synthetic v4 shape; **the stack's first
start on the final build already repaired the operator's registry** (the dev
stack ran it; `/api/knowledge/types` answered 24/7/7).

**Semantic recall is ON** (`memory-recall-embeddings`): `zbot daemon setup`
provisions the ONNX runtime (NuGet) and `bge-small-en-v1.5` (Hugging Face),
digest-pinned; the daemon's gate attaches the producer only when the
pipeline is proven; health / `zbot daemon status` / Settings → Advanced show
the state with closed reason codes; three lane defects fixed — the real
model scores the paraphrase fixtures nDCG@10 0.938.

**The capability is Alaya** (`backend/alaya`, `alaya_tool_invoked`,
`alaya:`, `<data-dir>/alaya`, gates rule 5.7 keeps both retired names inside
the renames' seams). The feature deck: `docs/karta-feature-deck.html` (28
slides, every feature with an example, how and when it works).

## 2. Operator decisions (binding)

Unchanged: D-U1…U7; D-T1…T6; D-P1–P6 + the D-P1 amendment; D-R1–R7;
D-C1–C6; D-L1–L8; D-M1–M6; D-G1–G6; D-N1–N6; D-W1–W6; D-K1–K8;
D-A1–A8; D-MR1–3; D-E1–8; D-O1–O12 (knowledge-ontology, with the fold-ins
the reviews forced into the design: the retryable failed-attempt marker,
`s.mu` through the commit, the omitted-entity rule, the newer-schema refusal
before ANY write read from every meta table — the highest refuses, the
SURVIVING marker selects the migration —, the id-first typed upsert,
retired-name acceptance with revalidation). **Taken as recommended this
session — D-MB1–D-MB11 (memory-browse)**: read-only; the search box is the
agent's recall; provenance is the trust surface; the graph is depth 1 and
drawn by us; "returned by recall", not "used"; no live push; top-N with no
cursors; D-MB8's loopback-only refusal WITHDRAWN by `memory-browse-exposed`
(the operator's `0.0.0.0`; reads follow the GET policy; the accepted risk
is recorded; bearer-backed LAN reads are deferred);
discovery explicit (`other` findable; a nil anchor is 404); the UI's recall
is not an agent's; generated binding failures are typed on every route.
**Settle names before renaming** — Alaya is final unless the operator writes
a decision.

**Proposed to the operator, NOT yet decided**: slice 3 `distill-relations`
(relationship types proposed and gated by the registry, relationships with
confidence + evidence + properties, alias-aware endpoints, `Mentions`
written, rename, traversal, a "refused proposals" listing on the card).
Propose it when the operator says so. Also open, smaller: a `zbot memory`
CLI command; an Alaya SSE topic (live memory updates); an operator
edit/delete path for records.

## 3. Open items (prioritized)

1. **Restart the dev stack** (stopped for verify) — in a command SEPARATE
   from any kill: `(cd backend && setsid nohup env CGO_ENABLED=1 ~/go/bin/air
   -c .air.toml > /tmp/air.log 2>&1 < /dev/null &); (cd frontend && setsid
   nohup pnpm dev > /tmp/vite.log 2>&1 < /dev/null &)`. Then open the
   Memory view: it reads the operator's 1,172 records / 83 entities live.
2. **The operator's call — the tracked `backend/zbotd`** (2026-11-25) is
   five wire kinds old (both renames, health, the types surface, the browse
   surface). NOT rebuilt (never commit a rebuild). Rebuild and commit once
   or drop the artifact.
3. **Slice 3 `distill-relations`** (§2) — on the operator's word. Its
   precondition now exists: the relationships and their missing evidence are
   visible in the Graph pane.
4. **Recall follow-ups**: the worker embeds resource-index records too (no
   kind predicate); kind-scoped recall's vector candidates come from a
   kind-agnostic top-100.
5. **`chat.default-model`** — the one open contract gap.
6. Small: the operator's write-once seed `~/.zbot/config/prompts/tools.md`
   still heads its memory section with the first retired capability name —
   user content, edit by hand; the chat's analysis chip clips at the 360 px
   centre floor; the 6 px separator's WCAG 2.5.8 status; the daemon log is
   not rotated; TUI slice 2; the macOS runtime entry path is unverified;
   linux-arm64 is not provisioned by the setup; not done from the ontology
   reviews — a lock-entry regression test for `Distilled`.
7. Then: the parked `agent-behavior-hardening` (delete the legacy loop —
   closes F-26; pin fabrication); soak on `adk`; S2
   `intent-contract-v2`; the receipts regex false positive; the
   operator's `research-agent.example.md` `tools: []`; vendoring the
   tokenizer lib's init.

## 4. House rules (learned the hard way, again)

**New this session (the ontology as data — six review rounds; memory you can
see — five):**

- **A scripted fold-in is not done until every file is checked.** Several
  edits in one python `edit()` call silently never ran (the call asserts
  every anchor and writes only at its end; a later anchor missed → NOTHING
  of that call landed — twice, in two rounds, found by the reviewer). After
  every scripted fold: `git diff --stat` against the intended list AND grep
  each file for the key phrase. One file per call.
- **A refresh is never a navigation.** "Keep the old data while the new
  loads" is right ONLY when the target is the SAME entity — a Back or a
  breadcrumb to another entity must clear it, or a failed navigation shows
  the wrong entity under the new cursor. Likewise a latest-token alone does
  not stop a late answer: a newer navigation must ABORT and INVALIDATE the
  pending lookup (Playwright with a held response proves it).
- **"Fresh as of" is a claim about data on screen.** A parent must not stamp
  the time before any result; a pane stamps only when its own data lands
  visibly; a failed refresh keeps the previous data and says so; a health
  answer WITHOUT the field is "unknown", never "off".
- **Fails closed for posture.** A bind detector that maps "cannot parse the
  host" to loopback fails OPEN; only `localhost` and a loopback IP are
  loopback. A fixture seed must refuse an existing database at its REAL
  locations (current and legacy names) BEFORE anything opens or renames it
  — the first fix checked `<data>/db`, which is not where the database is.
  And `pkill -f "<pattern>"` in a compound command matches its OWN shell
  (exit 143, again): kill by a bracket pattern, in a command of its own.
- **A regression test must name the case that fails under the old code.**
  "Tested at exactly 20 and 21" passed with the old truncation logic because
  the anchors were #1, #11, #19, #21 — the failing anchor was #20. When a
  reviewer says "the test would pass without the fix", re-derive which
  input exercises the bug before adding the case.
- **Review rounds converge; each one finds smaller things — budget for
  them.** G2 → G2b → G2c → G2d → G2e/f: 7, 8, 5, 1, 0 P1s. Ask each
  confirmation round the SAME narrow question (fixed? test that fails
  without it? NEW defects only) and give it the fold-in diff + the
  dispositions. The round that found the real bug was the FOURTH (a stale
  legacy marker selecting the migration). Do not skip it to save time.
- **"Atomic", "fixed", "proven" are claims until a test fails without the
  fix.** Every disposition names its test; when a reviewer says
  "partial", the gap was always a test that passed under the old code.
  Build the fixture that FAILS first (the v4 SHAPE, the raw v10 meta
  table, the legacy-named marker), then fix.
- **The migration has TWO questions, not one**: REFUSE a newer database
  (the HIGHEST marker across every meta table that exists — current and
  legacy names — read BEFORE any rename/carry/DDL/write) and SELECT the
  migration (the marker that SURVIVED the carry — the current table's).
  Using the highest for both let a stale legacy `5` skip the v5 step on a
  v4 shape and stamp it v5. Both have raw fixtures.
- **A whole-node digest can be vacuous**: `RETURN m` comes back as a
  typed `lbug.Node` (`Properties map[string]any`), not a map — a type
  assertion to `map[string]any` yields nil and hashes nothing. Hash
  every field per table (JSON-encode values — `fmt.Sprint` + `|` cannot
  tell `['x','y']` from `['x y']`), print per-table digests so a mismatch
  names its table, and ASSERT the digest is mutation-sensitive (one
  changed field, one ambiguous list pair).
- **A second LadybugDB connection can read an older snapshot than a live
  writer**: a raw connection opened while another driver held the
  database did not see that driver's latest write. Proof and test helpers
  close the writer before reading through another connection.
- **`DROP TABLE` for a faithful fixture, never `DETACH DELETE`**: an
  emptied v5 is not v4. Probe the starting shape raw (the queries that
  MUST fail) before migrating it.
- **One rule, one place**: resolving a type reference (key verbatim,
  name/aliases normalized + case-folded, blanks excluded) lives in
  `internal/typeref` and is used by the service's collision check AND
  both drivers' resolvers — three copies drifted within one slice.
  `internal/domain` is stdlib-pure (`TestPurity`); `internal/textutil`
  stays one function — a new leaf package with an AGENTS.md and a test
  file is the right home (the gates require both).
- **Enforce a cap at ONE boundary** and count structured verdicts, never
  prose (`strings.Contains(refusal, "beyond the cap")` inflated the count
  when an unrelated refusal mentioned the cap). A snapshot that keeps
  pointers is not copy-on-write — a status mutation in place leaked a
  promotion through the fake's rollback.
- **A lock-bypassing "Locked" helper is for transaction bodies only**;
  preparation reads through the driver-locking variant and the
  transaction rechecks. Hold the service mutex through the driver COMMIT
  (an operator decision could retire a type between preparation and
  commit); the driver still revalidates every assignment, new rows too,
  after the batch's own promotions — defense in depth is a test
  ("prepare → retire on the driver → commit refused").
- **Contract-first means the contract carries EVERY behaviour the handler
  has**: the 403 on an exposed bind and the typed acceptance codes were
  P1s twice. `CONTRACT_CHANGE=1 task codegen`, then exercise the new
  response through the GENERATED client in the server test.
- **The web client sends no bearer by design** — say so in the card
  (401 → the token hint; 403 `token_required` → the exposed-bind hint)
  and test both; validate every PATCH answer (the decided id + the fields
  shown; enum codes) before showing success.
- **Limits clamp silently**: both drivers clamp a list limit above 500 to
  100 — a collision scan with 1000 read 100 of 128 accepted types. Pass
  the domain constant.
- **An edit script that aborts on one bad anchor skips every edit AFTER
  it — and a conditional `edit(...) if False else None` skips the whole
  call**: two design.md fold-ins silently never ran and were caught only
  by a later grep. After every scripted fold: `git diff --stat` against
  the intended list AND grep for the key phrases.

**Carried forward (still true):**

- **A lane that "runs" is not a lane that ranks** — `QUERY_VECTOR_INDEX`
  returns insertion order; `ORDER BY distance` yourself; `FLOAT[E]` reads
  back float32. **Real embeddings are opt-in by the task**
  (`ALAYA_RECALL_REAL=1`), one real embedder per test process, never
  closed under a live recall. **The sources are what the network serves**
  — probe them live; pin every digest; stage → verify → smoke → rename.
  **The setup lives in the daemon binary** (`zbotd --setup`; the CLI
  spawns it). **The budget is a living constraint** (parallelism IS the
  budget; real-driver tests gated by `ALAYA_DRIVER=ladybug`).
- **The name is Alaya.** Each rename is a full change with two-generation
  seams (rule 5.7's explicit list). **A meta table rename runs BEFORE
  anything reads meta** (`legacy_meta_test.go` locks the order). **Prove
  a data migration on a COPY of the real database** — now: clone the
  supplied copy, never migrate it in place. **The daemon has no lock** —
  stop every daemon before the first start of a renamed build.
- **A `tea.Cmd` never touches the `Model`**; never `tea.NewProgram` in a
  unit test; a package-level `TestMain` that exits 0 runs ZERO tests and
  prints `ok` — gate per test. **A fixture user `t.Cleanup`s its stop.**
- **The budget gate is a WARM-run budget** without `-race`; warm the
  suite once before judging; never raise the line on a cold reading.
- **The fixture recipe for a throwaway daemon**
  (`internal/apiconformance/daemon.go`): `CGO_ENABLED=1`; `<home>/config.yaml`
  STRICT (`engine: eino`); the embedded core loads its official `fts`
  extension from `~/.lbdb/extension/…` (seed a fake `HOME` from it;
  `task setup:alaya`); start from `backend/`; the tokenizer cache follows
  `HOME`; stop = cancel → SIGTERM → wait → SIGKILL.
- **A FOREGROUND child shares your process group**; `exec.CommandContext`
  cancels with SIGKILL; `case <-ch:` on an `error` channel is a discard.
  **A detached-start test registers its reaper BEFORE any `Fatal`**; a
  test binary is the stand-in for a daemon that exits at once.
- **Run `task verify` with the stack STOPPED** — kill with the bracket
  pattern `pgrep -f "[a]ir -c|[t]mp/air/zbotd|[v]ite.js"` in a command of
  its own (a kill loop in a compound command killed its own shell, exit
  143); a concurrent Playwright run starves verify of inotify handles.
- **`scripts/backend-gates.sh` calls bare `task`** — `PATH="$HOME/go/bin:$PATH"`;
  every backend task needs `dir: backend`; `go build ./cmd/x/` without
  `-o` drops a binary in the cwd. **errcheck's `check-blank` flags `_, _ =
  f()`**; errorlint wants `%w`. **Goroutine suites run under `-race`.**
- **Rule 5.5b matches the import TOKEN**; rule 5.7 flags the retired
  names ANYWHERE outside the seam files — including a test's legacy
  table name and a signoff quoting the operator's seed heading: put
  legacy-named fixtures in the seam file and paraphrase.
- **The generated client's `…WithResponse` variant of a stream does
  `io.ReadAll`** — streams use the raw `Client` + `sse.Stream`.
  **Two-sided coverage is per `clients:`.** **Spec deltas assert only what
  the handler does.**
- `openspec validate <name> --strict` is positional; requirement text ≤
  500 chars (move the code lists into scenarios). Reviewers are read-only
  with NO shell: diffs to `/tmp/*.diff`, SUPPLY the command output they
  ask for. **Stage explicitly** — never `git add -A`; **`git checkout --
  file` on an UNSTAGED edit discards it** (it ate a Playwright spec once).
  Push when the operator says.

## 5. Key files

```
openspec/changes/archive/2026-11-29-memory-browse/{proposal,design (the UI plan first-class),tasks,findings (G1, G1b, G2, G2b, G2c, G2d),signoff}.md + specs/{api-contract,memory-browse,desktop-shell}/spec.md
contracts/openapi.yaml (0.5.0: the four browse routes, wire schemas from the domain types, LoopbackOnly, the NoStore header, 400 on every bound operation); contracts/conformance-scenarios.json (20 scenarios / 3 gaps)
backend/alaya/{browse.go (BrowseRecall/BrowseHistory/BrowseAbout — the walk, the end-point truncation),open.go (LegacyDirNames),browse_test.go (parity on the keyword+graph lanes; the chain at 20 and 21 from #1/#10/#20/#21),AGENTS.md}
backend/internal/server/{memory_handlers.go (guardBrowse before binding, typedBindingError, writeBrowseError, browseID/withinLength in characters),memory_test.go,server.go (guardBrowse outside guardMutations; HandlerWithOptions)}
backend/cmd/zbotd/{main.go (exposedBindFor fails closed; the seed branch before alaya.DataDir),seed.go (seedTargetFresh over current+legacy names; revisions),alaya_reader.go,bind_test.go}
backend/internal/apiconformance/{daemon.go (the seed step with the fixture's env),scenarios_browse.go,testdata/memory-seed.json (two neighbours, a corrected record)}
backend/internal/typeref/{typeref.go,typeref_test.go,AGENTS.md}   # THE resolver rule (knowledge-ontology)
frontend/src/features/memory/{memory-rules.ts (grouped neighbours, the layout, the cursor, the latest guard, markerId),Memory.svelte,SearchPane.svelte,RecordCard.svelte,GraphPane.svelte,Neighbourhood.svelte}; frontend/src/features/chat-stream/{steps.ts (parseRecallOutcome — strict),RecallOutcome.svelte,WorkSteps.svelte}
frontend/src/shared/api/client.ts (the browse calls with AbortSignal; abort-as-silent incl. a body-read abort); frontend/src/app/{App.svelte (view 'memory'),Sidebar.svelte (the Memory row, aria-current)}; frontend/src/entities/session/session.svelte.ts (knows)
frontend/tests/{memory-browse.spec.ts (13: both scenarios, every state, keyboard, rail, drawer, axe, the debounce under a paused clock, unmount + body-read aborts, failed Back, the held lookup),work-recall.spec.ts,unit/memory-rules.test.ts}
docs/karta-feature-deck.html; docs/development/cli.md (Browsing memory); docs/product/product-context.md; docs/architecture/memory-graph-ladybugdb.md (the read surface)
openspec/changes/archive/2026-11-29-knowledge-ontology/; openspec/specs/{alaya,alaya-binding,alaya-contracts,alaya-distillation,alaya-recall,alaya-tools,api-contract,desktop-shell,memory-browse}/spec.md
openspec/changes/archive/2026-11-29-{memory-recall-embeddings,rename-khosha-alaya,rename-chitta-khosha,tui-observe}/; openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity,cli-foundation,cli-lifecycle,rail-peek,client-conformance}/
~/.zbot/data/alaya   # the operator's graph: 1,172 records / 83 entities / 69 relationships / 110 contributions; registry at the final shape (24 types)
~/.zbot/data/cache/{onnxruntime/1.16.1/linux-amd64/libonnxruntime.so.1.16.1, fastembed/fast-bge-small-en-v1.5/}
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: MEMORY YOU CAN SEE (memory-browse shipped after five review
rounds: contract 0.5.1 — four read-only routes over Alaya on the GET policy —
and the Memory view in the main navigation: Search shows what an agent's
recall would find with provenance and the revision chain, Graph browses and
centres on entities with their neighbourhood; the Work tab shows the
memories each recall returned), after THE ONTOLOGY IS DATA
(knowledge-ontology, six rounds) and semantic recall; the capability is
Alaya; the queue is EMPTY; the binding decisions (D-O1–D-O12, D-MB1–D-MB11
taken), the open items, the house rules (check every file after a scripted
fold; a refresh is never a navigation; fresh-as-of is a claim about data on
screen; fails closed for posture; a regression test must name the case that
fails under the old code), the file map.

First: restart the dev stack (separate command from any kill), open the
Memory view on the operator's real graph.

Two things are mine to decide, do not do them for me: (1) the tracked
backend/zbotd is five wire kinds old — rebuild and commit once, or drop the
artifact; (2) the next change. The candidate is slice 3 of the memory-recall
plan (§2): distill-relations — relationship types proposed and gated by the
registry, relationships with confidence + evidence + properties, alias-aware
endpoints, Mentions written, rename, traversal. Propose it (openspec
propose, G1 → apply → G2 → confirmation rounds → verify) on my word.
Decisions D-O1–D-O12 and D-MB1–D-MB11 are taken; slice 3's are not.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L…, D-M…,
D-G…, D-N…, D-W…, D-T1–T6, D-K1–K8, D-A1–A8, D-MR1–3, D-E1–8,
D-O1–O12, D-MB1–11) are not re-asked. Watch the budget gate: 28.7–29.9 s
of 32 warm; never raise the line; 33 s is my call. Stage files explicitly —
never `git add -A`. Push only when I say (102 commits are waiting).
```
