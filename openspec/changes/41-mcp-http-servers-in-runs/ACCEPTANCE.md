# 41 — acceptance (planned; the base-failure table and the plants are filled in at implementation)

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — a URL server's tools reach a run, over its command when dual, restarted on a changed endpoint, bound like a stdio server's

```bash
pass shards/tools ./mcp TestExecutorServesAStreamableHttpServer TestDualTransportServerRunsOverItsCommand TestAChangedEndpointRestartsAUrlServer TestWithCapabilitiesAcceptsAUrlServer && echo "AC1 MET"
```

## AC2 — the URL's secret stays out of sight; identity ignores the query; a dead server recovers

```bash
pass shards/tools ./mcp TestARotatedKeyKeepsTheToolsIdentity TestAUrlSecretNeverReachesALogOrAnError TestADeadUrlServerRedialsOnTheNextCall && echo "AC2 MET"
```

## AC3 — the product: a URL server added through the API, called from a research run

```bash
(cd daemon && CGO_ENABLED=1 GOWORK=off ZBOT_CONFORMANCE_TARGET=product ZBOT_CONFORMANCE=1 go test -count=1 ./apiconformance/ -run 'TestScenarios/research.mcp-url-server') && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac41-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`42ebb3e`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `tools = [] (the URL server did not start)` (and `the first endpoint's tool is missing: []`; a call on the nil tool panicked) | 1 |
| AC2 | the identity and secret tests failed on the nil tool the base offers; with a tool in hand they fail as the plants below show | 1 |
| AC3 | `research.mcp-url-server: the run was not offered the URL server's tool: ""` | 1 |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 41.2 the roster keeps a URL server | the base's filter (`spec.Command == ""` skipped) | `tools = [] (the URL server did not start)` |
| 41.2 a URL server is dialled over streamable HTTP | no transport for a URL | `tools = [] (the URL server did not start)` |
| 41.2 a dual-transport server runs over its command | the URL dialled first | `tools = 1, want the command's 2` |
| 41.3 the identity ignores the query | the full URL in the digest | `a rotated key changed the tools' identity` |
| 41.3 a URL secret never reaches a log or an error | the scrub returning the original text | `the start-failure log carries the query: …` |
| 41.3 a URL server's tools bind | `WithCapabilities` requiring a command | `a URL server's tool did not bind: MCP source server is unavailable or changed` |
| 41.4 the product offers a URL server to a run | the base's filter, in the product | `research.mcp-url-server: the run was not offered the URL server's tool: ""` |

Each restored byte-identical; every package green after.

## On the owner's home (after the merge)

A research run asks for `karta mcp tools tavily-search` and one `karta mcp call tavily-search TOOL --json {…}`: the listing names the server's tools, the call returns a result, and `/tmp/karta-alpha-run13.log` holds no `tavilyApiKey`.
