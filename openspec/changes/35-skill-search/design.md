# 35 — design

## D1 — Presence per field × a smoothed IDF (BM25's IDF, binary TF), stdlib only
`registry.Search(entries, query)`: terms are lowercase runs of letters/digits (Unicode letters kept; a CJK run is one term — no segmentation, a follow-up); a term's PRESENCE in a field counts with its weight (name 3, description 2, meaning 1, usecases 1) — once however often it repeats, so a name match outranks a use-case list that repeats the word; IDF over the offered documents (a term in any field) with the +0.5 smoothing, positive even for a term every document has; the offered set excludes person-only and shadowed skills. Stable sort — equal scores keep index order (the user's alphabetical, the ward's after). No vector lane: the semantic fields give the meaning match until embeddings join.

A run's rows overlay the index's semantic fields (`CarrySemantic` over the fresh scan), so search ranks by what 35b wrote.

## D2 — One rows function for the prompt, one for lists

`ListRows` (the introduction + every offered row) serves `karta skill list` and the ward packet; `PlainRows` the search results. (Round 1: the cap had leaked into the lists by editing `Rows` in place.)
`Rows` (the prompt section): the ward's rows lead, the user's follow, at most `RowsMax` (16), then `… and N more: karta skill search "…" lists them.` `PlainRows` is the rows alone (the search results, and what `ListRows` builds on): a list is a list.

## D3 — The verb
`skill search QUERY` → `skill_search`, positional one argument (a quoted phrase is one argument), in every run's inventory beside `skill list` when the composition root supplies the session's skills. The top eight; a longer result ends with `… and N more matched: `karta skill list` lists them all.`; a miss names `karta skill list`.

## D4 — The semantic fields survive a rescan
`registry.CarrySemantic(prev, next)` copies them where source, location and content hash all match — the shadowed entries too; the boot index reads the previous file first (a broken one is said once, not dropped in silence). A changed skill starts empty — 35b's writer regenerates it.
