# Acceptance Criteria — 06-daemon

- [ ] **AC1 — Rule 6.4 holds.** (a) `cd daemon && CGO_ENABLED=1 GOWORK=off go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard|daemon)(/|\.|_test|\[|$)'` → empty; (b) from the workspace root, `go list -deps -test zbot/zh/... zbot/shard/... | grep -c '^zbot/daemon'` → 0 (nothing below the daemon depends on it).
- [ ] **AC2 — The server suite is the oracle.** `cd daemon && CGO_ENABLED=1 GOWORK=off go test -race -count=3 -timeout 600s ./...` → ok (the donor's 33 test files, migrated to the seam types, against copied code).
- [ ] **AC3 — zh grows only by what the daemon names, in domain only; copied, not moved.** The zh diff vs `main` touches `zh/domain/` and nothing else (`git diff --name-only main -- zh/ | grep -vE '^zh/domain/'` → empty); zh has exactly `compose domain eventbus progress`, `go.mod` has no third-party `require`, every `purity_test.go` passes; the daemon's non-test LOC < 26,000; workspace-measured deadcode in `zh/` and `shards/` unchanged (the named allowlist only).
  - *Amended 2026-12-05:* the original said "zh untouched". Decision 3 of the proposal already says the ward seam grows by what the ward handlers call, and the daemon's handlers also name the MCP probe contract (`Prober`, `ProbeResult`, …) and `NormalizeSessionType` — all pure, all in `zh/domain` (`ward_api.go`, `mcp_probe.go`, `WardVault.Index/Detail/Root`). Purity holds; nothing outside domain changed.
- [ ] **AC4 — Any combination, on the API.** `cd daemon && go test -count=1 -v -run TestWardRoutesGatedByVault ./server/` → the test RUNS (`--- PASS`, never "no tests to run"): nil `WardVault` → `GET /api/wards` 404 and `chi.Walk` finds no `/api/wards` pattern; bound to the reference provider → 200 with the roster. the goal doc's shard-list line does not name `mcp-bridge` (`! grep -qE '^├── shards/.*mcp-bridge' docs/architecture/goal-repository-layout.md`; the doc may still SAY it was retired) and `ls shards | grep -c mcp-bridge` = 0.
- [ ] **AC5 — Contract-first holds.** `git diff --quiet main -- contracts/openapi.yaml` → no diff; `task codegen && git diff --quiet -- daemon/server/apigen` → zero drift after regeneration; the goal doc's layout tree lists `daemon/` and no `zh/server` entry (`! grep -qE '^\s*├── zh/.*server'`), and its binaries table has no `zh alone` row (the "Decisions closed" record MAY say "not `zh/server`: …").

One-shot (from the repo root; each check in its own subshell):
```bash
export CGO_ENABLED=1 GOWORK=off PATH="$HOME/go/bin:$PATH"
( cd daemon && ! go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard|daemon)(/|\.|_test|\[|$)' ) && \
[ "$(go list -deps -test zbot/zh/... zbot/shard/... 2>/dev/null | grep -c '^zbot/daemon')" = 0 ] && \
( cd daemon && go test -race -count=3 -timeout 600s ./... >/dev/null ) && \
[ "$(git diff --name-only main -- zh/ | grep -vcE '^zh/domain/')" = 0 ] && [ "$(find zh -mindepth 1 -maxdepth 1 -type d ! -name '.*' -exec basename {} \; | sort | tr '\n' ' ')" = "compose domain eventbus progress " ] && ! grep -qE '^\s*require ' zh/go.mod && ( cd zh && go test -count=1 -run TestPurity ./... >/dev/null ) && \
( cd daemon && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 26000 ] ) && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/... zbot/daemon/... ./backend/zh/cmd/zhd/ 2>/dev/null | grep -E '^(zh|shards)/[^ ]*\.go:[0-9]+:[0-9]+: unreachable (func|method)' | grep -vE "$(sed -n "s/^newtree_allow='\\(.*\\)'$/\\1/p" scripts/hygiene-gates.sh)" | wc -l)" = 0 ] && \
( cd daemon && go test -count=1 -v -run 'TestWardRoutesGatedByVault' ./server/ 2>&1 | grep -qE '^(--- PASS|ok)' ) && ! ( cd daemon && go test -count=1 -v -run 'TestWardRoutesGatedByVault' ./server/ 2>&1 | grep -q 'no tests to run' ) && \
! grep -qE '^├── shards/.*mcp-bridge' docs/architecture/goal-repository-layout.md && [ "$(ls shards | grep -c mcp-bridge)" = 0 ] && \
git diff --quiet main -- contracts/openapi.yaml && \
( task codegen >/dev/null && git diff --quiet -- daemon/server/apigen ) && \
grep -qE '^├── daemon/' docs/architecture/goal-repository-layout.md && ! grep -qE '^\s*├── zh/.*server' docs/architecture/goal-repository-layout.md && ! grep -qE '\| zh alone \|' docs/architecture/goal-repository-layout.md && \
echo "ALL ACS MET"
```
