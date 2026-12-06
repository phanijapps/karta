# Tasks

Copy by reference. Per commit: `go build && go test -race` green in the
shard and in `zh`. The server's own suite (33 test files, 2.6s) is the
behavior oracle; the apiconformance suite (a real daemon) arrives with
the composition root, not here.

## 0. Ratify the map (docs only — the three decisions, before any code)

- [ ] 0.1 `docs/architecture/goal-repository-layout.md`: the HTTP surface
  is `shards/server` (not `zh/server`) with the stdlib-only evidence;
  `mcp-bridge` struck from the shard list (MCP is in `shards/tools`; the
  probe goes with the server); "Decisions still open" closed — ward
  routes gated by the slot, intent is in the engine shard (it needs the
  engine; zh was never possible). Root `AGENTS.md` Repository Map + the
  rule-6.2 row updated in the same commit.

## 1. The module and the copy

- [ ] 1.1 `shards/server/go.mod` (`zbot/shard/server`, `replace zbot/zh =>
  ../../zh`), `go.work` entry, `backend/third_party` symlink in the
  worktree. `boundary_test.go` (package `server_test`) from the tools
  shard's, self prefix changed — and a resolving cross-shard plant fails
  it before anything else is copied.
- [ ] 1.2 Copy `backend/zh/server` → `shards/server` (handlers + the
  33 test files) with `godedup`/whole-file copy; rewrite
  `zbot/backend/zh/{domain,eventbus,compose}` → `zbot/zh/…`. Build; let
  the compiler name every kernel method the handlers call; carve each
  into a `zh/domain` interface (`SessionStore`, `ProviderCatalog`,
  `RegistryReader`, … — names follow what the handlers actually do).
  zh purity + deadcode per commit. `go.mod` tidy in zh, every shard.
- [ ] 1.3 The services the handlers name, copied as their callers appear:
  `chat`, `scheduler`, `skillhub`, `mcpimport`, `uiprefs`. Each as its own
  package under `shards/server/`, each with an `AGENTS.md`. Resolve
  `skillhub`'s `github.com/a/b.git` import before copying it (placeholder
  or real? — record which).
- [ ] 1.4 Wards: the three `agent-jk/wards` imports become
  `domain.WardProvider`/`WardVault`, grown by exactly what the ward
  handlers call (the API's ward deletion — constitution rule 1 — becomes a
  `WardVault` method the product implements; the server never touches the
  vault's files). The two `tools/core` imports become `domain` names.

## 2. The ward gate

- [ ] 2.1 The server piece (`shards/server/piece.go`): `Needs` on
  `"wards"` is **optional** — the piece mounts with or without it; the
  ward routes are registered into the chi tree only when the committed
  view has the slot. Route mounting is a pure function of (router, slots).
- [ ] 2.2 `TestWardRoutesGatedBySlot`: unbound → `GET /api/wards` 404 and
  `chi.Walk` finds no `/api/wards` pattern; bound to `wardtest` → 200
  with the roster. Plant-falsify both directions (mount unconditionally →
  the 404 half fails; never mount → the 200 half fails).

## 3. Contract-first holds

- [ ] 3.1 `task codegen`: the server apigen config's `output:` becomes
  `shards/server/apigen/gen.go`; regenerate; zero uncommitted drift on a
  second run; `contracts/openapi.yaml` byte-identical to `main`.

## 4. The MCP probe arrives with its caller

- [ ] 4.1 Copy `backend/shards/mcp-bridge/mcpclient/mcpclient.go`'s probe
  path (`GoSDKProber` and its helpers) into `shards/server` beside the MCP
  handlers that call it; the redundant `piece/` is NOT copied. Confirm
  `shards/` has no `mcp-bridge` and the probe's suite (copied) is green.

## 5. Gates, lint, docs

- [ ] 5.1 `scripts/backend-gates.sh`: `ENFORCED_SHARDS` += `server`;
  plant-falsify (a resolving import of `zbot/shard/engine` fails by name).
- [ ] 5.2 `task lint:shards` clean for the shard; hygiene rows unchanged
  (a plant in the shard fails each extended row).
- [ ] 5.3 AGENTS.md: `shards/server/AGENTS.md` (what it is, the three
  decisions it embodies, the slot, how the kernel reaches it), one per
  package; root map + Verification updated.

## 6. Acceptance

- [ ] 6.1 Each AC verified to FAIL first, then pass; one-shot prints
  `ALL ACS MET`.
