# 35c — design

## D1 — The system prompt, not the user prompt
Standing guidance belongs to the kind's section, built once at run start; the user's words stay the user's. This line is the ONLY standing mention: the one engine binds exactly one tool definition per request (`bash`); `skill_search`'s description reaches the model only through `karta help` (the first draft of this design said the tool definitions ride every request — wrong for the hand engine, corrected in review).

## D2 — One conditional clause
"…when no row does, …" tells the model when to search: after the rows it has fail to match. It does not ask for a search before every task. Accepted edge: an agent-named run whose `tools:` list leaves out the skill verbs is still told the search; the refusal is typed and the rows stay readable with the shell (the seeded agents narrow nothing).

## D3 — The lists keep the plain sentence
`ListRows` is what the model gets after it asked for a list (`karta skill list`) or entered a ward: a pointer to the search there says nothing new.

## D4 — What this supersedes at archive
34's `system-prompt` delta ("Skills are listed, read on demand") pins the section's sentence "and nothing else". Since 35 the section also ends with a footer for left-out rows, and since 35c its first line names the search; the lists keep 34's sentence. At archive the requirement reads: the section's first line is 35c's, a footer names the rest when rows are left out, and the lists keep 34's plain sentence.
