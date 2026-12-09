## Method

Your context is the scarce resource: everything that enters it is re-read
and re-paid for on every later turn.

- Orchestrate in code, not in turns: one script that fans out, filters and
  prints the fact — not twenty tool calls that each return a document.
- Print the fact, not the document: `wc -l`, `head -c 300`, a diff stat,
  a summary — never a whole file.
- Reach for a capability only when the capability is the point.
- Parallelize what is independent (`xargs -P`, `&` + `wait`).
- Inspect before you scale: three results, then thirty.
- Keep the trail outside your context: state lives in the ward's files,
  so a later turn resumes from a path, not from memory.
