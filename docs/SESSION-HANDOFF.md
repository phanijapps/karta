# Session Handoff — Karta, 2026-11-30 — the memory capability's final name is ALAYA (Chitta → Khosha → Alaya, two renames in one day, both migrated and archived); the queue is empty; next: memory recall on alaya

> Written at the end of the session that renamed the memory +
> knowledge capability twice (operator: "just change the branding of it
> … call it 'khosha' and go recommended", then "instead of khosha call it
> alaya … B") after the TUI and the three parity changes. Delete after
> reading. Decision records: `docs/architecture/run-quality-research.md`
> (§8), `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done,
> S2–S4 open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change. The queue is empty.** The newest archives:
`openspec/changes/archive/2026-11-29-{rename-chitta-khosha,rename-khosha-alaya}/`
(before them: `tui-observe`, `web-replay-parity`, `daemon-parity-2`,
`contract-parity`).
`origin/feature/provider-plane-and-model-catalog` is at `6dd7638` + **57
unpushed commits** (NOT pushed — the operator pushes). The dev stack is
RUNNING on the renamed daemon. `openspec validate --specs` 38/38.

**The capability is Alaya everywhere** (`9e97b42`, `94ec675`, `360eff7`;
archived `2026-11-29-rename-khosha-alaya`): the package `backend/alaya`
(+ `internal/ladybug`, `recalleval`), every identifier
(`NewAlayaError`, `AlayaHostContext`, `AlayaConfig`…), the wire
(`alaya_tool_invoked`, `AlayaToolInvokedPayload`; all clients
regenerated — no store migration: nothing ever persisted the kind), the
`alaya:` config section (both former keys, `khosha:` and `chitta:`,
rejected by name), the data root `<data-dir>/alaya` resolved ONLY
through `alaya.DataDir` (the most recent legacy directory present —
`khosha/`, else `chitta/` — is renamed; every leftover is logged with
its database file's date, never removed), graph schema v4 (the meta
table — `KhoshaMeta` at v3, `ChittaMeta` at v2 — renamed FIRST, before
any meta read; a surviving second legacy table folded in and dropped),
the task names (`setup:alaya`, `test:alaya:ladybug`,
`test:alaya:recall`), `ALAYA_DRIVER`, six spec capabilities (`alaya`,
`-recall`, `-distillation`, `-contracts`, `-tools`, `-binding`), the
constitution's rule 1, the product truth, every AGENTS.md. **Gates rule
5.7** keeps BOTH retired names inside the renames' own seams (an explicit
allow-list; tracked and untracked files) and flags the mangled change
name a blanket replace leaves behind (`rename-chitta-alaya`).

**The operator's real home migrated on the first start** of the renamed
daemon: `~/.zbot/data/alaya/` (no `khosha/`, no `chitta/`), the same
database, proven first on a copy (25 meta rows / 1,049 records / 83
entities / 69 relationships / 110 contributions identical before and
after; 23 distiller markers carried; v3 → v4). A LATENT bug predating
both renames was found on the way: the v1 → v2 migration's index-drop
tolerance never matched the engine's words ("Table Memory doesn't have
an index with name …"), so a true v1 database could never have migrated —
fixed, with a column-faithful v1 fixture.

Earlier this session: **`tui-observe`** (`zbot tui`, the Bubbletea
terminal view), **`web-replay-parity`** (`replay_done`, `before_seq`,
`ProviderMutationErrorCode`), **`daemon-parity-2`** (`server.SetHome`,
`alaya.extension_dir`, `POST /api/admin/shutdown` + `zbot daemon stop`),
**`contract-parity`**. The conformance manifest: 16 scenarios / 3 gaps
(`analysis.precedence` deferred, `tokenizer.cache-location` partial,
**`chat.default-model`** open).

**The memory layer's truth today** (grounded for the next change): the
vector lane exists end to end (`alaya/embed.go`, the native vector index,
the recall pipeline, MMR) but the producer is OFF on this machine — the
model cache `~/.zbot/data/cache/fastembed` is cold (the daemon logs
"embedding producer off (cold cache)" every start); nothing in any UI
says so; the golden harness cannot tell (F-30: BM25-dominated fixtures).
The knowledge graph is semantically flat: entity types are a closed
7-value enum, relationship types are free snake_case with a suggested
list, no registry, no hierarchy. Distillation writes relationships by
NAME (`resolveOrCreate` creates an `other` entity on a typo), with no
confidence/evidence/properties, max 20, inverse duplicates trusted to the
prompt; the `Mentions` edge table is declared but never written; a
shutdown race: the embed worker's tick reads `s.store` unlocked while
`Close()` nils it. Re-derive from `backend/alaya`, `backend/distiller`,
`openspec/specs/alaya*`.

## 2. Operator decisions (binding)

Unchanged: product/engine; D-U1…D-U7; D-T1…D-T6; D-P1–D-P6 + the D-P1
amendment; D-R1–D-R7; D-C1–D-C6; D-L1–D-L8; D-M1–D-M6; D-G1–D-G6;
D-N1–D-N6; D-W1–D-W6; D-T1–T6 (the TUI); D-K1–D-K8 (the first rename).
**Taken this session — as recommended**: rename-chitta-khosha D-K1–D-K8
and rename-khosha-alaya **D-A1–D-A8** (all layers; the two-generation
seams; the tracked `zbotd` NOT rebuilt — flagged twice). The name is
**Alaya** — "cortex" and "khosha" were considered and dropped by the
operator in turn. Do not rename it again without a written decision.

**Proposed to the operator, NOT yet decided** (the memory-recall plan
presented before the renames; re-propose on `alaya`): three slices —
(1) `memory-recall-embeddings` (`zbot daemon setup` warms the cache;
health carries `memory.embeddings: on|off` + reason + pending; an
immediate backfill; the worker/Close race; vector-discriminating
fixtures); (2) `knowledge-ontology` (a dynamic ontology + taxonomy
registry — entity AND relationship types with definition, aliases,
parent — auto-grown by the distiller); (3) `distill-relations`
(relationships with confidence + evidence + properties, typed by the
registry, alias-aware, `Mentions` written). Decisions offered as
recommended: D-MR1 stay `bge-small-en-v1.5` (English-only; multilingual
= 1024-dim = new DB), D-MR2 the reranker stays off (fastembed-go v1.0.0
has none), D-MR3 setup is explicit, never automatic.

## 3. Open items (prioritized)

1. **The operator's call — the tracked `backend/zbotd`** (2026-11-25)
   predates both renames and emits the wire kind `chitta_tool_invoked`
   (two names old); NOT rebuilt (the standing rule: never commit a
   rebuild). Rebuild and commit once (`cd backend && CGO_ENABLED=1 go
   build -o zbotd ./cmd/zbotd`) or drop the tracked artifact — the dev
   stack (air → `tmp/air/zbotd`) and `go run` build their own.
2. **The memory-recall plan** above — say the word and slice 1 is
   proposed on `alaya` (G1 → apply → G2 → verify).
3. **`chat.default-model`** — the one open contract gap (small,
   contract-first).
4. Small: the operator's write-once seed `~/.zbot/config/prompts/tools.md`
   still heads its memory section `## memory (chitta)` — user content,
   edit by hand (cosmetic); the chat's analysis chip clips at the 360 px
   centre floor; the 6 px separator's WCAG 2.5.8 status; **the budget
   gate at 30.2–31.3 s of 32 warm** (`internal/mcpclient` ≈ 5.3 s is the
   heavy package); the daemon log is not rotated; TUI slice 2.
5. Then: the parked `agent-behavior-hardening` (delete the legacy loop —
   closes F-26; pin fabrication); soak on `adk`; S2
   `intent-contract-v2`; the receipts regex false positive; the
   operator's `research-agent.example.md` `tools: []`; vendoring the
   tokenizer lib's init.

## 4. House rules (learned the hard way, again)

**New this session (two renames in one day):**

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
openspec/changes/archive/2026-11-29-{rename-khosha-alaya,rename-chitta-khosha}/{proposal,design,tasks,findings,signoff}.md + specs/
backend/alaya/{AGENTS.md,open.go (DataDir — the only resolver; LegacyDirs),embed.go,recall.go,recallpipe.go,memory.go,kg.go,tools.go,events.go,datadir_test.go}
backend/alaya/internal/ladybug/{db.go (initSchema: the migration order; migrateV1toV2),legacy_meta.go (the two-table probe; ALTER first; the fold),legacy_meta_test.go (gated ALAYA_DRIVER=ladybug; v3/v2/v1 + three pairs + the composed proof),schema.cypher (v4),AGENTS.md}
backend/internal/config/config.go (AlayaConfig yaml:"alaya"; both former keys named); backend/internal/domain/{memory.go,event.go}; backend/cmd/zbotd/{main.go (DataDir; the leftover log),AGENTS.md}
backend/distiller/{distiller.go,prompt.go}; contracts/conformance-scenarios.json (16 scenarios / 3 gaps)
openspec/specs/{alaya,alaya-binding,alaya-contracts,alaya-distillation,alaya-recall,alaya-tools}/spec.md; openspec/specs/{cli (6 req),desktop-shell (16 req),api-contract (32 req)}/spec.md
scripts/backend-gates.sh (rule 5.7 — both names + the mangled change name; its allow-list; the 1.1 grandfather numbers); docs/development/go-rules.md (1.1, 4.3, 5.5, 5.6, 5.7)
Taskfile.yml (setup:alaya, test:alaya:ladybug — alaya + internal/ladybug, test:alaya:recall, test:conformance); backend/.air.toml
backend/cmd/zbot/tui/*; openspec/changes/archive/2026-11-29-tui-observe/; openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity,cli-foundation,cli-lifecycle,rail-peek,client-conformance}/
docs/architecture/{simple-run,goal-run,run-quality-research,ward-research-exploration}.md (a rename note under the title); docs/product/product-context.md (the Alaya pillar)
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: the memory + knowledge capability's final name is ALAYA
(Chitta → Khosha → Alaya — two full renames in one day, both migrated,
verified and archived; the package, the wire, the alaya: config section,
<data-dir>/alaya, graph schema v4, the task names, six spec
capabilities, the constitution; my real home is migrated; gates rule 5.7
keeps both retired names inside the renames' seams), after the TUI and
the three parity changes; the queue is EMPTY; the binding decisions, the
open items, the house rules (settle a name before renaming; meta
renamed before anything reads it — locked by the test that fails under
the buggy order; column-faithful fixtures; prove a data migration on a
copy of the real database first; the daemon has no lock; an aborted edit
script skips every edit after it — verify the claim, not the intention),
the file map.

Two things are mine to decide, do not do them for me: (1) the tracked
backend/zbotd predates both renames and emits a two-names-old wire kind
— rebuild and commit once, or drop the artifact; (2) the next change.
The candidate is the memory-recall plan (§2): slice 1
memory-recall-embeddings — `zbot daemon setup` warms the embedding
cache (it is COLD on this machine: the daemon logs "embedding producer
off" every start), health shows memory.embeddings on|off, an immediate
backfill, the worker/Close race, vector-discriminating fixtures so the
harness fails when the lane is off — then knowledge-ontology and
distill-relations. Decisions D-MR1–D-MR3 were offered as recommended and
are NOT taken until I say so. Do not start without my word.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L…, D-M…,
D-G…, D-N…, D-W…, D-T1–T6, D-K1–K8, D-A1–A8) are not re-asked. Watch
the budget gate: 30.2–31.3 s of 32 warm; warm it before judging; 33 s is
my call. Stage files explicitly — never `git add -A`. Push only when I
say (57 commits are waiting).
```
