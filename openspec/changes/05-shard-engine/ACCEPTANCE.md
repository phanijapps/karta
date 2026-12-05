# Acceptance Criteria — 05-shard-engine

- [ ] **AC1 — Boundary holds.** `! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/engine)/'`.
- [ ] **AC2 — The engine suite is the oracle.** `go test -race -count=3 -timeout 900s ./eino/` → ok (the donor's suite, unchanged, against copied code).
- [ ] **AC3 — Copied, not moved.** `deadcode` 0 for the shard AND for `zh/`; shard **under 14,500 LOC** (donor ~15,500).
- [ ] **AC4 — Any combination is proven.** A test mounts tools + memory + engine **with no wards** and asserts a goal run completes and `ward_*` tools are absent from the offered set; a second test binds a `WardHost` stub and asserts they appear. `grep -c "WardHost" shards/engine/eino/*.go` ≥ 1 and `! grep -rn "wardtools\|agent-jk" shards/engine/`.
- [ ] **AC5 — zh grew by exactly what the engine names.** `ls zh | sort | tr '\n' ' '` = `compose config domain eventbus noclobber progress providers registry textutil typeref ` and `deadcode` over `zh/` = 0.

One-shot:
```bash
cd shards/engine && ! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/engine)/' && go test -race -count=3 -timeout 900s ./eino/ >/dev/null && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test ./... | grep -c unreachable)" = 0 ] && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 14500 ] && cd ../.. && \
! grep -rn "wardtools\|agent-jk" shards/engine/ && \
[ "$(ls zh | sort | tr '\n' ' ')" = "compose config domain eventbus noclobber progress providers registry textutil typeref " ] && [ "$(cd zh && go run golang.org/x/tools/cmd/deadcode@latest -test ./... | grep -c unreachable)" = 0 ] && echo "ALL ACS MET"
```
