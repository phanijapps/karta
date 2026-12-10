# 35 — skill search over the index

## Why
With more than a handful of skills the rows cannot all fit the first prompt; the model needs to find one by meaning.

## What
- `semantic_meaning` and `usecases` are written into the index in the background by the cheapest configured model, once per skill version (cached by content hash); offline they stay empty and search falls back to name + description.
- `karta skill search "query"` ranks skills (BM25 over the four fields now; a vector lane when an embedding producer is on) and prints the rows; `karta help skill` carries the schema.
- Index rebuilt at boot and on change (fsnotify), never mid-request.

## Depends on
34-skills-the-freehand-way.
