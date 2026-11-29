# Session Handoff — Karta, 2026-11-30 — THE ONTOLOGY IS DATA (knowledge-ontology shipped after six review rounds; the capability is Alaya, semantic recall is on); the queue is empty; next: distill-relations on the operator's word

> Written at the end of the session that shipped `knowledge-ontology`
> (operator: "memory layer + recall — (1) embeddings, (2) dynamic
> ontology, (3) better graph relationships"), after
> `memory-recall-embeddings`, the two renames (Chitta → Khosha → Alaya),
> the TUI and the three parity changes. Delete after reading. Decision
> records: `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped),
> `docs/architecture/memory-graph-ladybugdb.md`.

## 1. Where everything stands

**No active OpenSpec change. The queue is empty.** The newest archive:
`openspec/changes/archive/2026-11-30-knowledge-ontology/` (before it:
`memory-recall-embeddings`, `rename-khosha-alaya`, `rename-chitta-khosha`,
`tui-observe`, the three parity changes). `origin/feature/provider-plane-and-model-catalog`
is at `0f85030` + **84 unpushed commits** (NOT pushed — the operator
pushes). The dev stack is STOPPED (verify ran with it stopped). `openspec
validate --specs` green. Budget gate **28.9–29.3 s of 32** warm.

**The memory's types are data** (`knowledge-ontology`, archived; six
review rounds — G1 8P1/1P2, G2 7P1/2P2, G2b 8P1/3P2, G2c 5P1/3P2, G2d
1P1/3P2, G2e/f ready). An `OntologyType` registry in the alaya LadybugDB
(schema v5, identity `(kind,key)`, id `kind:key`) seeded with the seven
entity roots and ten relation roots, each with a definition; every type
name already stored is registered verbatim as a **retired, legacy** entry
for review (frequency is not approval). `Entity.type` stays the coarse
root; `Entity.ontology_type` carries the precise key, searched by a type
or any accepted descendant. The distiller's prompt carries the registry
and an authoritative output contract; the model reuses or proposes ≤ 3
entity types per session (the cap enforced by the SERVICE — the fourth
and later refused by name, no vote); a proposal is one vote per session
and counts only when name + parent + definition match; the third matching
session accepts it and the crossing batch assigns the promoted type; the
operator accepts earlier, and re-accepts a retired name after review
(after revalidating the hierarchy and the alias space — typed 409s
`ancestor_not_accepted`, `name_collision`). An undeclared type gets ONE
correction completion, then a named failure — never `other`. Caps are
visible (128 accepted / 64 pending); at the accepted cap a candidate is
BLOCKED — a persisted `accepted_limit` row a later vote does not
override. One transaction per session (`s.mu` held through preparation
and the driver commit; the marker read through the driver lock, rechecked
in the transaction; every entity assignment rechecked after the batch's
own promotions), one outcome event with the committed ids; marker rule:
success and dead-letter terminal, a failed attempt retryable. Contract
**0.4.0** (`GET /api/knowledge/types[?kind&status]`, `GET …/{id}` with
its proposals, `PATCH …/{id}` with six typed 409 codes, `token_required`
403 on an exposed bind); the eighth agent tool `knowledge_schema`;
Settings → Advanced "Knowledge types" card (quota, evidence, both
decisions, validated answers) through the shared transport; conformance
scenario `knowledge.types` on both clients. Rollout proven on a CLONE of
the operator's graph (24 types = 17 roots + 7 legacy relation labels;
every field hashed and identical) and on a synthetic v4 SHAPE; the
operator's live database is at the intermediate v5 shape the dev stack
wrote — the first start of the final daemon recreates the registry tables
(it is the REPAIR proof, run on the clone). **The stack has not been
restarted on the final build yet** — do it (§4) when work resumes.

**Semantic recall is ON** (`memory-recall-embeddings`): `zbot daemon
setup` provisions the ONNX runtime (NuGet) and `bge-small-en-v1.5`
(Hugging Face), digest-pinned; the daemon's gate attaches the producer
only when the pipeline is proven; health / `zbot daemon status` / Settings
→ Advanced show the state with closed reason codes; three lane defects
fixed (vector index ranked by insertion; MMR swamped the fused relevance;
`FLOAT[]` read as zeros) — the real model scores the paraphrase fixtures
nDCG@10 0.938.

**The capability is Alaya** (`backend/alaya`, `alaya_tool_invoked`,
`alaya:`, `<data-dir>/alaya`, gates rule 5.7 keeps both retired names
inside the renames' seams). The conformance manifest: 18 scenarios / 3
gaps (`analysis.precedence` deferred, `tokenizer.cache-location` partial,
`chat.default-model` open).

## 2. Operator decisions (binding)

Unchanged: D-U1…U7; D-T1…T6; D-P1–P6 + the D-P1 amendment; D-R1–R7;
D-C1–C6; D-L1–L8; D-M1–M6; D-G1–G6; D-N1–N6; D-W1–W6; D-K1–K8;
D-A1–A8; D-MR1–3; D-E1–8. **Taken as recommended this session — D-O1–D-O12
(knowledge-ontology)**: ontology-as-data in the same LadybugDB; the
coarse root non-breaking + the precise key; legacy names retired, readable,
non-assignable; the distiller reuses or proposes ≤ 3/session (enforced by
the service); one correction completion then a named failure; a pending
proposal is a reference, the crossing batch assigns; votes match
name + parent + definition, promotion at the third; quotas visible with a
sticky cap block; one transaction per session and ONE event; a narrow
`OntologyService` injected into the server with typed 409s and the
shutdown token pattern; rename, relation proposals, the relation write
gate, `Mentions`, traversal → slice 3. Plus the fold-ins the reviews
forced into the design: the retryable failed-attempt marker; `s.mu`
through the commit; the omitted-entity rule (refused with no ancestor →
omitted and reported, no links under any spelling); the newer-schema
refusal before ANY write (read from every meta table, the highest
refuses, the SURVIVING marker selects the migration); the id-first typed
upsert; retired-name acceptance with revalidation. **Settle names before
renaming** — Alaya is final unless the operator writes a decision.

**Proposed to the operator, NOT yet decided**: slice 3 `distill-relations`
(relationship types proposed and gated by the registry, relationships
with confidence + evidence + properties, alias-aware endpoints,
`Mentions` written, rename, traversal, a "refused proposals" listing on
the card). Propose it when the operator says so.

## 3. Open items (prioritized)

1. **Restart the dev stack on the final build** (stopped for verify):
   `(cd backend && setsid nohup env CGO_ENABLED=1 ~/go/bin/air -c
   .air.toml > /tmp/air.log 2>&1 < /dev/null &); (cd frontend && setsid
   nohup pnpm dev > /tmp/vite.log 2>&1 < /dev/null &)` — in a command
   SEPARATE from any kill. The first daemon start recreates the
   operator's registry tables (the intermediate v5 shape → the final
   one; proven on the clone).
2. **The operator's call — the tracked `backend/zbotd`** (2026-11-25)
   predates both renames, the health change and the types surface. NOT
   rebuilt (never commit a rebuild). Rebuild and commit once or drop the
   artifact.
3. **Slice 3 `distill-relations`** (§2) — on the operator's word.
4. **Recall follow-ups**: the worker embeds resource-index records too
   (no kind predicate); kind-scoped recall's vector candidates come from
   a kind-agnostic top-100.
5. **`chat.default-model`** — the one open contract gap.
6. Small: the operator's write-once seed
   `~/.zbot/config/prompts/tools.md` still heads its memory section with
   the first retired capability name — user content, edit by hand; the
   chat's analysis chip clips at the 360 px centre floor; the 6 px
   separator's WCAG 2.5.8 status; the daemon log is not rotated; TUI
   slice 2; the macOS runtime entry path is unverified; linux-arm64 is
   not provisioned by the setup; **not done from G2c** — a lock-entry
   regression test for `Distilled` (the transaction's recheck makes the
   lock an efficiency property, not a correctness one).
7. Then: the parked `agent-behavior-hardening` (delete the legacy loop —
   closes F-26; pin fabrication); soak on `adk`; S2
   `intent-contract-v2`; the receipts regex false positive; the
   operator's `research-agent.example.md` `tools: []`; vendoring the
   tokenizer lib's init.

## 4. House rules (learned the hard way, again)

**New this session (the ontology as data — six review rounds):**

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
openspec/changes/archive/2026-11-30-knowledge-ontology/{proposal,design,tasks,findings (G1, G2, G2b–G2f tables),signoff}.md + specs/{alaya-distillation,api-contract}/spec.md + research-prior-art.md, research-design-draft.md
backend/alaya/{ontology.go (DecideOntologyType, checkAcceptableLocked, typeRefs),ontology_proposals.go (evaluateProposal, the cap, the sticky accepted_limit row),apply.go (prepareDistillationLocked, omittedIDs, dropOmittedMentions, affectedIDs, emitOutcome, proposalAccount, cappedProposals),kg.go (UpsertEntity resolves the reference first),store.go (the driver interface incl. Distilled/DistilledLocked/UpsertEntity),fake_apply.go (COW snapshot, bumpEntityLocked),fake_ontology.go (proposalLess),AGENTS.md}
backend/alaya/internal/ladybug/{db.go (initSchema: effectiveVersionAtOpen → refuse → rename/carry → versionAtOpen → DDL → v5 step),legacy_meta.go,ontology_store.go (seed, legacy registration, resolveOntologyTypeLocked),ontology_write.go (proposals, markers),apply_store.go (the transaction; id-first upsertEntityLocked),kg_store.go,AGENTS.md}
backend/internal/typeref/{typeref.go,typeref_test.go,AGENTS.md}   # THE resolver rule
backend/internal/domain/{ontology.go,distillation.go,memory.go (EntityUpsert.ID)}; backend/distiller/{distiller.go (logBatch),extract.go (no slicing),prompt.go,governance_test.go,testdata/ontology-governance.json,AGENTS.md}
backend/internal/server/{knowledge_handlers.go,knowledge_test.go (the 403 and the typed 409s through the generated client)}; backend/internal/apiconformance/scenarios.go (scenarioKnowledgeTypes)
contracts/openapi.yaml (0.4.0: knowledge types, six conflict codes, the 403); contracts/conformance-scenarios.json (18 scenarios / 3 gaps)
frontend/src/features/settings/advanced/KnowledgeTypesCard.svelte; frontend/src/shared/api/client.ts (decideKnowledgeType: the validated discriminated result); frontend/tests/knowledge-types.spec.ts (5 tests)
docs/development/cli.md (The knowledge ontology); docs/architecture/memory-graph-ladybugdb.md
openspec/specs/{alaya,alaya-binding,alaya-contracts,alaya-distillation,alaya-recall,alaya-tools}/spec.md
openspec/changes/archive/2026-11-29-{memory-recall-embeddings,rename-khosha-alaya,rename-chitta-khosha,tui-observe}/; openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity,cli-foundation,cli-lifecycle,rail-peek,client-conformance}/
~/.zbot/data/alaya   # the operator's graph: 1,172 records / 83 entities / 69 relationships / 110 contributions; at the INTERMEDIATE v5 shape until the final daemon's first start
~/.zbot/data/cache/{onnxruntime/1.16.1/linux-amd64/libonnxruntime.so.1.16.1, fastembed/fast-bge-small-en-v1.5/}
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: THE ONTOLOGY IS DATA (knowledge-ontology shipped after six
review rounds: an OntologyType registry in the alaya database, the
distiller proposes and votes types into it, one transaction per session,
contract 0.4.0 with the knowledge types surface and the Settings card;
semantic recall is on; the capability is Alaya); the queue is EMPTY; the
binding decisions (D-O1–D-O12 taken), the open items, the house rules
(review rounds converge — budget for them; "fixed" is a claim until a
test fails without the fix; a migration answers two questions — refuse
the highest marker, follow the surviving one; hash every field and
assert the digest is mutation-sensitive; one rule, one place; a cap at
one boundary counted structurally; the contract carries every behaviour
the handler has), the file map.

First: restart the dev stack (separate command from any kill); its first
daemon start repairs the operator's registry tables (proven on a clone).

Two things are mine to decide, do not do them for me: (1) the tracked
backend/zbotd is four wire kinds old — rebuild and commit once, or drop
the artifact; (2) the next change. The candidate is slice 3 of the
memory-recall plan (§2): distill-relations — relationship types proposed
and gated by the registry, relationships with confidence + evidence +
properties, alias-aware endpoints, Mentions written, rename, traversal.
Propose it (openspec propose, G1 → apply → G2 → confirmation rounds →
verify) on my word. Decisions D-O1–D-O12 are taken; slice 3's are not.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L…, D-M…,
D-G…, D-N…, D-W…, D-T1–T6, D-K1–K8, D-A1–A8, D-MR1–3, D-E1–8,
D-O1–O12) are not re-asked. Watch the budget gate: 28.9–29.3 s of 32
warm; never raise the line; 33 s is my call. Stage files explicitly —
never `git add -A`. Push only when I say (84 commits are waiting).
```
