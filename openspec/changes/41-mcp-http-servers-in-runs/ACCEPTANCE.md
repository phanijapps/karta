# 41 — acceptance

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

## AC2 — the URL's secret stays out of sight; identity ignores the query; a dead server recovers; a stalling one cannot hold a start

```bash
pass shards/tools ./mcp TestAServerWithNoTransportIsSkipped TestARotatedKeyKeepsTheToolsIdentity TestTheEndpointRedactor TestAUrlSecretNeverReachesALogOrAnError TestADeadUrlServerRedialsOnTheNextCall TestAStallingUrlServerDoesNotHoldTheStart && echo "AC2 MET"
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
| AC1 | `tools = [] (the URL server did not start)`; `the first endpoint's tool is missing: []`; a call on the nil tool the base offered panicked | 1 |
| AC2 | the identity, secret and dead-server tests failed on that nil tool; the transport-less test passes on the base (it pins a rule the base kept); the redactor and stalling tests name symbols the base lacks | 1 |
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

Round 1 (review) added four:

| Guard | Plant | What failed |
|---|---|---|
| 41.3 the re-dial's error carries no query | the scrub returning the original | `the query reached an error or the log: mcp web.echo: unavailable: connect: … Post "http://127.0.0.1:…` |
| 41.3 a short query value never rewrites the text | the length floor at 1 | `http://127.0.0.1:9/mcp/?v=1&tavilyApiKey=SECRET123: …` (the `1`s of the address replaced) |
| 41.3 a stdio server's error is never touched | the command check out | `a stdio server's error was rewritten: spawn "x": not found` |
| 41.3b a stalling endpoint cannot hold a start | the dial as first written (no bounds, the SDK's SSE and retries) | `a stalling endpoint held the start for 15.014s` |

Not planted, recorded: *a transport-less spec is skipped silently* (`TestAServerWithNoTransportIsSkipped`) — the base kept that rule, so no plant distinguishes it; and the SDK's standalone-SSE switch on its own, which the header timeout already bounds — the stalling plant removes the bounds together.

Each restored byte-identical; every package green after.

## On the owner's home (after the merge)

A research run asks for `karta mcp tools tavily-search` and one `karta mcp call tavily-search TOOL --json {…}`: the listing names the server's tools, the call returns a result, and `/tmp/karta-alpha-run13.log` holds no `tavilyApiKey`.
