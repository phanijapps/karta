# Tasks

Parity by measurement. Per commit: the touched units green; the oracle is
the real engine on a framebuffer and Chromium side by side.

## 1. The real engine, tested

- [x] 1.1 Worktree.
- [x] 1.2 `desktop/webkitprobe` (tag `webkit`): cgo over the system
  `webkit2gtk-4.1` — load, evaluate JavaScript, snapshot — behind a Go API.
  **2026-12-07:** GTK on one locked thread, calls marshalled with
  `g_main_context_invoke`, results over channels. Two deadlocks/crashes
  found by running: a `nextID()` under the registry's own mutex, and killing
  the test's Xvfb while GTK's connection was live (a fatal I/O error that
  killed the binary before it could report) — `Quit` now stops the loop first.
- [x] 1.3 `TestWindowParity` (tag `webkit`): starts Xvfb when there is no
  display (skip, saying so, when neither exists; fail when
  `KARTA_WEBKIT_REQUIRED=1`); starts the real product through the sidecar
  in a throwaway home; opens the UI, clicks the removal button, asserts
  the dialog's shape and the default button's ring; `KARTA_PARITY_PLANT=1`
  stretches the dialog and asserts the check sees it. **2026-12-07, both
  proofs run:** with the plant the real engine measured 866 px (seen); with
  the fix removed from the UI and the product rebuilt, the test FAILED by
  name ("the removal card is 866 px tall — a full-height sheet"); with the
  fix, 384×207 at (720, 450), ring solid 2px 3px, Cancel focused.
- [x] 1.4 Taskfile: `test:desktop` runs the parity test; the hygiene lint
  row lints the `webkit` tag; `task verify` carries it.

## 2. The two sides made equal

- [x] 2.1 The ring: `.confirm-card .cancel:focus` carries the app's ring in
  both engines; `tests/removal-dialog.spec.ts` asserts the card and the
  ring in Chromium.
- [x] 2.2 The window opens maximized; `'Noto Sans'` declared before the
  generic.

## 3. The record

- [ ] 3.1 Docs (`desktop/AGENTS.md`, root `AGENTS.md` Verification, README)
  and the two deltas; each AC verified to FAIL first; the one-shot prints
  `ALL ACS MET`.

## 4. Review and hardening

- [ ] 4.1 Read-only `zbot-reviewer` over the change scope; every P0/P1
  fixed, each finding re-verified by running.
- [ ] 4.2 `task verify` green after the fixes.
