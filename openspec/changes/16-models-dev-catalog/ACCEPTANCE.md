# Acceptance — 16-models-dev-catalog

Exactly five, each a command. Each FAILED on `main` before implementation
(recorded below); each must pass on the branch; the one-shot must print
`ALL ACS MET`. No test dials a provider or fetches the snapshot.

- [ ] **AC1 — The snapshot is pinned, trimmed, reproducible and
  measured.** The bundle and its provenance are committed; the digest,
  reproducibility, boundary and measured-facts tests pass.

```bash
[ -f shards/engine/modelsdev/bundle/models.dev.json.gz ] && [ -f shards/engine/modelsdev/bundle/meta.json ] \
&& ( cd shards/engine && CGO_ENABLED=1 GOWORK=off go test -count=1 -v -run 'TestBundleDigestMatchesMeta|TestBundleIsReproducible|TestIndexAnswersTheMeasuredFacts|TestSnapshotBoundary' ./modelsdev/ >/tmp/ac16-1.log 2>&1 ) \
&& grep -q '^--- PASS: TestBundleDigestMatchesMeta' /tmp/ac16-1.log && grep -q '^--- PASS: TestBundleIsReproducible' /tmp/ac16-1.log \
&& grep -q '^--- PASS: TestIndexAnswersTheMeasuredFacts' /tmp/ac16-1.log && grep -q '^--- PASS: TestSnapshotBoundary' /tmp/ac16-1.log && echo "AC1 MET"
```

- [ ] **AC2 — Identity is provider-qualified.** Binding by endpoint,
  host order, explicit id, never a local host; a cross match never claims
  provider scope.

```bash
( cd shards/engine && CGO_ENABLED=1 GOWORK=off go test -count=1 -v -run 'TestBindIsProviderQualified|TestLookupNeverPromotesCrossToProviderScope' ./modelsdev/ >/tmp/ac16-2.log 2>&1 ) \
&& grep -q '^--- PASS: TestBindIsProviderQualified' /tmp/ac16-2.log && grep -q '^--- PASS: TestLookupNeverPromotesCrossToProviderScope' /tmp/ac16-2.log && echo "AC2 MET"
```

- [ ] **AC3 — One chain, two named steps, an honest residual table.**
  The order holds step by step; the table keeps only ids the catalog
  lacks; enrichment never overrides the provider; tools known for a bound
  cloud model, tier never from the snapshot.

```bash
( cd shards/engine && CGO_ENABLED=1 GOWORK=off go test -count=1 -v -run 'TestResolveChainOrder|TestResidualTableStaysLocal|TestEnrichmentNeverOverridesTheProvider|TestTierNeverComesFromTheSnapshot|TestModelProposalAcceptsACloudModelWithBoundTools' ./providers/ ./modelrouting/ >/tmp/ac16-3.log 2>&1 ) \
&& for t in TestResolveChainOrder TestResidualTableStaysLocal TestEnrichmentNeverOverridesTheProvider TestTierNeverComesFromTheSnapshot TestModelProposalAcceptsACloudModelWithBoundTools; do grep -q "^--- PASS: $t" /tmp/ac16-3.log || exit 1; done \
&& [ "$(awk '/^var builtinLimits = \[\]limitEntry\{/{p=1} p{print} /^\}/{if(p) exit}' shards/engine/providers/limits.go | grep -oE '\{"[^"]+", [0-9]+, [0-9]+\}' | wc -l)" -le 8 ] \
&& ! awk '/^var builtinLimits = \[\]limitEntry\{/{p=1} p{print} /^\}/{if(p) exit}' shards/engine/providers/limits.go | grep -q '"glm-' && echo "AC3 MET"
```

- [ ] **AC4 — The refresh is explicit, opt-in and offline-safe.** Zero
  snapshot requests through boot, listing, a provider refresh and a run;
  the endpoint fetches once per call and reports each outcome; the
  contract carries the operation and sources.

```bash
( cd daemon && CGO_ENABLED=1 GOWORK=off go test -count=1 -v -run 'TestCatalogRefreshIsExplicitAndOfflineSafe' ./server/ >/tmp/ac16-4a.log 2>&1 && grep -q '^--- PASS: TestCatalogRefreshIsExplicitAndOfflineSafe' /tmp/ac16-4a.log ) \
&& ( cd daemon && CGO_ENABLED=1 GOWORK=off go test -count=1 -v -run 'TestNoSnapshotRequestThroughBootListProviderRefreshAndRun' ./boot/ >/tmp/ac16-4b.log 2>&1 && grep -q '^--- PASS: TestNoSnapshotRequestThroughBootListProviderRefreshAndRun' /tmp/ac16-4b.log ) \
&& grep -q 'catalog-min' contracts/openapi.yaml && grep -q '/api/models/catalog/refresh' contracts/openapi.yaml && echo "AC4 MET"
```

- [ ] **AC5 — The record.** The constitution names its one exception;
  the package docs say what changed; Settings shows provenance, refresh
  on click only, and the two window labels; specs validate; `task verify`
  is green as a contract change.

```bash
grep -q 'models.dev' AGENTS.md && grep -q 'catalog refresh' AGENTS.md \
&& grep -q 'models.dev' shards/engine/providers/AGENTS.md && [ -f shards/engine/modelsdev/AGENTS.md ] \
&& ( cd agent-jk/ui && pnpm exec playwright test tests/model-metadata.spec.ts 2>&1 | grep -q ' passed' ) \
&& ( export PATH="$HOME/go/bin:$PATH"; openspec validate 16-models-dev-catalog 2>&1 | grep -q 'is valid' ) \
&& ( export PATH="$HOME/go/bin:$PATH"; openspec validate --all 2>&1 | grep -q ' 0 failed' ) \
&& ( CONTRACT_CHANGE=1 task verify >/dev/null 2>&1 ) && echo "AC5 MET"
```

