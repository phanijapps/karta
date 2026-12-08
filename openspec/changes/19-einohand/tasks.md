# Tasks

einohand's seam, change 19 of five (`plan.md` §10, v3 numbering): the module,
one `bash` schema, `karta` mediated at the first token, verbs under inner
names, durable-first rows and events, the engine-contract suite. Nothing is
selectable yet. Per commit: the touched units green; every guard
plant-falsified (make it fail by breaking the rule it guards, restore — one
"planted:" clause per task). The first engine is read, never imported.

## 1. The module and the schema

- [ ] 19.1 Worktree `factory/19-einohand` from `main`; the superseded
  `factory/18-einohand` branch and worktree removed (its plan lives on here,
  amended). `engines/einohand` as
  its own module (`zbot/engine/einohand`; replaces to `../../zh` and
  `../../shards/engine`), `go.work`, `ENFORCED_ENGINES="eino einohand"`,
  `AGENTS.md`. Then the package skeleton: constructor and dependency
  contracts, `Name`, `Cancel`, `IsLive`, `Steer`, `Resume` parity, the
  `bash` schema (`bash_schema.go`), and the lean driver's first round over a
  fake Eino model. Measures: `TestEinohandEngineSeam` — the seam answers,
  cancellation is idempotent, exactly one definition on every request.
  Planted: a second schema mounted.
- [ ] 19.2 Durable-first records (`run_records.go`): the intent row before
  execution, the result row after, `agent_step` / `tool_call` /
  `hook_decision` / `session` appended before publication, the run's
  attribution, usage, safe call descriptors. Measures:
  `TestEinohandDurableEvents` (real SQLite, fake model, fake bus). Planted:
  publishing before the append; a swapped row ID.

## 2. The command and the seam

- [ ] 19.3 `karta_command.go`: the exact-token rule, one strict parse (fixed
  words, quoted atoms, `--json` objects, `--` task text, the 16 KiB command
  cap, the 48 KiB result cap), the verb registry and `help`. Measures:
  `TestEinohandCommandRouting` — mediated, invalid-after-`karta` refuses and
  never falls back, pipes / `sudo` / `$(…)` / `env` / `nohup` / `exec` /
  backticks / quoted `karta` / `kartax` are not mediated. Planted: an invalid
  leading `karta` routed to the shell path.
- [ ] 19.4 `capability_dispatch.go`: the per-run inventory, inner-name
  execution with PreToolUse / PostToolUse, the allowlist, local-only and
  depth rules, typed approvals, the stable result codes. Measures:
  `TestEinohandInnerPolicy` — a hook blocks under the inner name, an
  allowlisted-out verb is refused, a denied approval never runs, the record
  carries the inner name while the assistant row carries `bash`. Planted:
  hooks applied under `bash`; a denied approval run.

## 3. Proof and close

- [ ] 19.5 The engine-contract suite against einohand: `TestEinohandContractSuite`
  runs `contracttest.Suite` with the first engine's fixture shape
  (`engines/eino/adapter_test.go:273`). Planted: a frame the suite checks,
  dropped from the driver.
- [ ] 19.6 `engines/einohand/boundary_test.go` (the first engine's pattern):
  the module's closure, standalone, is `zbot/zh`, `zbot/shard/*` and itself.
  Measures: `TestBoundary`; `task gates` with `einohand` in
  `ENFORCED_ENGINES`. Planted: the shard allowance removed (names the shard
  deps); an engine importing `zbot/daemon/uiprefs` with its module made to
  resolve (6.6 names it).
- [ ] 19.7 Spike S1 recorded in `ACCEPTANCE.md` (K1: zero hits; K2); the
  root `AGENTS.md` map gains the second engine; read-only review; every
  P0/P1 re-verified by running; `task verify`; the one-shot prints
  `ALL ACS MET`; each AC's FAIL on `main` recorded.
