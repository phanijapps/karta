# 35c — the skills section points at the search

## Why
35 gave the first prompt's `<skills>` rows a pointer to `karta skill search` only when rows are left out (more than sixteen). A live goal run on 2026-12-10 — "Perform deep analysis on how the current NFL season is going and let me know who is going to win" — listed thirteen skills, matched none by description, and was told nothing about the search: thirty-one steps, no skill read, no search. With a small roster the one sentence that says "find one by what it is for" never reaches the model.

## What
- The `<skills>` section's first line gains one clause, whatever the row count: "Read a file when your task matches its description; when no row does, `karta skill search "what you need"` finds one by what it is for."
- The footer for left-out rows stays. The lists (`karta skill list`, the ward packet) keep the plain sentence — a list is already a list. The user's goal is untouched.

## Depends on
35-skill-search.
