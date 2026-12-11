# 35c — design

## D1 — The system prompt, not the user prompt
Standing guidance belongs to the kind's section, built once at run start; the user's words stay the user's. The tool definitions (`skill_search`: "Search the skills this run may read by meaning…") already ride every request as the second mention.

## D2 — One conditional clause
"…when no row does, …" tells the model when to search: after the rows it has fail to match. It does not ask for a search before every task.

## D3 — The lists keep the plain sentence
`ListRows` is what the model gets after it asked for a list (`karta skill list`) or entered a ward: a pointer to the search there says nothing new.
