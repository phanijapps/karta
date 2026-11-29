# Session Handoff — Karta, 2026-11-30 — SEMANTIC RECALL IS ON (memory-recall-embeddings shipped; three lane defects fixed; the memory capability is ALAYA); the queue is empty; next: knowledge-ontology, then distill-relations

> Written at the end of the session that turned the memory's vector lane
> on for real (operator: "go with memory_recall plan"), after the two
> renames (Chitta → Khosha → Alaya), the TUI and the three parity
> changes. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change. The queue is empty.** The newest archive:
`openspec/changes/archive/2026-11-29-memory-recall-embeddings/` (before
it: `rename-khosha-alaya`, `rename-chitta-khosha`, `tui-observe`, the
three parity changes). `origin/feature/provider-plane-and-model-catalog`
is at `6dd7638` + **67 unpushed commits** (NOT pushed — the operator
pushes). The dev stack is RUNNING on the renamed daemon with the producer
ON. `openspec validate --specs` 38/38.

**Semantic recall is ON** (`209fe75`, `bdcfb2a`, `eed273f`, `0cc054e`;
archived `2026-11-29-memory-recall-embeddings`). `zbot daemon setup` runs
`zbotd --setup`, which fetches two digest-pinned artifacts once under
the home — the ONNX Runtime from Microsoft's NuGet package
(`Microsoft.ML.OnnxRuntime/1.16.1`: the only official source with the C
API this network reaches — PyPI/conda link it statically, the GitHub repo
404s, fastembed-go's model bucket answers 403) and
`BAAI/bge-small-en-v1.5` from Hugging Face (five files, each SHA-256
pinned) — stages, verifies, smoke-embeds, moves into place. The daemon's
gate attaches the producer only when the model maps, the artifact is
complete, the runtime is installed, the embedder initializes and a smoke
embedding succeeds; otherwise `/healthz` says `memory.embeddings: off`
with a closed reason (`cold_cache | init_failed | no_model`), the model
and `pending` — `zbot daemon status` and the new Settings → Advanced
"Semantic recall" card show it. The worker drains at start (110 records
in ≈10 s on this machine), survives a poison record (3 attempts, then
skipped until restart), and `Close` waits for the batch in flight without
releasing the model under a live recall. Contract 0.3.0 (CONTRACT_CHANGE);
conformance scenario `health.memory-embeddings` for both clients.

**Three defects the real model exposed, fixed at the source** — the
reason the lane had looked useless (F-30): LadybugDB's
`QUERY_VECTOR_INDEX` returns rows in INSERTION order with correct
distances and the driver took position for rank (the lane had NEVER
ranked); MMR replaced the fused relevance with a raw cosine on a different
scale (the diversity term swamped it — now the normalized fused score is
the relevance, embeddings feed diversity only); `FLOAT[E]` columns read
back as float32 and `asFloat` returned zero (MMR ran on zero vectors).
With the fixes: six stem-disjoint paraphrase fixtures nDCG@10 **0.938**,
the core cases **0.877** (was 0.829).

**The harness tells the truth**: `task test:alaya:recall:real`
(`ALAYA_RECALL_REAL=1`) runs the real model and enforces the paraphrase
floors, failing closed when the cache is cold; `task test:alaya:recall`
and the plain `go test` stay on the deterministic fake (budget) and report
the vector cases as not evaluated; a garbage embedder fails them.

**The capability is Alaya** (two renames this session; `backend/alaya`,
`alaya_tool_invoked`, `alaya:`, `<data-dir>/alaya`, graph schema v4, six
spec capabilities; gates rule 5.7 keeps both retired names inside the
renames' seams). Earlier: the TUI, `web-replay-parity`, `daemon-parity-2`,
`contract-parity`. The conformance manifest: 17 scenarios / 3 gaps
(`analysis.precedence` deferred, `tokenizer.cache-location` partial,
`chat.default-model` open).

**The knowledge graph's truth today** (grounded for slice 2): entity
types are a closed 7-value enum, relationship types are free snake_case
with a suggested list — no registry, no hierarchy; distillation writes
relationships by NAME (`resolveOrCreate` creates an `other` entity on a
typo), with no confidence/evidence/properties, max 20, inverse duplicates
trusted to the prompt; the `Mentions` edge table is declared but never
written. Re-derive from `backend/alaya/kg.go`, `backend/distiller`.

## 2. Operator decisions (binding)

Unchanged: product/engine; D-U1…D-U7; D-T1…D-T6; D-P1–D-P6 + the D-P1
amendment; D-R1–D-R7; D-C1–D-C6; D-L1–D-L8; D-M1–D-M6; D-G1–D-G6;
D-N1–D-N6; D-W1–D-W6; D-K1–K8; D-A1–A8. **Taken this session (operator:
"go with memory_recall plan") — as recommended**: memory-recall-embeddings
**D-MR1–D-MR3** (the model stays bge-small-en-v1.5; the reranker stays
off; setup is explicit, never automatic) and **D-E1–D-E8** (the state
rides health with a closed reason enum; the drain; the five-file cache
check with staged verified fetches; the shutdown handshake that never
releases the model; the opt-in real-mode harness with one embedder per
process; nothing changes for the agent; the two lane defects fixed).
**Settle names before renaming** — Alaya is final unless the operator
writes a decision.

**Proposed to the operator, NOT yet decided** (slices 2 and 3 of the
memory-recall plan, in order): `knowledge-ontology` (a dynamic ontology +
taxonomy registry — entity AND relationship types with definition,
aliases, parent — auto-grown by the distiller) then `distill-relations`
(relationships with confidence + evidence + properties, typed by the
registry, alias-aware, `Mentions` written). Propose slice 2 when the
operator says so.

## 3. Open items (prioritized)

1. **The operator's call — the tracked `backend/zbotd`** (2026-11-25)
   predates both renames AND the health change: it emits a three-names-old
   wire kind and reports no memory state; NOT rebuilt (the standing rule:
   never commit a rebuild). Rebuild and commit once (`cd backend &&
   CGO_ENABLED=1 go build -o zbotd ./cmd/zbotd`) or drop the artifact —
   the dev stack (air → `tmp/air/zbotd`) and `go run` build their own.
2. **The memory-recall plan, slices 2 and 3** (§2) — propose
   `knowledge-ontology` on the operator's word.
3. **Recall follow-ups from the G2 review**: the worker embeds and counts
   resource-index records too (a kind predicate on the scan); a
   kind-scoped recall's vector candidates come from a kind-agnostic
   top-100 (a larger k for `Kinds`-scoped recalls).
4. **`chat.default-model`** — the one open contract gap (small,
   contract-first).
5. Small: the operator's write-once seed `~/.zbot/config/prompts/tools.md`
   still heads its memory section `## memory (chitta)` — user content,
   edit by hand; the chat's analysis chip clips at the 360 px centre
   floor; the 6 px separator's WCAG 2.5.8 status; **the budget gate at
   28.7–28.9 s of 32 warm** after the planned mcpclient shave (headroom
   for the next slice); the daemon log is not rotated; TUI slice 2; the
   macOS runtime entry path is unverified; linux-arm64 is not provisioned
   by the setup.
6. Then: the parked `agent-behavior-hardening` (delete the legacy loop —
   closes F-26; pin fabrication); soak on `adk`; S2
   `intent-contract-v2`; the receipts regex false positive; the
   operator's `research-agent.example.md` `tools: []`; vendoring the
   tokenizer lib's init.

## 4. House rules (learned the hard way, again)

**New this session (turning the vector lane on):**

- **A lane that "runs" is not a lane that ranks.** F-30 ("vector-
  insensitive floors") was a symptom: LadybugDB's `QUERY_VECTOR_INDEX`
  returns rows in INSERTION order with correct distances and the driver
  took the row position for the rank. A probe with three axis vectors
  (one query per axis) shows it in a minute. Any index query: `ORDER BY`
  the distance yourself and sort again. `FLOAT[E]` columns read back as
  **float32** — `asFloat` knew only float64 and returned zero, so MMR
  had run on zero vectors since it was built.
- **MMR's relevance is the pipeline's fused score**, normalized to the
  candidates' best so relevance and diversity share a scale; the
  embeddings feed the diversity term ONLY. A raw cosine on a different
  scale (cosines ~0.6 vs fused ~0.03) lets the diversity term pick the
  page.
- **Real embeddings expose what a fake cannot** — but the REAL model is
  opt-in by the task (`ALAYA_RECALL_REAL=1`), never by cache presence:
  an ONNX init inside the plain `go test ./...` is the budget gate. ONE
  real embedder per test process (`sync.Once`), never closed
  (`DestroyEnvironment` unloads the library under live sessions); the
  tests stay parallel — the instance opens a session per call. Dropping
  `t.Parallel()` from a five-run harness cost 5 s; parallelism IS the
  budget.
- **The sources are what the network serves — probe them live before
  designing a fetch.** fastembed-go v1.0.0's model bucket answers 403
  (its issue #14); `github.com/microsoft/onnxruntime` 404s from here
  while other repos answer; PyPI and conda-forge link the runtime
  statically into Python (no `libonnxruntime.so`). Microsoft's NuGet
  `Microsoft.ML.OnnxRuntime/1.16.1` carries the C-API library (≈112 MB
  for every platform); Hugging Face `BAAI/bge-small-en-v1.5` is public
  (the `Qdrant/*` repos answer 401). Pin every digest; stage inside the
  cache, verify, smoke-embed through the staged copy, then `os.Rename`
  into place — so "directory present" implies "complete and working",
  the invariant fastembed assumes (its own check is "directory exists").
  fastembed OPENS `model_optimized.onnx` + four tokenizer/config files —
  name THOSE in a completeness check.
- **The setup lives in the daemon binary** (`zbotd --setup`); the CLI
  spawns it with `daemon start`'s spec and returns its status — rule
  5.5b bans alaya/config imports in `cmd/zbot`, the CLI is contract-only
  by spec, and the tokenizer's package init would write `~/.cache` on
  every `zbot` run. `daemon setup` has NO detached-needs-home guard (it
  never detaches) — the G2 P1 was exactly that guard refusing the
  documented bare command; test the documented invocation, not just the
  flag-bearing one.
- **A fetch-able artifact is a two-part question**: the model AND the
  runtime it dlopens. Nothing provisioned the ONNX runtime before this
  slice, so the producer could never have started on a fresh machine —
  `ldconfig -p | grep onnxruntime` is the first probe.
- **Never close the embedder's model in `System.Close`**: a recall's
  `EmbedQuery` may be in flight on another goroutine and
  `DestroyEnvironment` unloads the shared library under live sessions (a
  native use-after-free). Process exit reclaims it; a single-threaded
  owner (the setup step) may close it.
- **A poison record must not end the drain**: a batch the model rejects
  falls back to one-by-one AND the fallback must return the batch's
  fullness (a "short" return ended the drain on every poison batch —
  G2 P2); a record failing 3 times is skipped until the next start.
- **The budget is a living constraint**: this slice added ~0.5 s to a
  suite at the line; the planned shave was `internal/mcpclient`'s two
  deadline tests (a real 2 s product timer each → `StragglerGrace` is a
  prober field now, the tests run with 300 ms + 300 ms; 5.3 s → 2.4 s).
  Keep the harness's seeded runs parallel and the real-driver tests
  gated (`ALAYA_DRIVER=ladybug`), or the budget pays for a LadybugDB
  open per test.
- **The tokenizer library's init logs `CachedDir` to stderr and creates
  `~/.cache/tokenizer`** on every process that imports alaya (the
  `tokenizer.cache-location` gap, unchanged) — expect the noise in CLI
  output; `GO_TOKENIZER` pins it under the home for launched daemons.
- **A kill loop in a compound command kills its own shell**: `pgrep -f
  "[a]ir -c|…"` matched the restart text later in the SAME command line
  (exit 143). Kill in one invocation, restart in the next.

**From the two renames (earlier this session):**



- **The name is Alaya. Chitta → Khosha → Alaya cost two wire changes and
  two migrations in one day; each rename is a full change (propose → G1
  → apply → G2 → verify → archive). Settle a name BEFORE renaming.**
- **A rename's own literals are its seams** — and the second rename
  made each a two-generation seam: `DataDir` (`khosha/` else `chitta/`),
  the meta-table probe (`KhoshaMeta` else `ChittaMeta`), the config
  pre-pass (both former keys), rule 5.7 (both names + the mangled change
  name). The blanket replace skips them BY AN EXPLICIT LIST (design
  D-A6), never "the seams" — and it also mangles the PREVIOUS change's
  name inside pointers (`rename-chitta-khosha` → `rename-chitta-alaya`);
  the gate now catches that permanently.
- **A meta table rename runs BEFORE anything reads meta**, and a
  surviving second legacy table is folded in (existing keys kept — the
  more recent table wins) and dropped. LOCK the order with the assertion
  that fails under the buggy order (a different configured dimension
  refused with the recorded one). Make fixtures column-faithful: the v1
  fixture that only flipped a version marker hid, for weeks, that
  `migrateV1toV2`'s index-drop tolerance never matched the engine's real
  words ("Table Memory doesn't have an index with name …") — a true v1
  database could never have migrated.
- **Prove a data migration on a copy of the real database before the
  daemon touches it**: the raw driver (`openDriver(dir, dim, raw=true)`)
  counts without migrating, `Open` migrates, the counts must match.
- **The daemon has no lock** (no lockfile/pidfile/flock; the TCP bind is
  the only backstop and it comes late). Stop EVERY daemon before the
  first start of a renamed build; leftovers are logged neutrally with
  their database's date ("check which holds your data"), never removed.
- **An edit script that aborts on one bad anchor silently skips every
  edit AFTER it** — the G2 P1 of the second rename was exactly that (the
  daemon's `LegacyDirs` log line never landed). After every scripted
  fold-in, `git diff --stat` against the intended list; verify the
  claim, not the intention.
- **A negative gate check must not touch files that `git checkout` would
  restore from an INDEX holding older content** — after `git mv` + an
  unstaged sed, `git checkout -- file` resurrects the pre-sed file. Strip
  the planted line with `sed` instead, or stage first. And `xargs grep -l`
  exits 123 on an empty hit list — `|| true` inside the substitution.
- **Spec capability renames happen at propose time** (`git mv` + prose in
  place; deltas cannot rename), and the final requirement text goes into
  BOTH the main spec and the delta, so the archive is a no-op merge.
  `openspec validate --all --strict` fails 21 old main specs on any tree
  (long requirement texts) — the project's gates are `validate --specs`
  and `validate <change> --strict`.
- **LadybugDB renames tables** (`ALTER TABLE x RENAME TO y`; errors:
  "Table X already exists." / "Table X does not exist."; a missing
  index: "Table Memory doesn't have an index with name X."); it cannot
  alter a column's TYPE. Run a rename BEFORE `schema.cypher`, whose
  `IF NOT EXISTS` would pre-create an empty target.

**From the TUI and the reviews (earlier this session):**





- **A `tea.Cmd` never touches the `Model`.** Bubbletea runs every Cmd on
  its own goroutine; `Update` copies the values a Cmd needs (the ctx,
  the program, the ids) into it, and anything the Cmd must hand back
  (a stream's cancel) returns as a message. `-race` passing is NOT
  evidence — nothing interleaved in the tests. **Every stream message
  names its session**; `Update` renders it only while that thread is
  open (a send that outlives a move to another thread ends silently).
- **Never `tea.NewProgram` in a unit test, and never run a stream Cmd
  there**: `Program.Send` to a never-run program BLOCKS FOREVER (unbuffered
  `msgs`, `ctx` never cancelled) — the earlier tests "passed" while
  leaking goroutines. Drive `Update`/`View` with the messages directly;
  the conformance test pumps real frames by hand.
- **A package-level `TestMain` that exits 0 without the opt-in runs ZERO
  tests and prints `ok`.** The TUI's did; `task verify`'s `test` task was
  green on an empty run. Gate the opt-in per test (`t.Skip`), never in
  `TestMain`. Check `-v` for the SKIP/PASS lines of a new package once.
- **Charmbracelet: the stable trio is bubbletea v1 + lipgloss v1 +
  bubbles** (v2 is a different API). "▸" is three BYTES and one rune —
  pad/slice marks and text by RUNES. `KeyRunes` carries any number of
  runes ("hi" is one message). The SSE **event name is the kind** for
  timeline frames; a chat delta's data `kind` is its sub-kind. A
  `-race` test binary of a bubbletea package costs ≈1 s of runtime startup
  (an empty test too) — the budget gate runs WITHOUT `-race` and never
  sees it.
- **A fixture user must `t.Cleanup(func() { d.Stop(ctx) })`** — the TUI's
  conformance test forgot it and leaked one throwaway daemon per run
  (five were found alive; `pgrep -f "[a]piconformance-bin-"`).
- **Rule 1.1's 500-LOC budget counts `_test.go`? No — but `model.go`
  hit it at 511**: split by cohesion (`render.go`: frames → lines).
- **The budget gate is a WARM-run budget**: the first run after edits
  rebuilds test binaries and can read 32.3 s where three warm runs read
  31.0 — warm it (`go test ./...` once) before judging; never raise the
  line on a cold reading.

**Carried forward (still true):**

- **The fixture recipe for a throwaway daemon** (seven facts, probe-proven;
  `internal/apiconformance/daemon.go`): build with `CGO_ENABLED=1`; the
  config file is `<home>/config.yaml` (NOT `config/config.yaml`) and
  STRICT — `engine: eino` is mandatory; pin `wards.vault_root`; the
  embedded core loads its OFFICIAL `fts` extension from
  `~/.lbdb/extension/<ver>/<platform>/fts/` — a fake `HOME` must be seeded
  from it (`task setup:khosha` is the prerequisite); the vendored preload
  walks `third_party/ladybug-ext` relative to the CWD — start the daemon
  from `backend/`; the tokenizer cache follows `HOME`, not
  `XDG_CACHE_HOME`; stop = cancel streams → SIGTERM → wait → SIGKILL.
- **A FOREGROUND child shares YOUR process group** — signal a direct child
  through its handle; `Setsid` + the group kill only for detached
  children. **`exec.CommandContext`'s cancellation is SIGKILL**. **`case
  <-ch:` on an `error` channel is a discard** (errcheck).
- **A detached-start test registers its reaper BEFORE any assertion that
  can `Fatal`**; reap with `Wait()`/`kill(pid, 0) == ESRCH`. **A test
  binary makes a portable stand-in for a daemon that exits at once** —
  never `/bin/true`.
- **The budget gate runs WITHOUT `-race`**; `task test:backend` and `task
  test:conformance` have it. Run `task verify` with the stack STOPPED —
  kill it with a bracket pattern that cannot match your own shell:
  `pgrep -f "[a]ir -c|[t]mp/air/zbotd|[v]ite.js"` (a bare `pkill -f` on the
  literal pattern killed the tool shell: exit 143). Restart: `cd backend
  && setsid nohup env CGO_ENABLED=1 ~/go/bin/air -c .air.toml > /tmp/air.log
  2>&1 < /dev/null &` and `cd frontend && setsid nohup pnpm dev >
  /tmp/vite.log 2>&1 < /dev/null &`.
- **`scripts/backend-gates.sh` calls bare `task`** — `PATH="$HOME/go/bin:$PATH"`.
  Every backend Taskfile task needs `dir: backend`. **`go build ./cmd/x/`
  without `-o` drops a binary in the cwd** — never commit it
  (`backend/zbotd` is the only tracked artifact).
- **errcheck's `check-blank` flags `_, _ = f()` too**; errorlint wants
  `%w` whenever the arg is an error — branch on nil first.
- **Any suite with goroutines runs under `-race`.** **`Timer.Stop()`
  returns false for BOTH "fired" and "already stopped"** — never build a
  wait on it.
- **Rule 5.5b matches the import TOKEN** — the awk in the script; a
  package inside a generated subtree needs rule 1.1's exclusion narrowed
  to the generated FILE.
- **The generated client's `…WithResponse` variant of a stream does
  `io.ReadAll`** — streams use the raw `Client` method + `sse.Stream`,
  with the status AND content type checked BEFORE decoding (both streams);
  a stream's terminal error goes to an `errs` channel. The streaming chat
  send shares `/api/chat/send` (selected by `Accept: text/event-stream`).
  The events stream: replay → ONE `replay_done` control frame (own SSE
  event name) → live; seam repeats dedupe by frame id (a stated client
  obligation). `sse.Stream`'s contract: the CALLER closes the body via
  cancel; `errs` carries ≤1 terminal error, closed before `out`.
- **Two-sided coverage is per `clients:`**; the manifest is JSON.
  **Spec deltas assert only what the handler does.**
- `openspec validate <name> --strict` takes the name positionally;
  requirement text ≤ 500 chars. Reviewers are read-only with NO shell:
  diffs to `/tmp/*.diff` (regenerate after the last edit; untracked files
  need `git add -N`), SUPPLY the command output they ask for. Expect a G1
  (plan) and a G2 (DoD) round; **a python heredoc edit with `assert
  count==1` per pair skips the WHOLE file's edit when one anchor misses —
  re-check which files applied.**
- Frontend: three-tier colours; `node --test` needs `.ts` extensions in
  unit-tested modules' own imports. **Stage explicitly** — never `git add
  -A`. Push when the operator says.

## 5. Key files

```
openspec/changes/archive/2026-11-29-memory-recall-embeddings/{proposal,design,tasks,findings,signoff}.md + specs/{api-contract,alaya-recall,cli,settings-shell}/spec.md
backend/alaya/{model.go (artifactFiles, ArtifactComplete, FetchModel — staged/verified/smoked/moved; modelSources: HF paths + sha256),ort.go (NuGet source, two pinned digests, UseORTLibrary, FetchORT),embed.go (NewFastEmbedder, the worker: drain, poison fallback, Close handshake),store.go,recallpipe.go (mmr: normalized fused relevance),AGENTS.md}
backend/alaya/internal/ladybug/{memory_store.go (VectorSearch: ORDER BY distance + sort; CountRecordsLackingEmbeddings),db.go (asFloat: float32),vector_index_test.go (gated),legacy_meta.go,AGENTS.md}
backend/alaya/internal/recalleval/{recalleval.go (RealModeEnv opt-in; one real embedder per process),recalleval_test.go,fixtures.yaml (vector_cases, floors),AGENTS.md}
backend/cmd/zbotd/{setup.go (--setup),embedding.go (the gate, memoryStatusProvider),main.go,AGENTS.md}; backend/cmd/zbot/{setup.go (spawns zbotd --setup; setupOptsFrom),lifecycle.go (memoryLine),AGENTS.md}
backend/internal/server/server.go (MemoryStatus, SetMemoryStatus, GetHealth); backend/internal/mcpclient/mcpclient.go (StragglerGrace)
frontend/src/features/settings/advanced/{EmbeddingsCard.svelte,Advanced.svelte}; frontend/src/shared/api/client.ts (getHealth); frontend/tests/semantic-recall.spec.ts
contracts/openapi.yaml (0.3.0: Health.memory); contracts/conformance-scenarios.json (17 scenarios / 3 gaps); Taskfile.yml (setup:alaya → go run ./cmd/zbotd --setup; test:alaya:recall; test:alaya:recall:real)
scripts/backend-gates.sh (rule 5.7; grandfather numbers); docs/development/{cli.md (Semantic recall section),go-rules.md}
openspec/specs/{alaya,alaya-binding,alaya-contracts,alaya-distillation,alaya-recall,alaya-tools}/spec.md; docs/product/product-context.md
openspec/changes/archive/2026-11-29-{rename-khosha-alaya,rename-chitta-khosha,tui-observe}/; openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity,cli-foundation,cli-lifecycle,rail-peek,client-conformance}/
~/.zbot/data/cache/{onnxruntime/1.16.1/linux-amd64/libonnxruntime.so.1.16.1, fastembed/fast-bge-small-en-v1.5/}   # the operator's provisioned home
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: SEMANTIC RECALL IS ON (zbot daemon setup provisions the ONNX
runtime (NuGet) and bge-small-en-v1.5 (Hugging Face) under the home, both
digest-pinned; the daemon's gate attaches the producer only when the
pipeline is proven; health/daemon status/Settings → Advanced show the
state with closed reason codes; the worker drains and survives poison
records; three lane defects fixed — the vector index ranked by insertion,
MMR swamped the fused relevance, FLOAT[] read back as zeros — so the real
model scores the paraphrase fixtures nDCG@10 0.938), after the two
renames (the capability is Alaya), the TUI and the three parity changes;
the queue is EMPTY; the binding decisions, the open items, the house
rules (a lane that runs is not a lane that ranks; real mode is opt-in by
the task; the sources are what the network serves — probe them live; the
setup lives in the daemon binary; never close the model under a live
recall; the budget is a living constraint), the file map.

Two things are mine to decide, do not do them for me: (1) the tracked
backend/zbotd is three wire kinds old — rebuild and commit once, or drop
the artifact; (2) the next change. The candidate is slice 2 of the
memory-recall plan (§2): knowledge-ontology — a dynamic ontology +
taxonomy registry (entity AND relationship types with definition,
aliases, parent) auto-grown by the distiller — then distill-relations.
Propose it (openspec propose, G1 → apply → G2 → verify) on my word.
Decisions D-MR1–D-MR3 and D-E1–D-E8 are taken; slice 2's are not.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L…, D-M…,
D-G…, D-N…, D-W…, D-T1–T6, D-K1–K8, D-A1–A8, D-MR1–3, D-E1–8) are not
re-asked. Watch the budget gate: 28.7–28.9 s of 32 warm now; never raise
the line; 33 s is my call. Stage files explicitly — never `git add -A`.
Push only when I say (67 commits are waiting).
```
