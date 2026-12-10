# 35 — design

## D1 — BM25, four weighted fields, stdlib only
`registry.Search(entries, query)`: terms are lowercase runs of letters/digits (Unicode letters kept); a field's terms count with its weight (name 3, description 2, meaning 1, usecases 1); IDF over the offered set with the +0.5 smoothing; the offered set excludes person-only and shadowed skills. Stable sort — equal scores keep index order (the user's alphabetical, the ward's after). No vector lane: the semantic fields give the meaning match until embeddings join.

## D2 — One rows function for the prompt, one for lists
`Rows` (the prompt section): the ward's rows lead, the user's follow, at most `RowsMax` (16), then `… and N more: karta skill search "…" lists them.` `PlainRows` (search results, the ward packet): the rows alone, uncapped — a list is a list.

## D3 — The verb
`skill search QUERY` → `skill_search`, positional one argument (a quoted phrase is one argument), in every run's inventory beside `skill list` when the composition root supplies the session's skills. The top eight; a miss names `karta skill list`.

## D4 — The semantic fields survive a rescan
`registry.CarrySemantic(prev, next)` copies them where source, location and content hash all match; the boot index reads the previous file first. A changed skill starts empty — 35b's writer regenerates it.
