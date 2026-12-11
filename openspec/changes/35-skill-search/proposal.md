# 35 — skill search

## Why
34 lists the session's skills in the first prompt — at most sixteen rows, the ward's first — and leaves the rest to a search. With more skills than that (or a skill whose name and description never say what it is for), the model needs a way to find one by meaning.

## What
- `karta skill search "query"`: a term's presence per field × a smoothed IDF over a skill's four text fields — the name (×3), the description (×2), `semantic_meaning` and `usecases` (×1 each; 35b fills the last two) — over the session's rows (the user's and the active ward's, in a ward or out of one); the top eight as rows (a longer result counts the rest), or "No skill matches …". A person-only or shadowed skill never matches. `karta help skill` lists both verbs; `karta help skill search` carries the schema.
- The first prompt's rows are capped at sixteen — the ward's skills lead, the user's follow — with a last line naming `karta skill search` for the rest; `karta skill list` and the ward packet list every offered skill (the cap is the first prompt's alone).
- The index carries the semantic fields across a rescan while source, location and content hash are unchanged (a skill edited since starts empty), so 35b's work is not lost at boot.

## Split out (35b — skill semantic fields)
The background writer that fills `semantic_meaning` and `usecases` with the cheapest configured model, once per skill version. A vector lane (when an embedding producer is on) is later.

## Depends on
34-skills-the-freehand-way.
