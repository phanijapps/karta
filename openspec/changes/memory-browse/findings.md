# Findings — memory-browse

## G1 — adversarial review of the plan (zbot-reviewer on gpt-6.2-sol, read-only, 2026-11-30)

Verdict "revise before apply": 8 P1 / 2 P2 — all taken; the plan got
smaller and more honest.

| # | Sev | Finding | Disposition |
|---|---|---|---|
| 1 | P1 | Neither advertised cursor works: recall and entity search have no cursors and truncate silently | **Taken**: top-N with the refine prompt stated in the UI; no cursor, no "More" (D-MB7) |
| 2 | P1 | History by `ids:[id]` selects one row; the chain is not followed | **Taken**: `BrowseHistory` walks `supersedes`/`superseded_by` both ways, bound 20, `truncated`; tests from either revision and an unknown id |
| 3 | P1 | The resource-index exclusion was planned for recall only; history and dossier records leak it | **Taken**: the exclusion applies to every record-bearing response; a reserved anchor is 404; tested per endpoint |
| 4 | P1 | "Like every other read" was false: GETs carry no bearer, and `:port` (every interface) is detected as loopback | **Taken**: the four routes are loopback-only (403 `loopback_only` on an exposed bind; D-MB8); the detector learns the empty host (a one-line fix with a test) |
| 5 | P1 | "Reuse the schemas" and "typed errors" were not implementable: no wire DTOs exist; generated binding failures are plain-text 400s | **Taken**: the wire schemas are DEFINED (task 0.1); `Routes()` gets an `ErrorHandlerFunc` writing the `Error` envelope for every route (D-MB11); `q` trimmed non-blank ≤ 512; `Cache-Control: no-store`; log hygiene as a scenario |
| 6 | P1 | Entity discovery and dossier semantics: `q` is a prefix; `Type` coarse vs `OntologyType` expanding; `About` returns a subject dossier on a miss | **Taken**: browse-all + the explicit root filter (`other`) + the precise filter (D-MB9); 404 on a nil or non-matching anchor; depth 1–3 default 1; bounded active records |
| 7 | P1 | The UI promised states and provenance navigation it cannot derive (empty db vs no match; health has no counts; no Timeline deep-link; Settings opens on Appearance) | **Taken**: one honest no-match state; unreachable vs HTTP error; health off/unknown; the app-owned "Open session" callback only when the session is resolvable; session-filtered browsing and Timeline jumps deferred (proposal states it) |
| 8 | P1 | The Work tab can prove "returned", not "used"; mixed turns; raw output | **Taken**: "Memories returned by recall" per call (matched by id, validated, raw/error fallback); parity claimed for the same args/limit/embedding mode only |
| 9 | P2 | Cancellation, focus and rail acceptance need concrete tests; abort reads as "unreachable"; SVG accessibility | **Taken**: abort-as-silent in `callOperation` + latest-response guards (tested with `page.clock`); rail `aria-current`, drawer, APG `aria-controls` tests; SVG `aria-hidden` with tokenized colours and a persistent status line; the list is the keyboard surface |
| 10 | P2 | The conformance fixture has no memory seed; a server-package parity test would import alaya | **Taken**: `zbotd --seed-memory <file>` (composition-side) + a deterministic seed file in the fixture; HTTP mapping with a fake reader; tool parity tests in alaya; the verification tasks named |

## G1b — confirmation of the revised plan (zbot-reviewer on gpt-6.2-sol, read-only, 2026-11-30)

Verdict "revise": 2 P1 / 4 P2 — all folded before the contract work:

| # | Sev | Finding | Disposition |
|---|---|---|---|
| 1 | P1 | Binding errors and the browse policy were in one task without precedence: the generated wrapper binds before any handler, so a malformed request on an exposed bind would get 400 instead of the promised 403 and miss `no-store` | **Taken**: `guardBrowse`, an outer middleware for the four route prefixes, runs before the generated wrapper; tested on both binds |
| 2 | P1 | The dossier `limit` was described as records-only; `About` applies it to records AND the neighbourhood | **Taken**: documented and tested as one shared cap |
| 3 | P2 | No real LAN recovery path stated | **Taken**: rebind/restart on loopback and open the UI locally; the CLI/TUI keep working but do not browse memory; bearer-backed LAN reads are deferred, not an override |
| 4 | P2 | The global typed-400 change affects older routes (marketplace search binds a required param without a declared 400) | **Taken**: every operation that binds a parameter declares 400 (CONTRACT_CHANGE) and a legacy regression test pins the JSON body |
| 5 | P2 | The seed was "config points at it" while the interface is a flag and the fixture launches with `-home` only | **Taken**: the conformance Driver passes `--seed-memory` and the helper refuses a home that already has an alaya database |
| 6 | P2 | The outcome parser had two owners | **Taken**: `chat-stream` owns `parseRecallOutcome`; the Memory feature has no copy |
