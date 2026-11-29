# Design: memory-browse

## Context

Reads that already exist and are tested on `alaya.System`: `Recall`
(hybrid, lane attribution, resource-index kinds dropped for agents by the
tool), `History` (the revision chain), `FindEntities` (typed search with
descendant expansion), `About` (the dossier). The contract has none of
them. The shell's main area switches between `chat`, `schedules` and
`wards` (`app/App.svelte`); the right panel has Work and Context tabs;
the Work tab renders tool outcomes as raw JSON (`WorkSteps.svelte`,
`steps.ts` derives steps from the transcript). The agent's `memory_recall`
outcome IS the page of hits, marshalled as JSON — the UI can read it.

## The UI plan (first-class)

### Where it lives

- A **main-navigation destination**: a `Memory` row in the sidebar beside
  `Wards` (`app/App.svelte` view `'memory'`, `app/Sidebar.svelte` row with
  `aria-label`/tooltip, rail-mode icon). Opening it replaces the main area
  like Wards does; picking a session returns to the conversation; the
  panel layout preference is untouched.
- A new FSD feature **`features/memory/`** (imports `shared/api` and
  `shared/ui` only; never another feature): `Memory.svelte` (the view),
  `SearchPane.svelte`, `RecordCard.svelte`, `GraphPane.svelte`,
  `Neighbourhood.svelte` (the SVG drawing), `memory-rules.ts` (pure
  derivations: filters → query params, chips, the radial layout, the
  keyboard model — unit-tested with `node --test` like `rail-peek-rules`).
- In `features/chat-stream/`: `RecallOutcome.svelte` + a derivation in
  `steps.ts` (`parseRecallOutcome(output)`), used by `WorkSteps.svelte`.

### The view's shape

```
┌ Memory ─────────────────────────────────────────── as of 14:02 ⟳ ─┐
│ [ Search ] [ Graph ]                         (semantic recall: on) │
│ ┌ query ………………………………………… [kinds ▾][tags ▾][subject][entity][when] ┐│
│ │ ● preference 0.9  user.tooling            distilled · sess_3f ↗   ││
│ │ "Prefers concise answers with code examples"   confirmed 4×        ││
│ │   entities: pnpm · tags: user.communication   ▸ history (2)       ││
│ │ ● fact 0.82 …                                                      ││
│ └ more ─────────────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────────┘
Graph pane:  breadcrumb ‹ Neovim · editor ›     ← back   neighbours 7
            [ SVG: anchor centre, neighbours on a ring, labelled edges ]
            records referencing Neovim (3) …
```

- **Search pane**: one query box; filter chips (kinds multi-select, tags,
  subject, entity picker, time range); result cards: kind + confidence
  bar, content, tags, status chip (`superseded` shown muted with a link to
  its correction), provenance badge (**agent** <name> · **distilled**
  from <session link> · <date>), "confirmed N×", linked entity chips
  (click → Graph pane centred on it); an expander for **history** (the
  revision chain, oldest first) and "more" by cursor.
- **Graph pane**: centred on an entity: header (name, type root +
  precise type, aliases, mention count), the **depth-1 neighbourhood**
  drawn as an SVG radial layout — anchor at the centre, neighbours on a
  ring sorted by name, edges labelled with the verb and weighted by
  confidence (opacity), arrow direction from → to — plus the **records
  referencing it** below. A breadcrumb of visited entities, "back"
  (history), a neighbour list (the accessible alternative and the keyboard
  surface). Neighbours ≤ 24 (`depth=1`, `limit=24`); "open" re-centres.
- **Work tab (chat)**: a `memory_recall` step's outcome renders as a
  compact list of the records it returned — content, score, lane chips
  (`keyword`/`vector`/`graph`) — "no memories matched" when empty; the raw
  JSON stays available in the folded detail. Pure derivation from the
  transcript (`steps.ts`), no backend.

### States (explicit, never fixtures)

| State | Looks like |
|---|---|
| loading | skeleton rows; the "as of" stamp says "loading…" |
| empty (no records) | "No memories yet. Alaya learns from finished sessions — distillation runs in the background." + link to Settings → Advanced → Distillation |
| empty (no match) | "No memories match '…'" with the active filters listed; "clear filters" |
| daemon unreachable | "daemon unreachable — the Memory view needs the daemon" + the transport's message; "retry" |
| semantic recall off | a quiet notice from `/healthz` (`memory.embeddings.reason`: `cold_cache`, `init_failed`, `no_model`) — results are keyword/graph only; hits never carry `vector` |
| refetch failed | last data kept; an inline error with the daemon's message |

### Keyboard and screen reader

- The Search/Graph tabs follow the **APG tabs** pattern (as the right
  panel does: roving tabindex, ←/→ wrap, Home/End, activation follows
  focus).
- The neighbourhood has a **list alternative** (`role="list"`, one
  `role="listitem"` per neighbour with "Name — verb — direction"); the SVG
  is `aria-hidden` and mirrors it. In the list: ↑/↓ move, Enter opens
  (re-centres, focus moves to the new header), Backspace/Alt+← goes back
  in the breadcrumb; the header's `aria-live="polite"` announces
  "Centred on Neovim, editor, 7 neighbours".
