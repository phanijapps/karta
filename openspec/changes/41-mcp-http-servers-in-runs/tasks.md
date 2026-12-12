# 41 — tasks

- [x] 41.1 **Tests first:** `mcp.TestExecutorServesAStreamableHttpServer`, `TestAServerWithNoTransportIsSkipped`, `TestDualTransportServerRunsOverItsCommand`, `TestAChangedEndpointRestartsAUrlServer`, `TestARotatedKeyKeepsTheToolsIdentity`, `TestTheEndpointRedactor`, `TestAUrlSecretNeverReachesALogOrAnError`, `TestADeadUrlServerRedialsOnTheNextCall`, `TestAStallingUrlServerDoesNotHoldTheStart`, `TestASlowUrlToolCallKeepsItsWholeDeadline`, `TestWithCapabilitiesAcceptsAUrlServer`; the product scenario `research.mcp-url-server` — FAIL on `alpha-hand 42ebb3e` recorded.
- [x] 41.2 **The dial:** the roster keeps command-or-URL servers; `start` picks the transport from the spec.
- [x] 41.3 **Identity and secrets:** the generation hashes the endpoint without its query; liveness checks accept a URL; `scrubEndpoint` (a single-pass redactor) on the start-failure log and the call path's re-dial; a URL server's dial bounded — no standalone SSE, no SDK retries, a header timeout.
- [x] 41.4 **The product scenario:** a URL server added through the API, a research run calling it over `karta mcp call`, the tool's output in the transcript.
- [x] 41.5 **Records:** seventeen plants (two guards recorded as not planted), the `mcp-management` and `shard-tools` deltas, the package documents, the product record; plants; the oracle; `zbot-reviewer`; on the owner's home: `tavily-search` in a research run, the log checked for the key.

Rounds: 1 (3 P1 + 5 P2), 2 (2 P1 + 3 P2), 3 (0 P0/P1 + 3 P2, test and record only) — all fixed. The owner's-home check (a research run on `tavily-search`, the log free of the key) runs after the merge and is recorded in the change summary then.
