# Acceptance Criteria — 06-daemon

- [ ] **AC1 — Rule 6.4 holds.** (a) `cd daemon && CGO_ENABLED=1 GOWORK=off go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard|daemon)(/|\.|_test|\[|$)'` → empty; (b) from the workspace root, `go list -deps -test zbot/zh/... zbot/shard/... | grep -c '^zbot/daemon'` → 0 (nothing below the daemon depends on it).
- [ ] **AC2 — The server suite is the oracle.** `cd daemon && CGO_ENABLED=1 GOWORK=off go test -race -count=3 -timeout 600s ./...` → ok (the donor's 33 test files, migrated to the seam types, against copied code).
- [ ] **AC3 — zh is untouched; copied, not moved.** `git diff --quiet main -- zh/` → no diff at all; the daemon's non-test LOC < 26,000; workspace-measured deadcode in `zh/` and `shards/` unchanged (the named allowlist only).
- [ ] **AC4 — Any combination, on the API.** `cd daemon && go test -count=1 -run TestWardRoutesGatedByVault ./...` → ok: nil `WardVault` → `GET /api/wards` 404 and `chi.Walk` finds no `/api/wards` pattern; bound to the reference provider → 200 with the roster. the goal doc's shard-list line does not name `mcp-bridge` (`! grep -qE '^├── shards/.*mcp-bridge' docs/architecture/goal-repository-layout.md`; the doc may still SAY it was retired) and `ls shards | grep -c mcp-bridge` = 0.
- [ ] **AC5 — Contract-first holds.** `git diff --quiet main -- contracts/openapi.yaml` → no diff; `task codegen && git diff --quiet -- daemon/server/apigen` → zero drift after regeneration; `docs/architecture/goal-repository-layout.md` names `daemon/` and neither `zh/server` nor `zh alone`.

One-shot (from the repo root; each check in its own subshell):
```bash
export CGO_ENABLED=1 GOWORK=off
( cd daemon && ! go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard|daemon)(/|\.|_test|\[|$)' ) && \
[ "$(go list -deps -test zbot/zh/... zbot/shard/... 2>/dev/null | grep -c '^zbot/daemon')" = 0 ] && \
( cd daemon && go test -race -count=3 -timeout 600s ./... >/dev/null ) && \
git diff --quiet main -- zh/ && \
( cd daemon && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 26000 ] ) && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/... ./backend/zh/cmd/zhd/ 2>/dev/null | grep -E '^(zh|shards)/[^ ]*\.go:[0-9]+:[0-9]+: unreachable (func|method)' | grep -vE "$(sed -n "s/^newtree_allow='\\(.*\\)'$/\\1/p" scripts/hygiene-gates.sh)" | wc -l)" = 0 ] && \
( cd daemon && go test -count=1 -run TestWardRoutesGatedByVault ./... >/dev/null ) && \
! grep -qE '^├── shards/.*mcp-bridge' docs/architecture/goal-repository-layout.md && [ "$(ls shards | grep -c mcp-bridge)" = 0 ] && \
git diff --quiet main -- contracts/openapi.yaml && \
( task codegen >/dev/null && git diff --quiet -- daemon/server/apigen ) && \
grep -q 'daemon/' docs/architecture/goal-repository-layout.md && ! grep -qE 'zh/server|zh alone' docs/architecture/goal-repository-layout.md && \
echo "ALL ACS MET"
```
