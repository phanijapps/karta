# Findings — tui-observe

## G1 — adversarial review of the plan (zbot-reviewer, read-only, 2026-11-29)

Reviewed while the implementation was landing. No P0. Three P1, five P2;
all fixed in the plan or the code.

| # | Sev | Finding (evidence) | Disposition |
|---|---|---|---|
| 1 | P1 | D-T4's model source — `GET /api/chat/default-model` — is NOT in the contract (the web client hand-rolls it, `client.ts:1213`); "no contract change" could not hold | **Fixed**: the TUI takes the catalog's first enabled `provider/id` from the generated `ListModels`; the hand-rolled endpoint is recorded as the parity gap `chat.default-model` in the manifest |
| 2 | P1 | Rule 5.2 requires `cmd/zbot/tui/AGENTS.md`; the tasks never created it | **Fixed**: the file exists (responsibility, the seam rule, the test rule) |
| 3 | P1 | The spec ("the replay boundary passes without a visible seam") contradicted the design's `── live ──` marker (and the code) | **Fixed**: the spec says "marked once" — in a terminal's long scrollback the boundary is worth a line; the web client, with a bounded view, shows none |
| 4 | P2 | Enter semantics / discoverability / "textarea" | Taken: Enter sends from a one-line draft (multi-line is a later slice); the help line names `i compose`; the docs say so |
| 5 | P2 | Two kinds fell to "unknown" (`chitta_tool_invoked`) | Fixed: `◈` |
| 6 | P2 | Pre-stream typed failures (409 busy / 400 / 404) were not in D-T4 | Fixed: `StreamChat` surfaces them as the send's own typed error → the same `✗` line |
| 7 | P2 | Task 2.2's "502 typed failure" misdescribed the streaming path (a 200 stream whose terminal exchange carries `error`; the fixture has no live producer) | Fixed: the test asserts the exchange's typed error |
| 8 | P2 | go.mod vs the tree; the new-research flow; the exit code | Fixed: the trio committed; `n` selects then re-lists; q and Ctrl-C exit 0 (documented) |

## Implementation notes (apply, 2026-11-29 — operator: "go finish the queues" / "I wish the tui is bubbletea")

- The stable trio: bubbletea v1.3.10, lipgloss v1.1.0 (bubbles pulled
  transitively by lipgloss). `go mod tidy` dropped them once when nothing
  imported them yet — re-added after the package existed.
- The mark column: "▸" is three BYTES and one rune — a byte-based pad cut it
  in half and the view never matched the tests. Marks are 1–2 runes + a
  space (runes).
- The SSE event name IS the kind for timeline frames; a chat delta's data
  `kind` is its sub-kind (reasoning | content) — keying on the data's kind
  sent deltas to the default branch.
- The focus cycle is a 3-way ring (list → thread → composer); `i` is a
  shortcut into the composer.
- `KeyRunes` can carry several runes ("hi") — a `len(k) == 1` check
  dropped them; typed text is appended from `msg.Runes`.
- A subpackage cannot import package main: the TUI's own `API` interface
  is satisfied by `*genAPI` and passed through `tui.New` — the CLI's
  `apiProvider` pattern (D-T6).
- Smoke against the dev daemon through a pty: the roster, `· live`, the
  composer's catalog model and a live frame rendered; a piped `q` does not
  reach a pty (interactive quit needs a real terminal); no process left.

Verified: 4 unit tests + the opt-in conformance test under `-race` (the
control frame count 0 on a fresh session; the streaming send's typed
failure inline); lint 0; gates OK (5.5b: the subpackage within the
allow-list).
