# Tasks

One pin, three guards, one re-run of the setup. Per commit: the shard green;
the oracle is the product's own startup log after `task setup:alaya`.

## 1. The pin and its guards

- [ ] 1.1 Worktree. `ORTVersion` → the binding's version (read from its
  README; 1.31.0 today); `ortPkgSHA`/`ortLibSHA` re-recorded from the real
  download; the comment names the binding it tracks.
- [ ] 1.2 The drift test (`ort_pin_test.go`): the binding's README version
  and header `ORT_API_VERSION` vs the pin — fails on any drift, with the
  two versions and the fix in the message.
- [ ] 1.3 The real-load test (presence-gated): loads the provisioned
  runtime and initializes the binding.
- [ ] 1.4 The fetch test (`ALAYA_ORT_FETCH=1`): download, verify both
  digests, extract.

## 2. The operator path and the record

- [ ] 2.1 `task setup:alaya` re-run on this machine: 1.31.0 fetched; the
  product started in a throwaway home with the operator's cache symlinked
  logs no "embedding producer off". The window restarted.
- [ ] 2.2 `shards/memory/AGENTS.md` (how to bump the pin), README (re-run
  setup after a binding upgrade), the `alaya-recall` delta validated.
- [ ] 2.3 Each AC verified to FAIL first, then pass; the one-shot prints
  `ALL ACS MET`.

## 3. Review and hardening

- [ ] 3.1 Read-only `zbot-reviewer` over the change scope; every P0/P1
  fixed, each finding re-verified by running.
- [ ] 3.2 `task verify` green after the fixes.
