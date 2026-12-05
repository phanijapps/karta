# Acceptance Criteria — 02-kernel-domain

- [ ] **AC1 — Pure.** `cd zh && [ -z "$(go list -deps ./domain | grep -v '^zbot/zh/domain$' | grep '\.')" ]` (stdlib only).
- [ ] **AC2 — Green.** `cd zh && go test -race -count=20 ./... && go vet ./...` → ok.
- [ ] **AC3 — Copied by weight, not by weight-of-file — at THIS change's close.** `wc -l zh/domain/*.go | tail -1` is **under 1,600 LOC** when this change archives (the donor's `domain` is 2,531; the memory types the tools shard does not name are left for 04, which adds them when its code names them). AND `deadcode -test ./...` over `zh/` reports 0. The ceiling is a gate on *this* step, not a permanent cap — later proposals grow `zh/domain` only by what their shard names, each with its own deadcode-0 check.
- [ ] **AC4 — Nothing ahead of demand.** `ls zh/` shows exactly `compose`, `domain`, `eventbus` (no store/registry/providers/config).
- [ ] **AC5 — Old tree untouched.** `git diff <base>..HEAD --stat -- backend/` empty.

One-shot:
```bash
cd zh && [ -z "$(go list -deps ./domain | grep -v '^zbot/zh/domain$' | grep '\.')" ] && go test -race -count=20 ./... >/dev/null && go vet ./... && \
[ "$(wc -l domain/*.go | tail -1 | awk '{print $1}')" -lt 1600 ] && [ "$(go run golang.org/x/tools/cmd/deadcode@latest -test ./... | grep -c unreachable)" = 0 ] && cd .. && \
[ "$(ls zh | sort | tr '\n' ' ')" = "compose domain eventbus " ] && [ -z "$(git diff $(git merge-base HEAD origin/main)..HEAD --stat -- backend/)" ] && echo "ALL ACS MET"
```
