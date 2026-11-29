# Tasks

## 0. Decisions (operator) — D-T1–D-T6 in design.md

- [x] 0.1 Decided (operator, 2026-11-29: "go finish the queues" / "I wish
  the tui is bubbletea"): D-T1–D-T6 AS RECOMMENDED (the stable trio:
  bubbletea v1.3.10, lipgloss v1.1.0, bubbles v0.21.1).

## 1. The model

- [ ] 1.1 `cmd/zbot/tui/{api.go (the narrow seam), messages.go, model.go,
  commands.go, view.go, keys.go}`: the three panes, the focus cycle, the
  roster grouping, the thread (replay → boundary → live; dedupe by id;
  the kinds' rendering), the composer (send + stream + the typed
  failure), new research, refresh, quit. Verify: `go vet`; the gates
  (5.5b: imports within the allow-list).

## 2. Tests

- [ ] 2.1 `tui/model_test.go` with a fake API: roster grouping and
  selection; replay → `replay_done` → live; a seam repeat renders once;
  the composer's send streams deltas and renders a typed failure; the
  focus cycle; quit. Verify: `go test ./cmd/zbot/tui/`.
- [ ] 2.2 The opt-in conformance test: the model against the throwaway
  daemon (select → boundary → live → a frame; the composer on a fresh
  session → the 502 typed failure inline). Verify: `ZBOT_CONFORMANCE=1
  go test -race ./cmd/zbot/tui/`.

## 3. Wiring and docs

- [ ] 3.1 `cmd/zbot/root.go`: `zbot tui [--address] [--session]` → `tui.New(api,
  opts)` → `tea.NewProgram(...).Run()`; Ctrl-C quits cleanly (the stream
  cancelled). Verify: `zbot tui --help`; a manual smoke against the dev
  daemon (a screenshot-style note in findings).
- [ ] 3.2 `docs/development/cli.md` (the TUI section: keys, panes);
  `cmd/zbot/AGENTS.md` (the TUI's entrypoints and the seam rule).
  Verify: no stale claim.

## 4. Final gate (integration only)

- [ ] 4.1 `task lint:backend`, `task gates:backend`, zbot-reviewer (sol);
  every P0/P1 fixed, P2s dispositioned in findings.md.
- [ ] 4.2 `task verify` with the dev stack stopped (restart after). Verify:
  green, or the exception in signoff.md.

## Workflow follow-up

- `openspec archive tui-observe -y`; audit `cli`; `openspec validate
  --specs`. Update `docs/SESSION-HANDOFF.md`. Stage explicitly; push only
  when the operator says.
