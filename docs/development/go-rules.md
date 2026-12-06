# Go Engineering Rules — backend/

These rules govern `backend/` Go code. Each rule is one sentence, carries its
rationale, and names its enforcement — a rule without enforcement is dead paper
and does not belong here. The rules codify the review that produced change
`openspec/changes/backend-code-quality-refactor/` (findings ledger + GPT↔GLM
debate); the debate log there is the rationale archive.

Enforcement keys: **[gate]** = script wired into `task verify`; **[lint]** =
golangci rule in `backend/.golangci.yml`; **[test]** = pinned by a test;
**[reviewer]** = zbot-reviewer checklist item (max one per section — more
reviewer-only rules than that is aspiration).

## 1. Naming and file-size budgets

1.1 No hand-written non-test `.go` file exceeds **500 LOC**. **[gate]**
   *Why:* past ~500 LOC a file starts owning several reasons-to-change (see
   `registry/mutate.go` pre-split). Why not smaller: the budget exists to force
   a conversation, not automatic splits — a file over budget is either split
   along a natural seam or added to the grandfather list with a recorded
   cohesion verdict and a remediation task.
   *Scope:* excludes generated code (the `internal/server/apigen/`
   directory and the FILE `internal/apiclient/gen.go` — a path, never
   `-name gen.go`; the client's hand-written `sse/` package is budgeted;
   in the rebuilt tree, `daemon/server/apigen/`). The rebuilt tree
   (`zh/`, `shards/`, `daemon/`) is held to the same 500 by the hygiene
   ratchet's `over_budget` row (rule 7), which carries its own grandfather
   list — not by this gate's walk.
   vendored code
   (`third_party/`), test files, declared test doubles (currently
   `alaya/fakedriver.go`), and the `tools/` one-shot mains.
   *Grandfather list (live in `scripts/backend-gates.sh`):*
   `alaya/internal/ladybug/db.go` (759 — F-17 ctx-threading will reshape it; the migration calls, the index-drop tolerance, float32 in `asFloat` and the v5 registry step added 49; the bodies live in `legacy_meta.go` and `ontology_store.go`),
   `alaya/internal/ladybug/memory_store.go` (706 — same; the vector index sort, the pending count and the locked observation apply added 40),
   `internal/domain/memory.go` (546 — purity-guarded contracts+helpers).

1.2 No `util`/`common`/`helpers`/`misc` packages or files; a file's name
   names its content (`mutate_skills.go`, not `mutate_misc.go`).
   **[gate]** (banned generic path segments) **+[reviewer]** (name QUALITY
   beyond the banned list is judgment, not grep)

1.3 Every exported symbol has a doc comment starting with the symbol name.
   **[lint]** (`revive:exported`)

## 2. Error and context discipline

2.1 Never blank-discard an error (`_ = f()`) outside test doubles — if a
   failure is deliberately tolerated, the discard matches a documented
   exclusion class in `backend/.golangci.yml`. **[lint]}
   (`errcheck` with `check-blank: true` + exclusion classes)
   *Why:* three live defects (F-15 chat, F-15 adapter, F-20 eval) were exactly
   this pattern. The exclusion CLASSES (each with its reason in the config):
   fire-and-forget durable-first emits (`bus.Publish`, `st.Append`,
   `st.AppendEvent`, `st.FinishExecution` — F-15 follow-up owns policy);
   best-effort cleanup (`.Close(`, `os.Remove`, zip/`Add`, glob/walk);
   JSON of internally-built shapes + SSE `Fprintf` to dying connections;
   `ROLLBACK` on failing tx paths; best-effort metadata (`secrets.Set`
   backup-restore, `Reload`, `MarkDistilled`, `time.Parse`,
   `storeSessionList`, `SetDefaultModel`, `UserHomeDir` — F-31 tracks
   hardening). Exclusions are class-wide: a NEW discard that merely matches
   a class is not automatically acceptable — the reviewer checks the class
   still fits (see 5.4).

2.2 Any function doing I/O takes `ctx context.Context` as its first parameter;
   `context.Background()`/`context.TODO()` are allowed only in `main`, tests,
   and goroutine-worker tops. **[gate]** (literal Background/TODO grep;
   every surviving site carries an inline `// ctx-ok: <ledger-id>` marker
   naming its owning follow-up — currently F-15 chat+adapter emits, F-19
   embedding worker, F-23 detach, the eval-harness root, and the two
   composition-runtime worker-tops (the per-piece load ctx in
   `internal/compose/piece.go`, which IS the piece's lifetime and is
   cancelled at unload; and the drain barrier in `reconcile.go`, which
   must not be cancellable by a request ctx or a provider could tear down
   under a live consumer — composition-runtime D4/D5); the
   `alaya/internal/ladybug/` directory is exempt wholesale pending F-17).
   In the rebuilt tree the gate covers `daemon/` (0 unmarked sites); the
   rebuilt `zh/` and `shards/` carry 29 unmarked sites inherited from
   01–05 and are NOT yet under this gate — a follow-up, not a waiver.
   **+[reviewer]** (signature shape — "new I/O function takes ctx first" —
   is not mechanically checkable)
   *Why:* cancellation is a caller right; the F-23 detach bug is what an
   undocumented Background() looks like.

