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
pass shards/engine ./intent TestWrapperRendersMCPServers TestWrapperReadsMCPServersOnlyForTheSection && pass daemon ./boot TestMCPServerLines && pass daemon ./server TestMcpUpdateKeepsTheDescription && echo "AC3 MET"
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
| 36.3 the tools summarise a server without a description | the roster never read | `… {Name:files Purpose:no tools listed for this run}` |
| 36.4 an API update keeps the description | `keepMCPDescription` bypassed | `after the toggle: the manifest lost its description: <nil> command: brave-mcp` |
| 36.2 the roster is read only for the section | the input's supplier eager | `the roster seam was read 1 time(s) for a kind without the section` |
| 36.3 a description is one line | the fold kept | `a folded description: "Web search\n  through Brave"` |
| 36.4 the replace keeps the description | its `keepMCPDescription` call removed | `after the edit-as-JSON replace: the manifest lost its description: <nil> command: brave-mcp` |

Each restored byte-identical (`cmp`); every package green after. The per-package lines come from the guards run one package at a time (AC1–AC3 chain `pass` calls with `&&`). The wiring itself (`MCPServers` on the wrapper in `intentRecipe`, `caps` in `intentDeps`) is one line each, verified by reading — no test drives the recipe.

## Review round 1 (`zbot-reviewer`, read-only over 5af7f82)

No P0; 1 P1, 5 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 an API update dropped the operator's `description:` — the opposite of D4 and the delta: `mcpInput` cannot carry it, so every `PATCH /api/mcps/{name}` (Settings' toggle and edit, a rename) and an edit-as-JSON replace re-rendered the manifest without it | `keepMCPDescription`: the server keeps the manifest's current line through an update whose body has none | `TestMcpUpdateKeepsTheDescription` — failed before the fix with the plant's line |
| P2 the contract gap itself (`Mcp`/`McpCreate`/`McpUpdate` have no `description`) | kept as a scoped state, D4 names the follow-up | — |
| P2 `promptInputs` evaluated the roster seam eagerly; `Provider.Tools()` is a reconcile (a dead server past its backoff dials for up to 10 s) | the input's supplier is lazy — read only when the kind lists the section | `TestWrapperReadsMCPServersOnlyForTheSection` — plant: `the roster seam was read 1 time(s)…` |
| P2 the first line promised more than a run may get; "not listed yet" read as "will be" for a dead server | "the tools a run may use are reached through…"; `no tools listed for this run` | `TestMCPBody`, `TestMCPServerLines` |
| P2 a multi-line `description:` broke the one-line row | the purpose is collapsed to one line | `TestMCPServerLines` — plant: `a folded description: …` |
| P2 records: "twelve plants" for eleven rows; stale comments (the wrapper's two lists, the retired `Capability.Prompt` text, the temp prefix) | fourteen rows; the comments say the current thing | — |

## Review round 2 (`zbot-reviewer`, read-only over 4047ca7 — closing)

No P0; 1 P1, 3 P2 — all fixed:

| Finding | Fix | Test |
|---|---|---|
| P1 the normative delta and the proposal still said the retired `tools not listed yet` | both say `no tools listed for this run` | — |
| P2 the `MCPBody` fallback and a boot comment kept the old wording | both updated | — |
| P2 the second `keepMCPDescription` call site (the edit-as-JSON replace) had no test; the rename checked only the snapshot | the test drives the replace and reads the renamed file | `TestMcpUpdateKeepsTheDescription` — plant: the replace's call removed → `after the edit-as-JSON replace: the manifest lost its description` |
| P2 records: "six package documents" (seven); D4 did not name the mapper; D2's "like every input's" | all three | — |

## Review round 3 (`zbot-reviewer`, read-only over 90d0471 — closing)

No P0, no P1, 3 P2 (records and a test comment) — fixed: `tasks.md` counts eight package documents; the replace step's pasted entry now carries a `description` of its own, so it proves the drop-then-keep the comment describes; two phrasings name both update paths exactly.
