# 34 — design

## D1 — Rows, not bodies (the FreeHand way)
The research kind's `<skills>` section is the index's rows: `Instructions the person keeps for particular kinds of task, one file each. Read a file when your task matches its description.` then `- name: description (path)` per skill. Nothing of a skill's body is in the context until the model reads the file with the shell. The wrapper's `SkillRows func(sessionID) []registry.SkillEntry` supplies them; nil or empty skips the section. The analysis-recommended bodies (progressive or inlined) are gone with the analyst that recommended them.

## D2 — The index
`registry.SkillEntry` — name, description, location (the SKILL.md), source (`user` | `ward:<name>`), content hash (sha256 of SKILL.md), `disabled` (the Agent Skills `disable-model-invocation` flag: person-only, never offered), `shadowed_by`, and the two semantic fields 35b's writer fills; every field always written. `~/.zbot/data/indexes/skills.json` is written once at boot (`boot.writeSkillIndex`): the user's skills (`~/.zbot/skills`) and every ward's (`.agents/skills`), a user skill shadowing a ward skill of the same name (marked in the file, named once in the log). A run's rows are read fresh per run (`skillRowsFor`): the user's plus the session's active ward's — so a skill added after boot is there.

## D3 — A ward's directory through its host, or the vault's locator
`WardView.Dir` is new: the host names the ward's directory in its view, for reading (never writing — the interface's rule on `Root()` stands). The session's rows take the active host's view (under the hosts' lock). The boot index never enters a ward: the provider's optional `WardLocator` seam (`wards.Vault.WardDir`, `Lstat` — a link is not a member) names the directory — no `last_used` stamp, no transition — and each ward merges against the user's skills alone, so two wards may keep one name. One lint of every ward is added to boot: the roster the index reads (`Vault.Index`) lints as it lists; accepted. The kit's view is read per run (the engine fills it after the rows closure is built).

## D4 — Entering or creating a ward tells its skills
`ward_use`'s and `ward_create`'s packets gain `## Ward skills` when the ward keeps any (`.agents/skills`; a skill-directory entry that is a link is skipped — the `.agents/skills` directory itself is read as the ward's own): the same rows, the same flag honoured, less the ones a user skill shadows (the host is given the home's skills root by the product) — the model learns them at the moment they matter, since the prompt was composed before the ward was chosen.

## D5 — `karta skill list`
An engine-owned tool (`skill_list`) in every run's inventory when the composition root supplies the session's skills: the rows, or "No skills are indexed for this run." `karta skill search` is 35's.

## D6 — What stays
The registry's skill loading (strict frontmatter, the skill capacity), the Settings skill management, `skillhub` — untouched. The loader now records `DisableModelInvocation` on `SkillSpec` and accepts the flag in the frontmatter (a strict-decode key it used to refuse).