2.3 Wrap errors with `%w` and a package prefix (`fmt.Errorf("pkg: ...: %w", err)`)
   when callers may inspect the cause. **[lint]** (`errorlint`) **+[reviewer]**
   (sampling for prefix style).

## 3. Concurrency and locking

3.1 `task test:backend` always runs with `-race`; nobody "temporarily" drops
   it. **[gate]** (the Taskfile task itself is the checked artifact)
   *Why:* F-22 (`atomicAdd` that wasn't) shipped invisible until a concurrent
   test ran under the detector.

3.2 Shared mutable state (maps, counters) has one named owner and mechanism
   (mutex or atomics) declared at the field; no lock is held across external
   I/O or callbacks. **[reviewer]** (every new shared field) **+[test]** (the
   `contracttest` suite exercises concurrency under `-race` for engine seams)
   *Why:* names and comments do not establish atomicity — `atomicAdd` proved it.

3.3 Whoever creates a channel closes it exactly once, in the owner goroutine.
   **[test]** (engine event STREAMS are pinned by `contracttest`
   close-exactly-once on done/error/cancel; other channels are
   **[reviewer]**)

3.4 Every launched goroutine has a termination and completion owner (cancel
   path, done channel, or bounded lifetime). **[reviewer]**
   *Why:* the F-24 orphaned-run bug is a goroutine without an owner.

## 4. Testing floors and runtime budgets

4.1 Every package under `internal/`, `alaya/`, and `distiller/` ships at
   least one `_test.go`; that it exercises the public entrypoints is the
   reviewer's + suite's job, not the gate's. Exempt (documented): thin
   `cmd/` mains (via their `AGENTS.md`), `tools/` one-shots, generated
   `apigen`, and the `contracttest` test-infrastructure package (its suite
   runs in consumers' tests).
   **[gate]** (`go list` test-file existence) **+[reviewer]** (entrypoint
   coverage)

4.2 No live network in unit tests: external endpoints only via fakes,
   `httptest`, or injected factories (see the eino adapter's `newModel` seam).
   **[gate]** (literal-URL convenience calls — `http.Get("https://…")`;
   variable-URL calls, `Client.Do`, and other clients are **[reviewer]**)
   *Scope note:* `http.Get(server.URL)` against an httptest server is the
   sanctioned harness pattern.

4.3 The full backend suite has a warm-run wall-clock budget with a machine
   qualifier (measured on this dev box, **without -race** — rule 3.1's race
   run is unbudgeted: **≤ 44s** per-package sum — the
   ledger of raises lives with the constant in `scripts/backend-gates.sh`:
   20→25 add-chat-streaming, 25→28 add-chat-modes, 28→30
   ward-v2/harden-mcp/add-ward-hosting, 30→32 engine-adk-spine/hook-runner/
   ui-preferences, 32→44 complete-goal-runtime-followups + delegation triage
   (2026-12-04: the engine's delegation/handoff/steering/review suites now
   complete instead of aborting at the handoff barrier; three warm runs 41.6 /
   39.6 / 37.0s, internal/engine/eino 14–17s flagged and justified; the ledger
   names the next lever — fixed cost from file-backed test databases — not
   another raise) (the suites that landed after the 30s line put it ~1–3s
   over the 28.2s baseline on a box with ±1s run variance: 30.9 / 30.1 /
   29.1s in three consecutive warm runs, the first two over the line;
   seven runs that day spanned 29.1–31.1s);
   every raise followed a measurement, and the note names what moved the
   number — a budget attributed to the wrong package hides the real
   drift; packages over 5s are flagged and justified); budgets come from
   measurement, never aspiration. The timing run defaults to at most four
   Go scheduler threads (or fewer on a smaller host), while an explicit
   positive-integer `GOMAXPROCS` overrides it. On Lab with Go 1.27.4, three warm four-thread
   runs measured 29.3, 30.3 and 30.0 seconds; an unrestricted interleaved run
   measured 37.7 seconds. These workloads have different concurrency and
   are not directly comparable. The separate race suite does not receive this
   cap, though it can still inherit the caller's environment.
   **[gate]** (`task budget:backend` — runs the suite, parses timings, fails
   over budget; reports scheduler setting, Go version and hostname)
   *Why:* the suite is run after every task; a slow suite is a skipped suite.

4.4 Every defect fix lands with a regression test that fails on the pre-fix
   code, in the same commit. **[reviewer]** (zbot-reviewer verifies the
   failure or equivalent evidence)

4.5 Engine implementations run the shared conformance suite
   (`internal/engine/contracttest`) against fakes AND the real adapter.
   **[test]** (the suite itself)

## 5. Review gates

5.1 Boundary checks are automated in `task verify`: no eino import outside
   `internal/engine/eino/`; no `internal/` import of `cmd/`/`frontend/`/
   `desktop/`. **[gate]**
   *Why:* these five constitution boundaries were hand-run greps until this
   change; hand-run checks rot.

5.2 Every package directory under `backend/` carries an `AGENTS.md`
   (responsibility, boundaries, key entrypoints). **[gate]** (existence)
   **+[reviewer]** (content quality — responsibility/boundaries/entrypoints
   actually present)

5.3 Contract drift gate: `contracts/openapi.yaml` must be unchanged in a
   change that does not declare contract modification (opt-in:
   `CONTRACT_CHANGE=1` with the diff recorded in the change); and the
   generated bindings (apigen + apiclient + frontend client) must MATCH the
   contract — the gate regenerates via `task codegen`, names a missing
   generated file (a missing file hashes as nothing), and fails on any
   delta. **[gate]**

5.4 A change that alters any rule encoded here updates this document in the
   same change (constitution: docs move with the code). **[reviewer]**

5.5 The edges are gated (client-conformance, cli-foundation): (a) the
   shell's preferences are a server-only leaf — `internal/uiprefs` is
   imported only under `internal/server` (`cmd/zbotd` and the agent's zone
   included in the ban), and the file names `ui.yaml` / `ui.epoch` appear
   in no Go file outside `internal/{uiprefs,server,apiclient,apiconformance}`
   (the generated client's doc comments carry the contract's text; the
   conformance suite may NAME the file to assert it was not written — a
   `Stat`, never an open); (b) clients are contract-only — every
   `cmd/<name>` other than `zbotd` imports the backend module only through
   `internal/apiclient/…` (the generated client and its `sse` decoder, any
   file) and, in `_test.go` files only, `internal/apiconformance` (the
   suite the client's tests run); the cmd's own subtree is allowed; the
   plugin zone is included (`alaya`, `distiller` own data under `~/.zbot/`
   too). The match is on the import TOKEN, so a trailing comment naming an
   allowed package cannot hide a violation. Three path-anchored greps;
   comments that do not quote the name, and generated type names, cannot
   match. **[gate]**
   *Why:* "same behavior" across web, desktop, CLI and future A2A peers
   is a property of there being one implementation; the gate is "one
   process owns `~/.zbot/`" made mechanical for every `cmd/` (the one-shot
   `tools/` mains are out of scope by 1.1/4.1). The general dependency graph
   (`backend/AGENTS.md`) stays the reviewer's — a tier table would rot.
   In the new tree (09) the rule is a GATE ROW for the CLI,
   `agent-jk/cmd/zbot`: its PRODUCTION closure under `zbot/` names the
   generated client (`zbot/daemon/apiclient`) and itself — never a shard,
   never the server (`scripts/backend-gates.sh` rule 5.5; an empty
   measurement fails; a planted shard import fails by name). The test
   closure may add `daemon/apiconformance`, the fixture that drives a
   daemon through the same client.

5.6 The client conformance suite (`internal/apiconformance`) is opt-in
   (`ZBOT_CONFORMANCE=1`, `task test:conformance`, inside `task verify`
   after the budget gate): it builds the real daemon with cgo and starts
   it in a throwaway home, so `go test ./...` — the budget gate — must
   never pay for it (the suite decides in `TestMain`, before any build).
   Every manifest id has a Go scenario; every id that lists the web client
   is tagged `@scenario:<id>` in a Playwright title
   (`agent-jk/ui/tests/unit/conformance-coverage.test.ts`). **[test]** (both
   sides fail on an uncovered id)
   *Why:* "same behavior" across clients is a property of every adapter
   passing the same scenarios, not of them reading the same spec.

5.7 The retired capability names "chitta" and "khosha" (renamed to
   Alaya — rename-chitta-khosha, rename-khosha-alaya) live only in the
   renames' own seams: the legacy directories, the legacy meta table and
   the former config keys they migrate, their tests, the rule texts, the
   archives and the dated records, and the comments that point at
   archived change names. **[gate]**
   (`scripts/backend-gates.sh` rule 5.7 greps tracked AND untracked files
   for either name minus an explicit allow-list — a new mention needs a
   deliberate entry — and also fails on the mangled change name a blanket
   replace leaves behind, `rename-chitta-alaya`, anywhere outside the
   archives, the renaming change, the rule texts and the handoff.)
   *Why:* a rename that silently leaves the old name in a user-facing
   string, a config key or a doc is not a rename; the allow-list keeps the
   exceptions visible instead of scattering them.

6. Unit boundaries (the zh + shards + agent-jk taxonomy —
   `docs/architecture/goal-repository-layout.md`). `zh/` imports nothing
   outside itself; a shard imports `zh/` and itself, never another shard
   or `agent-jk/`; nothing imports `agent-jk/`. The composition root
   (the composition root — `backend/zh/cmd/zhd` on the donor today, the
   daemon's headless `main.go` from 07) is the one place that names shards
   and the daemon. **[gate]**
   (`scripts/backend-gates.sh` rule 6 walks each unit's `go list -deps`
   closure, so a reach through an intermediary counts. **6.4** (06): the
   daemon (`daemon/`) is a composer — it imports `zh/` and `shards/` and
   third-party libraries, and nothing below it may reach `zbot/daemon`;
   it is neither zh (chi/oapi-codegen are third-party) nor a shard (it
   names the kernel and the engine concretely). **6.3** (08): the product
   (`agent-jk/`) composes zh, shards and the daemon; nothing below it may
   reach `zbot/agent-jk` (go list closure AND the raw import literal),
   and its own closure names only those four — enforced, plant-falsified
   both ways. For the REBUILT tree
   the rule is **enforced, not advisory**, per shard in `ENFORCED_SHARDS`
   (`tools memory engine`): two lines — `GOWORK=off go vet` (a shard that
   cannot resolve its own imports fails) and a captured `go list -deps
   -test` that names any `zbot/` path outside `zh` and the shard (so a
   cross-shard import that resolves still fails, by name). Both lines are
   plant-falsified. The advisory count remains for the donor until it
   retires.)
   *Why:* the 24-package flat namespace had three kinds of package and no
   rule between them; a piece imported compose from one root and its
   capability from another. The rule is what makes "shard" mean something
   a compiler can check.

7. Hygiene is a ratchet. EVERY row measures the donor AND the rebuilt tree
   (`zh/` + `shards/` + `daemon/`) — the gate ran from `backend/` with `find .` and
   five of eight rows never saw the rebuilt tree until 05. Per unit,
   these numbers may not grow above the baselines recorded in
   `scripts/hygiene-gates.sh`: unreachable
   functions (`deadcode -test`, measured from the workspace root because
   a caller in another module is invisible from inside one — zh alone
   reports 72 false hits; its output is FILE paths. Two allow classes, by
   NAME: test doubles, and harness entry points — exported names the
   rebuilt composition root will call once re-pointed at the shards,
   recorded in the owning shard's AGENTS.md so the next change keeps the
   promise. A name nothing calls is deleted, never allowlisted), files over the
   LOC budget without a grandfather, `nolint` directives, TODO/FIXME/HACK
   markers, `Deprecated:` markers, `panic(` outside main/test/generated,
   named `any` fields (type-erased seams), and `golangci-lint` findings
   over `zh/` and every shard (the backend's config; entered with 05 at
   50 — 02/04's exported-comment debt). **[gate]**
   (`scripts/hygiene-gates.sh`, run by `task hygiene` inside `task verify`.)
   A baseline only moves down, and only in the same commit that pays the
   debt — the diff is the record. A metric that cannot measure is a
   failure, never a zero: a missing linter or a loop over zero modules
   fails the gate (both plant-falsified with 05 — the third fail-open
   gate this repo has had, after 03's `$0` and 04's allowlist regex).
   *Why:* structure rots from the inside. `unused` sees package-level
   dead symbols but not exported ones nothing calls (453 in the engine
   alone); 110 suppressed warnings are 110 debts a reviewer must
   re-justify. Absolute targets go stale; "never worse than today" does
   not.

## Characterization tests as rule enforcement

Where current behavior is buggy but its fix is out of scope (F-15, F-23, F-24,
F-30), the rule is a **characterization test that pins the bug** plus a ledger
entry in the owning follow-up — never a silent comment. When the follow-up
lands, the test flips to assert the fixed semantics. Current pinned-bug tests:
`chat/emit_test.go`, `engine/eino/adapter_test.go` (detach + overlap),
`recalleval` vector-insensitivity.
