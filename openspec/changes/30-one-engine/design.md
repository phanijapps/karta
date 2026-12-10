# 30 — design

## D1 — Delete, do not gate
The eino engine is removed with everything only it reached. Code that becomes dead is deleted, not allowlisted: the hygiene ratchet's deadcode row returns to zero with no floor — its positive controls are that the roots resolve (`zbot/engine/einohand` among them) and that the tool still reports a known dead function from a scratch module in the shape the row greps. What only tests keep alive (the synthesis service, the wrapper's analysis path, session state) is inventoried in ACCEPTANCE for the changes that retire it.

## D2 — The seam stays
`boot.go`, `mount.go`, `researchpath.go`, `intentwiring.go` still speak `domain.AgentEngine` and the kit; `engine_einohand.go` is the one place the concrete type is named. The engine-contract suite (`shards/engine/seams`) stays with the engine's tests.

## D3 — Retired config keys are parsed and ignored
`engine:` and `engine_loop:` keep their struct fields (`omitempty`, never read) so a strict decoder still loads the homes that carry them; `Default()` writes neither; boot logs one notice when they are present. No value is validated.

## D4 — The analyst is off, not gone
`analystFor` returns the one switch (off, "no pre-run analyst: the model picks its own ward, plan and tools", the engine's default budget). The wrapper, the endpoints and the card stay for 38 to retire as a contract change.

## D5 — One conformance target
`ZBOT_CONFORMANCE_TARGET=product` builds the product and the `karta` client beside it; `product-hand` maps to it (old scripts keep working), and no scenario branches on the old name.

## D6 — Specs tell the truth
The `agent-engine` requirements that described the retired engine are REMOVED (delegation, the ADK spine, the nudge, in-run compaction and the reclaim pass, approved-source rereads, evidence review, synthesis retry); three requirements whose scenarios named delegated children or the summarizer are REMOVED and ADDED without them (the loop, analysis-free; the events; the over-budget preflight), per-step usage MODIFIED; `engine-delegation` is REMOVED whole; `config-plane` gains the retired-keys rule; they return, in new shape, with the work that brings the capabilities back.
