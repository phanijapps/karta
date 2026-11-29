# Session Handoff — Karta, 2026-11-30 — Chitta is KHOSHA (renamed on every layer, migrated, archived); the queue is empty; next: memory recall on khosha

> Written at the end of the session that renamed the memory +
> knowledge capability (operator: "just change the branding of it …
> call it 'khosha' and go recommended") after the TUI and the three
> parity changes. Delete after reading. Decision records:
> `docs/architecture/run-quality-research.md` (§8),
> `docs/architecture/intent-analysis-enhancement-plan.md` (S1 done, S2–S4
> open), `run-legibility-plan.md` (shipped).

## 1. Where everything stands

**No active OpenSpec change. The queue is empty.** The newest archive:
`openspec/changes/archive/2026-11-29-rename-chitta-khosha/` (before it:
`2026-11-29-tui-observe`, `2026-11-28-{contract-parity,daemon-parity-2,
web-replay-parity}`).
`origin/feature/provider-plane-and-model-catalog` is at `6dd7638` + **54
unpushed commits** (NOT pushed — the operator pushes). The dev stack is
RUNNING on the renamed daemon. `openspec validate --specs` 38/38.

**The capability is Khosha everywhere** (`1ebaa42`, `29b0c00`, `296b512`;
archived `2026-11-29-rename-chitta-khosha`): the package
`backend/khosha` (+ `internal/ladybug`, `recalleval`), every identifier
(`NewKhoshaError`, `KhoshaHostContext`, `KhoshaConfig`…), the wire
(`khosha_tool_invoked`, `KhoshaToolInvokedPayload`; all clients
regenerated — no store migration: nothing ever persisted the kind), the
`khosha:` config section (no alias — the strict loader names the rename
when it meets `chitta:`), the data root `<data-dir>/khosha` resolved
ONLY through `khosha.DataDir`, graph schema v3, the task names
(`setup:khosha`, `test:khosha:ladybug`, `test:khosha:recall`),
`KHOSHA_DRIVER`, six spec capabilities (`khosha`, `-recall`,
`-distillation`, `-contracts`, `-tools`, `-binding`), the constitution's
rule 1, the product truth, every AGENTS.md. **Gates rule 5.7** keeps the
retired name inside the rename's own seams (an explicit allow-list;
tracked and untracked files; proven both ways).

**The operator's real home migrated on the first start** of the renamed
daemon: `~/.zbot/data/khosha/` (no `chitta/`), the same 16 MB database,
proven first on a copy (25 meta rows / 1,034 records / 83 entities / 69
relationships / 110 contributions identical before and after; 23
distiller markers carried). The migration is `ALTER TABLE ChittaMeta
RENAME TO KhoshaMeta` FIRST — before `schema.cypher`, before the
dimension check, before any marker read (G1 P0: an empty meta table
would bypass the never-a-silent-reindex guard and re-distill every
session); the order is locked by a test (a different configured
dimension is refused with the recorded one).

Earlier this session: **`tui-observe`** (`zbot tui`, the Bubbletea
terminal view; `2026-11-29-tui-observe`), **`web-replay-parity`**
(`replay_done` control frame, `before_seq`, `ProviderMutationErrorCode`),
**`daemon-parity-2`** (`server.SetHome`, `khosha.extension_dir`,
`POST /api/admin/shutdown` + `zbot daemon stop`), **`contract-parity`**
(`ChatExchangeFailure`, events 404, `is_warden`, cursor bounds). The
conformance manifest: 16 scenarios / 3 gaps (`analysis.precedence`
deferred, `tokenizer.cache-location` partial, **`chat.default-model`**
open — `GET /api/chat/default-model` is not in the contract; the web
client hand-rolls it).

**The memory layer's truth today** (grounded for the next change): the
vector lane exists end to end (`khosha/embed.go`, the native vector
index, the recall pipeline, MMR) but the producer is OFF on this machine
— the model cache `~/.zbot/data/cache/fastembed` is cold (the daemon
logs it every start); nothing in any UI says so; the golden harness
cannot tell (F-30: BM25-dominated fixtures). The knowledge graph is
semantically flat: entity types are a closed 7-value enum, relationship
types are free snake_case with a suggested list, no registry, no
hierarchy. Distillation writes relationships by NAME (`resolveOrCreate`
creates an `other` entity on a typo), with no confidence/evidence/
properties, max 20, inverse duplicates trusted to the prompt; the
`Mentions` edge table is declared but never written; a shutdown race:
the embed worker's tick reads `s.store` unlocked while `Close()` nils
it. Details in the session's earlier report; re-derive from
`backend/khosha`, `backend/distiller`, `openspec/specs/khosha*`.

