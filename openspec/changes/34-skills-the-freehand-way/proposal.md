# 34 — skills, the FreeHand way (F4)

## Why
The hand build has no skills (`skill` is a later verb; the research kind's `<skills>` is empty), so every run re-derives its method. FreeHand's answer saves context: the first prompt lists skills as one row each — `name: description (path)` — and nothing of a skill is in context until the model reads the file.

## What
- Roots: `~/.zbot/skills/**`, then a ward's `.agents/skills/**` (read when the session's ward is active, and listed in the packet on `ward use`/`ward create`). The bare cwd's `.agents/skills` is a follow-up (the daemon's cwd is not a working folder). A `SKILL.md` with `name` and `description` frontmatter; `disable-model-invocation: true` keeps a skill person-only.
- Name collision → warn (boot log + the index entry marks the shadowed one); `~/.zbot/skills` wins. (FreeHand lets the project shadow the person — ours is the reverse, by the owner's rule.)
- The index: `~/.zbot/data/indexes/skills.json` (derived, regenerable) — `name · description · location · source · content hash` (+ `semantic_meaning`, `usecases` filled by 35b's writer).
- The research kind's `<skills>` renders the rows; with many skills, the first N by ward affinity and the rest through `karta skill search` (35). The model reads a skill with `cat <path>`.

## Depends on
31-kinds-for-one-engine.