One-shot (from the repo root):
```bash
export CGO_ENABLED=1 GOWORK=off PATH="$HOME/go/bin:$PATH"
[ -f shards/engine/modelsdev/bundle/models.dev.json.gz ] && [ -f shards/engine/modelsdev/bundle/meta.json ] \
&& ( cd shards/engine && go test -count=1 -v -run 'TestBundleDigestMatchesMeta|TestBundleIsReproducible|TestIndexAnswersTheMeasuredFacts|TestSnapshotBoundary' ./modelsdev/ >/tmp/ac16-1.log 2>&1 ) \
&& grep -q '^--- PASS: TestBundleDigestMatchesMeta' /tmp/ac16-1.log && grep -q '^--- PASS: TestBundleIsReproducible' /tmp/ac16-1.log \
&& grep -q '^--- PASS: TestIndexAnswersTheMeasuredFacts' /tmp/ac16-1.log && grep -q '^--- PASS: TestSnapshotBoundary' /tmp/ac16-1.log \
&& ( cd shards/engine && go test -count=1 -v -run 'TestBindIsProviderQualified|TestLookupNeverPromotesCrossToProviderScope' ./modelsdev/ >/tmp/ac16-2.log 2>&1 ) \
&& grep -q '^--- PASS: TestBindIsProviderQualified' /tmp/ac16-2.log && grep -q '^--- PASS: TestLookupNeverPromotesCrossToProviderScope' /tmp/ac16-2.log \
&& ( cd shards/engine && go test -count=1 -v -run 'TestResolveChainOrder|TestResidualTableStaysLocal|TestEnrichmentNeverOverridesTheProvider|TestTierNeverComesFromTheSnapshot|TestModelProposalAcceptsACloudModelWithBoundTools' ./providers/ ./modelrouting/ >/tmp/ac16-3.log 2>&1 ) \
&& for t in TestResolveChainOrder TestResidualTableStaysLocal TestEnrichmentNeverOverridesTheProvider TestTierNeverComesFromTheSnapshot TestModelProposalAcceptsACloudModelWithBoundTools; do grep -q "^--- PASS: $t" /tmp/ac16-3.log || exit 1; done \
&& [ "$(awk '/^var builtinLimits = \[\]limitEntry\{/{p=1} p{print} /^\}/{if(p) exit}' shards/engine/providers/limits.go | grep -oE '\{"[^"]+", [0-9]+, [0-9]+\}' | wc -l)" -le 8 ] \
&& ! awk '/^var builtinLimits = \[\]limitEntry\{/{p=1} p{print} /^\}/{if(p) exit}' shards/engine/providers/limits.go | grep -q '"glm-' \
&& ( cd daemon && go test -count=1 -v -run 'TestCatalogRefreshIsExplicitAndOfflineSafe' ./server/ >/tmp/ac16-4a.log 2>&1 && grep -q '^--- PASS: TestCatalogRefreshIsExplicitAndOfflineSafe' /tmp/ac16-4a.log ) \
&& ( cd daemon && go test -count=1 -v -run 'TestNoSnapshotRequestThroughBootListProviderRefreshAndRun' ./boot/ >/tmp/ac16-4b.log 2>&1 && grep -q '^--- PASS: TestNoSnapshotRequestThroughBootListProviderRefreshAndRun' /tmp/ac16-4b.log ) \
&& grep -q 'catalog-min' contracts/openapi.yaml && grep -q '/api/models/catalog/refresh' contracts/openapi.yaml \
&& grep -q 'models.dev' AGENTS.md && grep -q 'catalog refresh' AGENTS.md \
&& grep -q 'models.dev' shards/engine/providers/AGENTS.md && [ -f shards/engine/modelsdev/AGENTS.md ] \
&& ( cd agent-jk/ui && pnpm exec playwright test tests/model-metadata.spec.ts 2>&1 | grep -q ' passed' ) \
&& openspec validate 16-models-dev-catalog 2>&1 | grep -q 'is valid' \
&& openspec validate --all 2>&1 | grep -q ' 0 failed' \
&& ( CONTRACT_CHANGE=1 task verify >/dev/null 2>&1 ) && echo "ALL ACS MET"
```

## Verified to FAIL (2026-12-07, `main` @ `b122d92`, before implementation)

Each command above was run against `main`, exactly as written:

- **AC1** — exit 1 at the first test: no
  `shards/engine/modelsdev/bundle/models.dev.json.gz`.
- **AC2** — `go test ./modelsdev/` → `FAIL ./modelsdev [setup failed]`
  (no such package); no PASS lines.
- **AC3** — `go test` exits 0 with `testing: warning: no tests to run`
  for both packages, **0 PASS lines** (first missing:
  `TestResolveChainOrder`), and the hand table holds **28** rows against
  the required ≤ 8.
- **AC4** — `go test -run TestCatalogRefreshIsExplicitAndOfflineSafe
  ./server/` → 0 PASS lines; `contracts/openapi.yaml` mentions neither
  `catalog-min` nor the refresh operation.
- **AC5** — dies at its first clause: `AGENTS.md` does not mention
  `models.dev`; nor does `providers/AGENTS.md`; `modelsdev/AGENTS.md` and
  `tests/model-metadata.spec.ts` are absent.

Note for the reader: AC3 and AC4's Go commands exit 0 on `main` because
`go test` reports `no tests to run` as success — which is why every AC
greps for its PASS lines instead of trusting an exit code.
