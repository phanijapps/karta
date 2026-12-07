# Tasks

Parity by measurement. Per commit: the touched units green; the oracle is
the real engine on a framebuffer and Chromium side by side.

## 1. The real engine, tested

- [ ] 1.1 Worktree.
- [ ] 1.2 `desktop/webkitprobe` (tag `webkit`): cgo over the system
  `webkit2gtk-4.1` — load, evaluate JavaScript, snapshot — behind a Go API.
- [ ] 1.3 `TestWindowParity` (tag `webkit`): starts Xvfb when there is no
  display (skip, saying so, when neither exists; fail when
  `KARTA_WEBKIT_REQUIRED=1`); starts the real product through the sidecar
  in a throwaway home; opens the UI, clicks the removal button, asserts
  the dialog's shape and the default button's ring; `KARTA_PARITY_PLANT=1`
  stretches the dialog and asserts the check sees it.
- [ ] 1.4 Taskfile: `test:desktop` runs the parity test; the hygiene lint
  row lints the `webkit` tag; `task verify` carries it.

## 2. The two sides made equal

- [ ] 2.1 The ring: `.confirm-card .cancel:focus` carries the app's ring in
  both engines; `tests/removal-dialog.spec.ts` asserts the card and the
  ring in Chromium.
- [ ] 2.2 The window opens maximized; `'Noto Sans'` declared before the
  generic.

## 3. The record

- [ ] 3.1 Docs (`desktop/AGENTS.md`, root `AGENTS.md` Verification, README)
  and the two deltas; each AC verified to FAIL first; the one-shot prints
  `ALL ACS MET`.

## 4. Review and hardening

- [ ] 4.1 Read-only `zbot-reviewer` over the change scope; every P0/P1
  fixed, each finding re-verified by running.
- [ ] 4.2 `task verify` green after the fixes.
