# 35b — the skill index's semantic fields

## Why
35's search ranks a skill by what it is FOR — `semantic_meaning` and `usecases` — and nothing fills them: the index carries empty fields, so search falls back to name + description. The owner's rule: the cheapest configured model writes them, once per skill version.

## What
- `registry.SemanticWriter`: at boot, in the background, and again whenever a run's rows name a skill it has not seen — for every indexed skill whose meaning is empty (new, or edited since: 35's carry dropped the old fields) the model reads the SKILL.md (its first 4 KiB) and answers one JSON object; the entry is updated and the index rewritten after each answer. One skill at a time, 60 s per answer, never on a request's path.
- The model: `skills.semantic_model: provider/model` when it names a configured model (a routed id may carry a slash); else the cheapest configured one — a local-tier model is free (the smallest window among them), else the lowest input price the model-metadata snapshot publishes. Nothing qualifies: one line at boot naming the key, and no writer — until a run's rows find one that does.
- A refusal, a timeout or an unusable answer leaves the fields empty and is named once; that skill version is not asked again until the next daemon start.
- Later: a vector lane in `Search` when an embedding producer is on.

## Depends on
35-skill-search (the carry, the fields, the run-time reader).
