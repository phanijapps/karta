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

## AC1 — a URL server's tools reach a run, over its command when dual, restarted on a changed endpoint

```bash
pass shards/tools ./mcp TestExecutorServesAStreamableHttpServer TestDualTransportServerRunsOverItsCommand TestAChangedEndpointRestartsAUrlServer && echo "AC1 MET"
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

## On the owner's home (after the merge)

A research run asks for `karta mcp tools tavily-search` and one `karta mcp call tavily-search TOOL --json {…}`: the listing names the server's tools, the call returns a result, and `/tmp/karta-alpha-run13.log` holds no `tavilyApiKey`.
