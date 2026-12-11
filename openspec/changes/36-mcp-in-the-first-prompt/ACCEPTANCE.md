# 36 — acceptance

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

## AC1 — the section and the description

```bash
pass shards/engine ./sysprompt TestMCPBody && pass shards/engine ./registry TestMCPDescriptionLoadsAndSurvivesAWrite && echo "AC1 MET"
```

## AC2 — the kind and its carry

```bash
pass shards/engine ./config TestKindsGainTheMCPSection TestPromptKindsSeed TestKindsMigrateToOneEngine && echo "AC2 MET"
```

## AC3 — the goal prompt and the lines

```bash
pass shards/engine ./intent TestWrapperRendersMCPServers && pass daemon ./boot TestMCPServerLines && echo "AC3 MET"
```

## AC4 — the oracle

```bash
grep -q 'VERIFY_EXIT=0' /tmp/ac36-verify.log && echo "AC4 MET"
```

## Each one FAILED on `alpha-hand` first (`b5b9ec5`)

| AC | Before | Exit |
|---|---|---|
| AC1 | `undefined: MCPBody`; `spec.Description undefined` | 1 |
| AC2 | `undefined: migrateMCPSection` / `mcpSectionLines` | 1 |
| AC3 | `undefined: sysprompt.MCPServer`; boot `unknown field Description in struct literal of type registry.MCPSpec` | 1 |
| AC4 | (the oracle — measured after) | — |

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 36.2 no servers, no body | the empty guard off | `no servers, no body: "MCP servers this home configured…"` |
| 36.2 the verbs are named | the last line removed | `lines = [...4 lines...]` |
| 36.3 the description loads | not copied from the file | `description not loaded` |
| 36.3 the rewrite keeps the description | `marshalMCP` without it | `the rewrite dropped the description` |
| 36.2 the shipped tail gains the line | the carry disabled | `the previous default did not gain the line` |
| 36.2 only the shipped tail is carried | the tail comparison disabled | `owner: written:` |
| 36.2 a file naming the key is never written | the `mcp` check removed | `with-key: written:` |
| 36.2 the goal prompt carries the servers | the `mcp` input not supplied | `listed: prompt lacks "- brave-mcp — Web search"` |
| 36.3 a disabled server is not listed | the disabled filter off | `lines = [… {Name:off …}]` |
| 36.3 the description is the purpose | the description ignored | `the description is the purpose: {… Purpose:1 tool: web_search}` |
| 36.3 the tools summarise a server without a description | the roster never read | `… {Name:files Purpose:tools not listed yet}` |

Each restored byte-identical (`cmp`); every package green after. The per-package lines come from the guards run one package at a time (AC1–AC3 chain `pass` calls with `&&`). The wiring itself (`MCPServers` on the wrapper in `intentRecipe`, `caps` in `intentDeps`) is one line each, verified by reading — no test drives the recipe.
