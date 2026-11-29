# Tasks: memory-browse

## 0. Contract first

- [ ] 0.1 `contracts/openapi.yaml` 0.4.0 → 0.5.0: `GET /api/memory/records` (query params `q`, `kinds`, `tags`, `subject`, `entity_id`, `since`, `until`, `limit`, `cursor`; response `Page[RecallHit]`), `GET /api/memory/records/{id}/history` (`Page[MemoryRecord]`), `GET /api/knowledge/entities` (`q`, `type`, `limit`, `cursor`; `Page[Entity]`), `GET /api/knowledge/entities/{id}` (`depth`, `limit`; `Dossier`); 400 `invalid_input`, 404, 503 `unavailable` documented; schemas reused. `CONTRACT_CHANGE=1 task codegen` — zero drift; the diff recorded in findings.md.
- [ ] 0.2 `contracts/conformance-scenarios.json`: `memory.search` (a query against the fixture's seeded memory, filters, a 400 on a bad kind) and `knowledge.entities` (search by prefix, a type filter, the dossier + 404); the Go driver scenarios in `internal/apiconformance`; the Playwright tags on the web tests.

## 1. Backend

- [ ] 1.1 `backend/alaya`: `BrowseRecall(ctx, req)` — the exported read the UI uses: the tool path's recall minus the resource-index kinds (one shared drop); `AGENTS.md` updated.
- [ ] 1.2 `backend/internal/server/memory_handlers.go` over the narrow `AlayaReader` interface (Recall, History, FindEntities, About) injected from `cmd/zbotd`; strict query parsing (named-field 400s); nil reader → 503; `memory_test.go` through `Routes` (ranking parity with `memory_recall`, filters, the resource drop, history order, entity type expansion, the dossier + 404, the 400s, the 503).
- [ ] 1.3 Both conformance scenarios green on the Go driver (`ZBOT_CONFORMANCE=1`), with the fixture seeding a few records/entities through the agent tools.

## 2. Frontend — the Memory view

- [ ] 2.1 `features/memory/memory-rules.ts`: pure derivations — filters → query params, hit → card model (kind label, confidence band, provenance label), the radial layout (positions from ids + count, stable), the keyboard model (next/previous/back/open) — unit-tested (`pnpm test:unit`).
- [ ] 2.2 `features/memory/{Memory,SearchPane,RecordCard,GraphPane,Neighbourhood}.svelte`: the two panes, the cards (provenance, history expander, entity chips → Graph), the depth-1 SVG neighbourhood with its list alternative and breadcrumb, the states table from design.md, "as of" + refresh, debounced search with request cancellation (a `signal` option on the shared client's `callOperation`), cursor paging; semantic tokens only.
- [ ] 2.3 `app/App.svelte` view `'memory'` + the sidebar `Memory` row (`app/Sidebar.svelte`) with rail mode, accessible name and tooltip; back to the conversation on a session pick.
- [ ] 2.4 `features/chat-stream`: `parseRecallOutcome` in `steps.ts` + `RecallOutcome.svelte` in `WorkSteps.svelte` — the records a `memory_recall` returned (content, score, lanes), "no memories matched".
- [ ] 2.5 `frontend/AGENTS.md`: the `memory` feature folder and the rule "the view is read-only".
- [ ] 2.6 Playwright: `tests/memory-browse.spec.ts` (the two scenarios with the API stubbed: search → cards with provenance, history expander, entity chip → Graph centred, a neighbour re-centre, keyboard-only traversal, empty/no-match/daemon-down states, semantic-recall-off notice) + axe; `tests/work-recall.spec.ts` (a recall step renders its records).

## 3. Docs

- [ ] 3.1 `docs/product/product-context.md` (the Memory view under Current Frontend Preview / Core Concepts); `docs/development/cli.md` (the browse endpoints); `docs/architecture/memory-graph-ladybugdb.md` (the read surface).

## 4. Verification

- [ ] 4.1 `task lint:backend`, `CONTRACT_CHANGE=1 task gates:backend`, `go test -race ./...`, `pnpm check`, the budget under 32 s warm.
- [ ] 4.2 `CONTRACT_CHANGE=1 task verify` green (stack stopped, restarted after).

## 5. Review and hardening

- [ ] 5.1 G1 (plan): the zbot-reviewer subagent (read-only; gpt-6.2-sol as the second mind) over proposal/design/specs/tasks — every P0/P1 folded into the plan before 0.1.
- [ ] 5.2 G2 (DoD): the zbot-reviewer subagent over the change scope (code, tests, docs, the five constitution boundaries) — every P0/P1 fixed; P2s fixed or recorded in findings.md.
- [ ] 5.3 Re-run `CONTRACT_CHANGE=1 task verify` green after the fixes; `signoff.md` written; archive.
