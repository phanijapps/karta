# 36 — design

## D1 — The system prompt, the verbs untouched
The research kind's `mcp: $mcp` section is a `$` input like the others: supplied by the wrapper per run, skipped when empty, included for agent-named runs (which get the `$` sections alone). The two verbs and `karta help mcp` are exactly as they were — the section only says they exist.

## D2 — One line per server
`- name — purpose`. The purpose is `description:` from the manifest when the operator wrote one (one line, whatever scalar the manifest used); else the tools the live roster offers under the typed prefix `mcp_<server>_` on the research plane — `N tools: a, b, c, …` (the first three, sorted); else `no tools listed for this run`. Disabled servers are not listed. Nothing is invented: a line never claims a tool the roster does not hold, and the first line says "the tools a run may use" — a ward allowlist or the local-only rule can leave a listed server's tools unoffered; `karta mcp tools SERVER` answers for the run. The roster read is the engine's own per-round call (a reconcile that backs off a dead server), taken only when the kind lists the section — this input's supplier is lazy.

## D3 — The carry is content-matched on the shipped tail
A home's `research.yaml` gains `- mcp: $mcp` once when its last four section lines are the shipped dynamic tail (`context`, `task_analysis`, `ward_step`, `skills`) and no `mcp` line exists anywhere in it. Comments and mode are kept; the write is crash-atomic. A file whose tail the owner changed is never written — the owner adds the line. It runs on a marked home too (nothing else is seeded there).

## D4 — `description:` lives in the manifest
`MCPSpec.Description` is a manifest key (`description:`), read by the strict loader and written by the daemon's own rewrites (an update renders the manifest from the spec). It is not in the contract yet: the Settings card cannot set it — the operator edits the file — and an update's body cannot carry it either; so the server keeps the manifest's current line through an update whose body has none (`keepMCPDescription`: a toggle, an edit, a rename, an edit-as-JSON replace). An empty description writes no key. An edit-as-JSON replace goes the same way: the paste mapper does not know the key (it warns `ignored unknown key` and drops it), so the manifest's current line is kept. Follow-up, not this change: `description` in `Mcp`/`McpCreate`/`McpUpdate` and in the paste mapper, then the Settings card shows and sets it.

## D5 — Quick Chat is unchanged
The chat plane offers MCP tools as native tool definitions (their schemas ride each request); 36 touches the goal plane's first prompt only. Replacing chat's native tools with the `karta` route is a behaviour change for another change.

## D6 — Out of scope, by the owner
Ward allowlists, results on disk, a semantic MCP index: future.
