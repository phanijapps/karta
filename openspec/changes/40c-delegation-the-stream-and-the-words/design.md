# 40c — design

## D1 — Transport before presentation
`parent_id` was in the contract and on the domain event; the two SSE mappers and the serializer simply did not carry it. Filling them is the whole change on the server — the UI's transcript-based nesting does not need it yet, but a client that builds its tree from the stream can, live and replayed alike (web-replay-parity).

## D2 — The id first, the name second
A child's rows carry their execution id; the seam's `delegate_run` answers with that id. Binding by id is exact and order-independent; the agent-name match stays only for rows without it (the retired engines' records). The legacy adjacency rule — "an unattributed row after an open delegation is its child" — now requires the row to carry NO attribution at all: the one engine's root rows carry their execution id and are the root's own work.

**Alternatives.** Nesting from the stream's `parent_id` in the UI — the chat stream is built from transcript rows, not frames; a later change may do it. Dropping the agent-name match — legacy transcripts would lose their nesting.

## D3 — A seed upgrade with its own marker
The persona files have been re-seeded before, each behind a marker and only when byte-identical to the earlier shipped body (`persona_v1` for v2). The role's third version follows the pattern exactly: the v2 body is embedded as the reference (`persona_v2/role.md`), the upgrade runs after the v2 pass (a home two versions behind ends at v3), and a fresh install writes the marker so no later boot re-seeds over an edit or a deletion. The pass runs on both paths (a marked home and one without the persona markers — a config tree copied without its dotfiles still upgrades), the marker is written only once the file was read (an unreadable one is retried on the next boot), and a pre-v2 home already holds the current role from the v2 pass, which writes the current seeds. The owner's own `role.md` is edited, so it is not touched — the engine's standing note (40a) already tells a run it may delegate.