## 2. Operator decisions (binding)

Unchanged: product/engine; D-U1…D-U7; D-T1…D-T6; D-P1–D-P6 + the D-P1
amendment; D-R1–D-R7; D-C1–D-C6; D-L1–D-L8; D-M1–D-M6; D-G1–D-G6;
D-N1–D-N6; D-W1–D-W6; D-T1–T6 (the TUI). **Taken this session
(operator: "just change the branding of it … 'khosha' and go
recommended") — as recommended**: rename-chitta-khosha **D-K1–D-K8**
(all layers; rename + migrate the wire; the directory rename; graph
schema v3; `khosha:` with no alias; the task names; the capabilities
renamed at propose time; the tracked `zbotd` NOT rebuilt — flagged).
The name is **Khosha** (not "cortex" — considered and dropped by the
operator in the same breath).

**Proposed to the operator, NOT yet decided** (the memory-recall plan
presented before the rename; re-propose on `khosha`): three slices —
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
   predates the rename and emits the old wire kind `chitta_tool_invoked`;
   NOT rebuilt (the standing rule: never commit a rebuild). Rebuild and
   commit once (`cd backend && CGO_ENABLED=1 go build -o zbotd
   ./cmd/zbotd`) or drop the tracked artifact — the dev stack (air →
   `tmp/air/zbotd`) and `go run` build their own.
2. **The memory-recall plan** above — say the word and slice 1 is
   proposed on `khosha` (G1 → apply → G2 → verify).
3. **`chat.default-model`** — the one open contract gap (small,
   contract-first).
4. Small: the operator's write-once seed `~/.zbot/config/prompts/tools.md`
   still heads its memory section `## memory (chitta)` — user content,
   edit by hand (cosmetic); the chat's analysis chip clips at the 360 px
   centre floor; the 6 px separator's WCAG 2.5.8 status; **the budget
   gate at 30.2–31.0 s of 32 warm** (`internal/mcpclient` ≈ 5.3 s is the
   heavy package); the daemon log is not rotated; TUI slice 2 (multi-line
   draft, reconnect, scrollback).
5. Then: the parked `agent-behavior-hardening` (delete the legacy loop —
   closes F-26; pin fabrication); soak on `adk`; S2
   `intent-contract-v2`; the receipts regex false positive; the
   operator's `research-agent.example.md` `tools: []`; vendoring the
   tokenizer lib's init.

## 4. House rules (learned the hard way, again)

**New this session (the rename):**

- **A rename's own literals are its seams.** The blanket replace must
  skip the things being migrated (`ChittaMeta`, the legacy directory
  name, the `chitta:` key the loader names) and the comments that POINT
  at archived change names (`add-chitta-recall-quality` is a real
  directory; renaming the pointer breaks it). Rule 5.7's allow-list is
  the inventory of those seams — a new mention needs a deliberate entry.
- **A meta table rename runs BEFORE anything reads meta.** Reading
  `embedding_dim` from an empty table writes the configured value over
  the recorded one (the never-a-silent-reindex guard bypassed) and an
  empty marker table re-distills every session. Order: legacy probe →
  rename → schema → dimension check → older migrations → indexes →
  version. LOCK the order with the assertion that fails under the buggy
  order (a different configured dimension refused with the recorded
  one) — a test that passes under both orders proves nothing.
- **LadybugDB renames tables** (`ALTER TABLE x RENAME TO y`, verified on
  the real driver; its errors: "Table X already exists." / "Table X does
  not exist."); it cannot alter a column's TYPE (that is why v1 → v2
  rebuilt `Memory`). Run the rename BEFORE `schema.cypher`, whose
  `IF NOT EXISTS` would pre-create an empty target.
- **Prove a data migration on a copy of the real database before the
  daemon touches it**: the raw driver (`openDriver(dir, dim, raw=true)`)
  counts without migrating, `Open` migrates, the counts must match. The
  copy is `/tmp`; the real home follows.
- **The daemon has no lock** (no lockfile/pidfile/flock; the TCP bind is
  the only backstop and it comes late). A directory rename must not race
  a running old process: stop EVERY daemon (air, `go run`, the tracked
  binary) first; both-present is logged neutrally ("check which holds
  your data"), never "remove it".
- **A negative gate check must not touch files that `git checkout` would
  restore from an INDEX holding older content** — after `git mv` + an
  unstaged sed, `git checkout -- file` resurrects the pre-sed file (it
  did: `ids.go` came back as `package chitta`). Stage first, or probe on
  a scratch copy. And `xargs grep -l` exits 123 on an empty hit list —
  `|| true` inside the substitution, or `set -e` reads a clean gate as a
  crash.
- **Spec capability renames happen at propose time** (`git mv` + prose
  in place; deltas cannot rename), so the change's deltas address the
  new names and archive into them; archived changes keep their names.
  `openspec validate --all --strict` fails 21 old main specs on any tree
  (long requirement texts) — the project's gates are `validate --specs`
  and `validate <change> --strict`.
- **A delta describes the SHIPPED mechanism**: when a review reshapes the
  design mid-change (copy-and-drop → ALTER), rewrite the delta too — it
  is what gets archived as truth.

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
openspec/changes/archive/2026-11-29-rename-chitta-khosha/{proposal,design,tasks,findings,signoff}.md + specs/{khosha,khosha-tools,config-plane}/spec.md
backend/khosha/{AGENTS.md,open.go (DataDir — the only resolver),embed.go,recall.go,recallpipe.go,memory.go,kg.go,tools.go,events.go,datadir_test.go}
backend/khosha/internal/ladybug/{db.go (initSchema: the migration order),legacy_meta.go (ALTER first; the fallback),legacy_meta_test.go (gated KHOSHA_DRIVER=ladybug),schema.cypher (v3),AGENTS.md}
backend/internal/config/config.go (KhoshaConfig yaml:"khosha"; the rename-naming error); backend/internal/domain/{memory.go,event.go}; backend/cmd/zbotd/main.go (DataDir; the both-present log)
backend/distiller/{distiller.go,prompt.go}; contracts/conformance-scenarios.json (16 scenarios / 3 gaps)
openspec/specs/{khosha,khosha-binding,khosha-contracts,khosha-distillation,khosha-recall,khosha-tools}/spec.md; openspec/specs/{cli (6 req),desktop-shell (16 req),api-contract (32 req)}/spec.md
scripts/backend-gates.sh (rule 5.7 + its allow-list; the 1.1 grandfather numbers); docs/development/go-rules.md (1.1, 4.3, 5.5, 5.6, 5.7)
Taskfile.yml (setup:khosha, test:khosha:ladybug — khosha + internal/ladybug, test:khosha:recall, test:conformance); backend/.air.toml
backend/cmd/zbot/tui/*; openspec/changes/archive/2026-11-29-tui-observe/; openspec/changes/archive/2026-11-28-{contract-parity,daemon-parity-2,web-replay-parity,cli-foundation,cli-lifecycle,rail-peek,client-conformance}/
docs/architecture/{simple-run,goal-run,run-quality-research,ward-research-exploration}.md (a rename note under the title); docs/product/product-context.md (the Khosha pillar)
```

## 6. Starter prompt (paste into the new session)

```
Read docs/SESSION-HANDOFF.md first — it has everything from the last
session: Chitta is KHOSHA on every layer (the package, the wire, the
khosha: config section, <data-dir>/khosha, graph schema v3, the task
names, six spec capabilities, the constitution; my real home is
migrated; gates rule 5.7 keeps the old name inside the rename's seams),
after the TUI and the three parity changes; the queue is EMPTY; the
binding decisions, the open items, the house rules (meta renamed before
anything reads it — locked by the test that fails under the buggy
order; prove a data migration on a copy of the real database first; the
daemon has no lock; the blanket replace skips the rename's own literals
and the pointers at archived change names; a negative gate check must
not rely on git checkout after an unstaged sed), the file map.

Two things are mine to decide, do not do them for me: (1) the tracked
backend/zbotd predates the rename and emits the old wire kind — rebuild
and commit once, or drop the artifact; (2) the next change. The
candidate is the memory-recall plan (§2): slice 1
memory-recall-embeddings — `zbot daemon setup` warms the embedding
cache (it is COLD on this machine: the daemon logs "embedding producer
off" every start), health shows memory.embeddings on|off, an immediate
backfill, the worker/Close race, vector-discriminating fixtures so the
harness fails when the lane is off — then knowledge-ontology and
distill-relations. Decisions D-MR1–D-MR3 were offered as recommended and
are NOT taken until I say so. Do not start without my word.

Decisions already taken (D-U…, D-T…, D-P…, D-R…, D-C…, D-L…, D-M…,
D-G…, D-N…, D-W…, D-T1–T6, D-K1–K8) are not re-asked. Watch the budget
gate: 30.2–31.0 s of 32 warm; warm it before judging; 33 s is my call.
Stage files explicitly — never `git add -A`. Push only when I say (54
commits are waiting).
```
