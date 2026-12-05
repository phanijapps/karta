# Acceptance Criteria — 04-shard-memory

- [ ] **AC1 — Boundary holds.** `! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/memory)/'`.
- [ ] **AC2 — Green, race.** `go test -race -count=20 ./...` ok; `go vet` clean.
- [ ] **AC3 — Copied, not moved.** `deadcode` 0; shard **under 6,500 LOC** (donor ~10,000).
- [ ] **AC4 — Off is real.** A test proves a failed publish **closes** the opened system (asserts `Closing()`), and a test proves the embeddings piece is **active with status off** on an unprovisioned machine (no network).
- [ ] **AC5 — zh stayed small.** `ls zh | sort | tr '\n' ' '` = `compose domain eventbus noclobber textutil typeref ` — nothing else entered.

One-shot:
```bash
cd shards/memory && ! go list -deps ./... | grep '^zbot/' | grep -vE '^zbot/(zh|shard/memory)/' && go test -race -count=20 ./... >/dev/null && go vet ./... && \
[ "$(go run golang.org/x/tools/cmd/deadcode@latest -test ./... | grep -c unreachable)" = 0 ] && [ "$(find . -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)" -lt 6500 ] && cd ../.. && \
[ "$(ls zh | sort | tr '\n' ' ')" = "compose domain eventbus noclobber textutil typeref " ] && echo "ALL ACS MET"
```
