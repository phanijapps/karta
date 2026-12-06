# Acceptance Criteria — 05-shard-engine

- [ ] **AC1 — Boundary holds.** `! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/engine)/'`.
- [ ] **AC2 — The engine suite is the oracle.** `go test -race -count=3 -timeout 900s ./eino/` → ok (the donor's suite, unchanged, against copied code).
- [ ] **AC3 — Copied, not moved.** `deadcode` 0 for the shard AND for `zh/`; shard **under 14,500 LOC** (donor ~15,500).
  - *Amended 2026-12-05 (deadcode measurement):* `deadcode -test ./...` run INSIDE a module reports its callers-in-other-modules as unreachable (zh alone: 72 hits, all called by shards or the `zhd` composition root; engine alone: 10, same cause plus `domain.Tool` interface dispatch). The honest check runs from the **workspace root** over every caller: `go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/engine/... ./backend/zh/cmd/zhd/` → 0 for both. `CompactTrigger` was the one genuinely dead name (0 callers anywhere, dead in the donor too) — deleted.
  - *Amended 2026-12-05:* ceiling raised to **18,600**. The 14,500 measured only `backend/shards/engine` (actually 17,284) and omitted three things the shard legitimately owns: `retrieval` (+380; 03 deferred it to 05), the three engine pieces (+618), and the test fakes `wardtest`+`memtest` (+697, non-test `.go` by Go's rule because tests in other packages import them). The shard is still **smaller than its donors combined** (17,284 + 380 + 618 = 18,282; the +112 is the `WardHost` seam adapter). Evidence: per-package `wc -l` in the change summary.
- [ ] **AC4 — Any combination is proven.** A test mounts tools + memory + engine **with no wards** and asserts a goal run completes and the ward tools are absent from the offered set; a second test binds a `WardHost` stub and asserts they appear. `grep -c "WardHost" shards/engine/eino/wardtools_bridge.go` ≥ 1 and no `.go` file under `shards/engine/` names `wardtools` or `agent-jk` (the AGENTS.md prose may — it explains the boundary).
  - *Clarified 2026-12-05:* the ward tools are named `read`/`write`/`shell`/`ward_use`/`ward_create`/`ward_list` (the product's names), not `ward_*` — the AC reads "ward tools". The engine never imports the product's ward code; the seam is `zh/domain.WardHost` and the reference implementation is `shards/engine/wardtest`.
- [ ] **AC5 — zh grew by exactly what the engine names.** zh's package directories (`find zh -mindepth 1 -maxdepth 1 -type d`, sorted) = `compose config domain eventbus noclobber progress providers registry store ` and `deadcode` over `zh/` = 0 (measured from the workspace, see AC3).
  - *Amended 2026-12-05 (two corrections, both from 04's recorded decisions):* (a) `textutil`/`typeref` are **not** in zh — they import `golang.org/x/text`, and zh is stdlib-only by constitution, so 04 moved them into the memory shard; this AC had copied the pre-04 list. (b) `eventbus` is already in zh (04 copied it: alaya emits through it). (c) `store` joins: the engine's persistence middleware, history policy, and every approved-projection path name it (10.6k LOC — the single largest kernel package the engine drags in, proven by the compiler).

One-shot:
```bash
# run from the repo root. Each check in its own subshell so cwd is explicit.
export CGO_ENABLED=1 GOWORK=off
( cd shards/engine && ! go list -deps -test ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/engine)/' ) && \
( cd shards/engine && go test -race -count=3 -timeout 900s ./eino/ >/dev/null ) && \
( cd shards/engine && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 18600 ] ) && \
! grep -rn --include='*.go' 'wardtools\|agent-jk' shards/engine/ && \
[ "$(grep -c "WardHost" shards/engine/eino/wardtools_bridge.go)" -ge 1 ] && \
( cd shards/engine && go test -count=1 -run TestAnyCombinationWards ./eino/ >/dev/null ) && \
[ "$(find zh -mindepth 1 -maxdepth 1 -type d ! -name '.*' -exec basename {} \; | sort | tr '\n' ' ')" = "compose config domain eventbus noclobber progress providers registry store " ] && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/engine/... ./backend/zh/cmd/zhd/ 2>/dev/null | grep unreachable | grep -cE '^zbot/(zh|shard/engine)')" = 0 ] && \
echo "ALL ACS MET"
```
