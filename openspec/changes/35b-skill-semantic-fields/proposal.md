# 35b — the skill index's semantic fields

## Why
35's search ranks by meaning over two fields the index does not fill yet: `semantic_meaning` and `usecases`. The owner's rule: the cheapest configured model writes them, once per skill version (cached by content hash); offline they stay empty and search falls back to name + description.

## What
- A background pass after boot (and on the registry's change signal, never mid-request): for every indexed skill whose `semantic_meaning` is empty — new, or edited since (the hash changed; 35's carry dropped the old fields) — the cheapest configured model reads the SKILL.md and answers one JSON object: `{"semantic_meaning": "…", "usecases": ["…"]}`; the entry is updated and the index rewritten.
- "Cheapest configured": by published cost over the configured providers' models (the models.dev snapshot's input price; a local provider is free), else `skills.semantic_model: provider/model` when set, else no writer.
- Bounded: one skill at a time, a per-skill timeout, a capped prompt (the frontmatter and the first lines of the body); a refusal or a malformed answer leaves the fields empty and is logged once.
- Later: a vector lane in `Search` when an embedding producer is on.

## Depends on
35-skill-search (the carry, the fields).
