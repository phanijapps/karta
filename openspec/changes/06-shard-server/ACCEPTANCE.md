# Acceptance Criteria — 06-shard-server

- [ ] **AC1 — Boundary holds.** `cd shards/server && CGO_ENABLED=1 GOWORK=off go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/zh(/|\.|$)|^zbot/shard/server(/|\.|_test|\[|$)'` → empty; `go test -run TestBoundary ./` → ok; `ENFORCED_SHARDS` in `scripts/backend-gates.sh` contains `server`.
- [ ] **AC2 — The server suite is the oracle.** `cd shards/server && CGO_ENABLED=1 GOWORK=off go test -race -count=3 -timeout 600s ./...` → ok (the donor's 33 test files, migrated to the seam types, against copied code).
- [ ] **AC3 — Copied, not moved; zh stays four packages and pure.** `ls zh` dirs = `compose domain eventbus progress`; `grep -c require zh/go.mod` = 0; every zh package has a `purity_test.go`; the shard's non-test LOC < 26,000; workspace-measured deadcode in `zh/` and `shards/` = the named allowlist only (the harness entry points recorded in each shard's AGENTS.md).
- [ ] **AC4 — Any combination, on the API.** `go test -run TestWardRoutesGatedBySlot ./...` in the shard → ok: with no `"wards"` slot bound `GET /api/wards` is 404 and `chi.Walk` finds no `/api/wards` pattern; bound to the reference provider it is 200 with the roster. `grep -c "mcp-bridge" docs/architecture/goal-repository-layout.md` = 0 and `ls shards | grep -c mcp-bridge` = 0.
- [ ] **AC5 — Contract-first holds.** `git diff --quiet main -- contracts/openapi.yaml` → no diff; `task codegen && git diff --quiet -- shards/server/apigen` → zero drift after regeneration; `docs/architecture/goal-repository-layout.md` names `shards/server` and not `zh/server`.

One-shot (from the repo root; each check in its own subshell):
```bash
export CGO_ENABLED=1 GOWORK=off
( cd shards/server && ! go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/zh(/|\.|$)|^zbot/shard/server(/|\.|_test|\[|$)' ) && \
( cd shards/server && go test -count=1 -run TestBoundary ./ >/dev/null ) && \
grep -q 'ENFORCED_SHARDS=".*server' scripts/backend-gates.sh && \
( cd shards/server && go test -race -count=3 -timeout 600s ./... >/dev/null ) && \
[ "$(find zh -mindepth 1 -maxdepth 1 -type d ! -name '.*' -exec basename {} \; | sort | tr '\n' ' ')" = "compose domain eventbus progress " ] && \
! grep -qE '^\s*require ' zh/go.mod && [ "$(ls zh/*/purity_test.go | wc -l)" = 4 ] && \
( cd shards/server && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 26000 ] ) && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/... ./backend/zh/cmd/zhd/ 2>/dev/null | grep -E '^(zh|shards)/[^ ]*\.go:[0-9]+:[0-9]+: unreachable (func|method)' | grep -vE "$(sed -n "s/^newtree_allow='\\(.*\\)'$/\\1/p" scripts/hygiene-gates.sh)" | wc -l)" = 0 ] && \
( cd shards/server && go test -count=1 -run TestWardRoutesGatedBySlot ./... >/dev/null ) && \
[ "$(grep -c 'mcp-bridge' docs/architecture/goal-repository-layout.md)" = 0 ] && [ "$(ls shards | grep -c mcp-bridge)" = 0 ] && \
git diff --quiet main -- contracts/openapi.yaml && \
( task codegen >/dev/null && git diff --quiet -- shards/server/apigen ) && \
grep -q 'shards/server' docs/architecture/goal-repository-layout.md && ! grep -q 'zh/server' docs/architecture/goal-repository-layout.md && \
echo "ALL ACS MET"
```
