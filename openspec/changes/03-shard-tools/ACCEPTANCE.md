# Acceptance Criteria — 03-shard-tools

- [ ] **AC1 — Boundary holds.** `cd shards/tools && ! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/tools)/'` (nothing outside zh and itself).
- [ ] **AC2 — Green, race.** `go test -race -count=20 ./...` → ok; `go vet ./...` clean.
- [ ] **AC3 — No dead code, copied not moved.** `deadcode -test ./... | grep -c unreachable` = 0, and the shard is **under 2,000 LOC** (donor was ~3,800).
- [ ] **AC4 — Proves the thesis.** A test exists in which a consumer piece obtains `.Tools()` through the slot **without any import of `zbot/shard/tools`** (`grep -c "shard/tools" <that test file>` = 0).
- [ ] **AC5 — Ward tools are not here.** No ward **code**: no Go file imports a ward or agent-jk package — `! grep -rnE '"zbot/[^"]*(ward|agent-jk)' --include='*.go' shards/tools/` — and no ward directory (`! ls shards/tools | grep -qi ward`). Prose may *mention* wardtools to explain its absence; the ban is on imports and directories.

One-shot:
```bash
cd shards/tools && ! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/tools)/' && go test -race -count=20 ./... >/dev/null && go vet ./... && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test ./... | grep -c unreachable)" = 0 ] && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 2000 ] && cd ../.. && \
! ls shards/tools | grep -qi ward && ! grep -rnE '"zbot/[^"]*(ward|agent-jk)' --include='*.go' shards/tools/ && echo "ALL ACS MET"
```
