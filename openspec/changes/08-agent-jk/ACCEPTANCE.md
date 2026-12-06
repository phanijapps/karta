# Acceptance Criteria — 08-agent-jk

- [ ] **AC1 — The product is the seam's implementation, and nothing imports it.** `cd agent-jk && CGO_ENABLED=1 GOWORK=off go build -o /dev/null .` → ok; its closure names only `zbot/zh`, `zbot/shard/*`, `zbot/daemon`, `zbot/agent-jk` under `zbot/`; `grep -rl 'var _ domain.WardHost = (\*wardtools.Host)(nil)\|var _ domain.WardProvider = (\*wards.Vault)(nil)' agent-jk` → both files; from the workspace root, `go list -deps -test zbot/zh/... zbot/shard/... zbot/daemon/...` has no `zbot/agent-jk` path.
- [ ] **AC2 — With the vault bound, every scenario runs.** `cd daemon && CGO_ENABLED=1 GOWORK=off ZBOT_CONFORMANCE_TARGET=product ZBOT_CONFORMANCE=1 go test -race -count=1 -v ./apiconformance/` → ok, with `--- PASS: TestScenarios/wards.list`, `--- PASS: TestScenarios/session.warden-marker` (RUN, not skipped) and `--- SKIP: TestScenarios/wards.unwired`.
- [ ] **AC3 — The daemon alone is exactly as 07 left it.** The same suite with the default target → ok, with `--- SKIP: TestScenarios/wards.list`, `--- SKIP: TestScenarios/session.warden-marker`, `--- PASS: TestScenarios/wards.unwired`.
- [ ] **AC4 — The allowlist reaches its floor; the recipe is one library.** Workspace `deadcode` (GOWORK=) over `zbot/zh/... zbot/shard/... zbot/daemon/... zbot/agent-jk/... ./backend/zh/cmd/zhd/`, filtered to `^(zh|shards|daemon|agent-jk)/`, names exactly `readFileTool.Def wardGuard.Def`; `newtree_allow` lists only those and not `NewWardGuard`; both mains are ≤ 40 lines and contain no `compose.New(`, `.Mount(` or `server.New(`.
- [ ] **AC5 — The vault honours the storage rule; no contract change.** `go test ./wards/` in agent-jk → ok, including a test that a `wards.vault_root` inside the home is rejected; `git diff --quiet main -- contracts/` → no diff.

One-shot (from the repo root; each check in its own subshell):
```bash
export CGO_ENABLED=1 GOWORK=off PATH="$HOME/go/bin:$PATH"
( cd agent-jk && go build -o /dev/null . ) && \
( cd agent-jk && out="$(go list -deps -test ./... 2>&1)" && [ -n "$out" ] && ! printf '%s\n' "$out" | grep '^zbot/' | grep -vE '^zbot/(zh|shard|daemon|agent-jk)(/|\.|_test|\[|$)' ) && \
[ "$(grep -rlE 'var _ domain\.WardHost = \(\*wardtools\.Host\)\(nil\)' agent-jk | wc -l)" = 1 ] && [ "$(grep -rlE 'var _ domain\.WardProvider = \(\*wards\.Vault\)\(nil\)' agent-jk | wc -l)" = 1 ] && \
[ "$(go list -deps -test zbot/zh/... zbot/shard/... zbot/daemon/... 2>/dev/null | grep -c '^zbot/agent-jk')" = 0 ] && \
( cd daemon && ZBOT_CONFORMANCE_TARGET=product ZBOT_CONFORMANCE=1 go test -race -count=1 -v ./apiconformance/ > /tmp/conf-product.log 2>&1 ) && grep -qE -- '--- PASS: TestScenarios/wards\.list' /tmp/conf-product.log && grep -qE -- '--- PASS: TestScenarios/session\.warden-marker' /tmp/conf-product.log && grep -qE -- '--- SKIP: TestScenarios/wards\.unwired' /tmp/conf-product.log && grep -qE '^ok ' /tmp/conf-product.log && \
( cd daemon && ZBOT_CONFORMANCE=1 go test -count=1 -v ./apiconformance/ > /tmp/conf-daemon.log 2>&1 ) && grep -qE -- '--- SKIP: TestScenarios/wards\.list' /tmp/conf-daemon.log && grep -qE -- '--- PASS: TestScenarios/wards\.unwired' /tmp/conf-daemon.log && grep -qE '^ok ' /tmp/conf-daemon.log && \
[ "$(GOWORK= go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/... zbot/daemon/... zbot/agent-jk/... ./backend/zh/cmd/zhd/ 2>/dev/null | grep -E '^(zh|shards|daemon|agent-jk)/[^ ]*\.go:[0-9]+:[0-9]+: unreachable (func|method)' | sed 's|.*unreachable func: ||' | sort | tr '\n' ' ')" = "readFileTool.Def wardGuard.Def " ] && \
! grep -q 'NewWardGuard' scripts/hygiene-gates.sh && \
[ "$(wc -l < agent-jk/main.go)" -le 40 ] && [ "$(wc -l < daemon/cmd/zbotd/main.go)" -le 40 ] && ! grep -lE 'compose\.New\(|\.Mount\(|server\.New\(' agent-jk/main.go daemon/cmd/zbotd/main.go && \
( cd agent-jk && go test -count=1 ./wards/ >/dev/null ) && \
git diff --quiet main -- contracts/ && \
echo "ALL ACS MET"
```
