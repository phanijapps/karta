# 41 — tasks

- [ ] 41.1 **Tests first:** `mcp.TestExecutorServesAStreamableHttpServer`, `TestDualTransportServerRunsOverItsCommand`, `TestAChangedEndpointRestartsAUrlServer`, `TestARotatedKeyKeepsTheToolsIdentity`, `TestAUrlSecretNeverReachesALogOrAnError`, `TestADeadUrlServerRedialsOnTheNextCall`; the product scenario `research.mcp-url-server` — FAIL on `alpha-hand 42ebb3e` recorded.
- [ ] 41.2 **The dial:** the roster keeps command-or-URL servers; `start` picks the transport from the spec.
- [ ] 41.3 **Identity and secrets:** the generation hashes the endpoint without its query; liveness checks accept a URL; `scrubEndpoint` on the start-failure log and the call-failure path.
- [ ] 41.4 **The product scenario:** a URL server added through the API, a research run calling it over `karta mcp call`, the tool's output in the transcript.
- [ ] 41.5 **Records:** the `mcp-management` and `shard-tools` deltas, the package documents, the product record; plants; the oracle; `zbot-reviewer`; on the owner's home: `tavily-search` in a research run, the log checked for the key.