- Every colour is a semantic token (`--ds-color-*`); kind chips map to
  roles, never literals (`no-literal-colours` test). Focus visible on every
  control; targets ≥ 24 px; Playwright runs axe on the view in each theme
  scheme it already covers.

### Performance

- Debounced search (200 ms); a new query **cancels** the previous request
  (AbortController through the shared client's `callOperation` — a
  `signal` option added there); `limit` 20, cursor paging.
- The query embedding is computed server-side by the existing producer
  (the same path the agent tool uses); the UI never embeds.
- The SVG layout is computed in `memory-rules.ts` (pure, unit-tested) and
  re-computed only when the centre changes; edges/nodes keyed by id.

### What the UI never does

Writes. No edit/delete/decide affordance for records or entities; the
registry's decisions stay on the Knowledge types card (the operator's
delete path is a separate decision). No live push: refresh on open and on
request, with the "as of" stamp (an `alaya` SSE topic is a follow-up).

## The contract (0.4.0 → 0.5.0, CONTRACT_CHANGE)

| Endpoint | Over | Notes |
|---|---|---|
| `GET /api/memory/records` | `alaya.Recall` | `q` required (non-blank, ≤ 512 chars); `kinds` CSV of the enum; `tags` CSV; `subject`; `entity_id`; `since`/`until` RFC3339; `limit` 1–100 (default 10); `cursor` → page of `RecallHit` |
| `GET /api/memory/records/{id}/history` | `alaya.History` (`ids=[id]`, superseded included) | page of `MemoryRecord`, oldest first |
| `GET /api/knowledge/entities` | `alaya.FindEntities` | `q` (prefix), `type` (root or precise key; descendants expand), `limit` 1–100, `cursor` → page of `Entity` |
| `GET /api/knowledge/entities/{id}?depth=1&limit=24` | `alaya.About` | `Dossier`; unknown id → 404 |

- The cursor is the existing opaque envelope (`next_cursor`); the page
  schema is reused. Errors are the existing `Error` envelope with the
  existing codes (`invalid_input`, `unavailable`, `not_found`).
- Resource-index kinds are dropped by an **exported** `alaya` read
  (`BrowseRecall`) shared with the tool — the UI sees what the agent sees.
- Generated into both clients; the conformance manifest gains
  `memory.search` and `knowledge.entities` (Go driver scenario + the
  Playwright tag `@scenario:` on the web tests).

## Server

`internal/server/memory_handlers.go` over a narrow interface injected in
`cmd/zbotd` (the pattern the knowledge types surface uses):

```go
type AlayaReader interface {
    Recall(ctx, req domain.RecallRequest) (domain.Page[domain.RecallHit], error) // resource kinds dropped
    History(ctx, req domain.HistoryRequest) (domain.Page[domain.MemoryRecord], error)
    FindEntities(ctx, req domain.EntitySearchRequest) (domain.Page[domain.Entity], error)
    About(ctx, req domain.ExploreRequest) (domain.Dossier, error)
}
```

`alaya.System` satisfies it through a small adapter (`BrowseRecall` is
the exported read the tool path already uses minus the resource kinds; a
UI recall passes an empty host context — reads stamp no provenance and
need no embedding from the host). Nil reader → 503 like the knowledge
surface. Query parsing is
strict: an unknown kind, a bad timestamp or an over-limit value is a 400
`invalid_input` naming the field.

## Decisions

- **D-MB1 Read-only.** The browse surface issues GETs only; no mutation
  affordance. Agents never delete; the operator's delete path is a
  separate decision.
- **D-MB2 The search box is the agent's recall.** Same pipeline, same
  ranking, same resource-kind drop — the operator sees what a run would
  see, including the lanes that found each hit.
- **D-MB3 Provenance is the trust surface.** Every card shows who learned
  it, from which session, when, and how often it was confirmed; the
  revision chain is one expander away.
- **D-MB4 The graph is depth 1 and drawn by us.** ≤ 24 neighbours, a radial
  layout in pure TS + SVG, a list alternative for accessibility — no graph
  library, no layout physics in this slice; traversal is slice 3.
- **D-MB5 "Memories used this turn" comes from the transcript.** The Work
  tab parses the `memory_recall` outcome it already has; nothing new is
  stored.
- **D-MB6 No live push.** Refresh on open and on request with an "as of"
  stamp; an Alaya SSE topic is a recorded follow-up.
- **D-MB7 The contract carries every endpoint the view uses**, before the
  handlers; both clients are regenerated; conformance covers both clients.
- **D-MB8 The UI's recall is not an agent's.** Reads stamp nothing and
  take no agent provenance; no new `MemorySource` value is added (the
  enum stays `agent | distiller`).

## Risks and their answers

- **A wrong memory is now visible** — good: that is the point; the
  correction path stays with the agent tools (`memory_revise`) and the
  operator's read of it is the review loop. An operator delete/edit is a
  separate change with its own safety review.
- **Large graphs** — depth 1, ≤ 24 neighbours, cursor paging, aborted
  stale requests.
- **The budget** — handlers are glue over tested reads; the Playwright
  suite gains one spec; the Go conformance scenario is one GET round-trip.
