# Findings — distill-relations

## Research (kept in the change)

`research-prior-art.md` (researcher on gpt-6.1-sol, 2026-11-30): the prior
art's lesson — GraphRAG's `text_unit_ids` and summed weights (corroboration,
not probability), Graphiti's episodic edges with validity (deferred here),
LlamaIndex/LangChain strict vs guided extraction (prompts do not enforce;
validate at preparation AND commit), Wikidata/ConceptNet/DBpedia (a shallow
single-parent registry as governance, symmetry as an operator flag, no
inferred inverses), the W3C n-ary pattern (a contribution ledger beside the
edge, not reified facts), calibration research (verbalized confidence is
overconfident; self-consistency is not independent evidence). Two repository
findings the design fixes: the `endpointID` store-wide bypass of the
declared-only rule, and the undeduplicated convergence on repeated connects.

## G1 — adversarial review of the plan (zbot-reviewer on gpt-6.2-sol, read-only, 2026-11-30)

Verdict "revise before apply": 10 P1 / 2 P2 — all taken; the plan got
smaller (symmetry deferred) and more exact.

| # | Sev | Finding | Disposition |
|---|---|---|---|
| 1 | P1 | Evidence indices could silently point at the wrong record: the parser caps observations at 20 and compacts invalid entries; an identical replay returns `Merged` with a nil op | **Taken**: citations are ORIGINAL slots preserved through parsing (capped/invalid = unusable); a slot maps to an active record id only for created/merged/ignored_duplicate outcomes of this batch; fixtures for a hole, index 20, a superseded citation, a no-op replay |
| 2 | P1 | The ledger key (basis + record ids) contradicted "one unit per edge per session"; `ConvergeConfidence` does not deduplicate | **Taken**: distilled units keyed by edge + session, agent units by edge + execution (none without one — no convergence); same-batch citations fold with the strongest basis; the identity check BEFORE convergence inside the transaction; the agent `confidence` argument ignored |
| 3 | P1 | Pending, retired and undeclared were not distinct at the gate; the overlay was discarded before verbs; a retired requested key could fall back; the correction got one untyped list | **Taken**: the kinded preflight; pending usable only with its matching proposal in the current extraction; retired refused by name; both drivers recheck the effective key after `b.Accepts` (D-R2a) |
| 4 | P1 | An id-membership allowlist cannot detect ambiguous aliases (`LIMIT 1`); the pending map indexed names only | **Taken**: the two-pass declaration resolver with a batch-local id/name/alias index and collision refusal; omitted ids subtracted under every spelling; resolved ids carried into the upserts |
| 5 | P1 | `Connect` created endpoints before the edge (a later failure orphans one); the event reported only the edge id | **Taken**: one transaction for endpoints + edge + contribution; the event's affected ids = edge + committed endpoint ids (none on failure); the tool result carries ids/names and the accepted choices |
| 6 | P1 | Symmetry would create a second edge beside a legacy reverse one; arrows render from stored orientation | **Taken (deferred)**: no symmetry in this slice — a follow-up with its own migration question |
| 7 | P1 | Required response fields lacked a total mapping (`unregistered`, legacy support, empty sessions) and the ledger list lacked a bound; `/api/knowledge/relationships` was not a browse prefix | **Taken**: `type_status` incl. `unregistered`; the basis mix incl. `unrecorded`; support = distinct non-empty sessions ∪ the creating provenance; contributions bounded (newest first, `truncated`), records hydrated with status (superseded = historical); the prefix added |
| 8 | P1 | The deltas kept contradictory requirements ("open vocabulary", "a relation proposal is refused") and the promotion scenario reused a retired key | **Taken**: "Type promotion by evidence" REMOVED + re-added with the full set under a new name; the relationship object says "a registry relation key"; promotion uses a NEW key (`hangs_out_with`); legacy labels stay retired (no manufactured proposals); a frequent-retired-verb fixture |
| 9 | P1 | The release gate could pass without testing an unsupported write; the real cases sat in `distiller`, outside the real-driver task | **Taken**: fixtures frozen BEFORE the prompt changes with hand-adjudicated expected edges and evidence ids, positive controls and malformed affirmative inputs; structural vs semantic; the transactional and replay cases (the same batch twice at the DRIVER level, below the marker) in `task test:alaya:ladybug` |
| 10 | P1 | The v6 DDL (a Boolean default, a secondary index) was unproven on the pinned driver; a MATCH-dependent create can silently no-op | **Taken**: DDL proven first; a derived string PK; the contribution write MATCHes the edge (an orphan impossible, detected by read-back); the index attempted with a named bounded fallback; the clone proof extended (precise types, zero contributions, no-op re-run, reopen twice) |
| 11 | P2 | The inspector's announcement and navigation ownership | **Taken**: `aria-pressed` chips; a SHORT persistent status element (not the whole inspector live); stale detail requests cancelled; the registry link via an app callback; a rapid-selection keyboard test |
| 12 | P2 | "Plan the shave" was not a budget plan | **Taken (D-R12)**: warm per-package timings before/after; the real-driver cases out of the budget; the fixture reused; summaries batched; the regression removed before G2 if the suite exceeds 32 s |
