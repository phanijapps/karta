# Findings — client-conformance

## G1 — adversarial review of the plan (zbot-reviewer, read-only, 2026-11-28)

Reviewed proposal / design / tasks / both deltas against
`oapi-codegen.yaml`, `Taskfile.yml`, `backend-gates.sh`, `go-rules.md`,
`backend/AGENTS.md`, the root `AGENTS.md`, `ui_preferences_handlers.go`,
`internal/uiprefs`, `contracts/openapi.yaml`, both synced specs. No P0.
Five P1 plan defects, fixed in the plan before apply; every P2
dispositioned.

| # | Sev | Finding (evidence) | Disposition |
|---|---|---|---|
| 1 | P1 | The delta asserted a 400 for an "unknown theme slug"; `uiprefs.go:35` validates the PATTERN `^[a-z][a-z0-9-]{0,40}$` only (`:197–198`), and the contract (`openapi.yaml:2587–2590`) says an unknown slug falls back to the default theme (D-P3) | **Fixed**: scenario "What a PUT refuses" says "outside the pattern"; an unknown well-formed slug is stored, catalog membership is the shell's fallback; audit row added (2.3) |
| 2 | P1 | The delta said "every PUT is refused" on a malformed counter; PUT never reads it (`handlers:72–134`); the contract's PUT 500 is "could not be written" only | **Fixed**: "PUTs are judged only against the last accepted write — they never read or rewrite the counter" (the shell saves nothing because its GET gave it no epoch) |
| 3 | P1 | The new `gen.go` fails rule 1.1 (500-LOC): the exclusion at `backend-gates.sh:79` covers only `apigen`; `go-rules.md:22` likewise | **Fixed**: 1.1 excludes `./internal/apiclient/*` BY PATH (15,145 lines measured); go-rules 1.1 names both; task 3.3 |
| 4 | P1 | `backend/AGENTS.md:53, :60–61` say `cmd/zbot` wires everything / imports `server` and below — the client rule would contradict its own file | **Fixed**: task 3.4 amends both sentences and the ASCII graph in the same edit |
| 5 | P1 | 5.5b matched only `"zbot/backend/internal/` — `backend/chitta` (the LadybugDB under `~/.zbot/data/chitta/`, `AGENTS.md:37–39`) and `distiller` live OUTSIDE `internal/`; a CLI importing `chitta` bypasses the daemon and passes | **Fixed**: the rule matches any `"zbot/backend/` import, allow-listing only `internal/apiclient` and the cmd's own subtree; a `chitta` probe joins the negative tests (3.2) |
| 6 | P2 | "GET answers the defaults with a warning" — the warning is a log line (`handlers:57`), a missing file logs nothing (`uiprefs.go:152–153`), "startup never fails" is not an endpoint behavior | Fixed: re-worded |
| 7 | P2 | "Never write on a read" imprecise — every GET writes `ui.epoch` (`uiprefs.go:129–130`) | Fixed: "never write the DOCUMENT on a read" (SHALL + proposal) |
| 8 | P2 | Counter scenario narrower than the code: unreadable (`uiprefs_test.go:230–239`) and unwritable (`openapi.yaml:1496`) also 500 | Fixed: "unreadable, malformed or unwritable" |
| 9 | P2 | "Two pages, no clock" stated an absolute with a documented hole (a hand-deleted counter, `uiprefs.go:112–116`) | Fixed: "while the counter file exists" + the hole stated as unsupported |
| 10 | P2 | Daemon behaviors the delta omitted: strict PUT decoding (unknown keys → 400, `handlers:92–98`), `null` only for `right_tab` (`:84–87`), missing epoch/seq → 400 (`:99–102`), validation precedes order (`:108–111` before `:121`), PUT 200 returns the pair / GET never carries `seq` (`:130–132`), 0600/0700 (`uiprefs.go:245, 258`) | Fixed: scenario "What a PUT refuses" + GET/PUT 200 clauses; file modes are the atomic-write scenario's business (not observable over the API) — left to `uiprefs`'s tests |
| 11 | P2 | Task 3.5's Verify would be false: `config/schedules/` is daemon-written (`registry/schedules.go:89–99`, `POST /api/schedules`) and absent from rule 1 (`AGENTS.md:26`; `config/resolve.go:15`) | Fixed: `schedules` joins the enumeration |
| 12 | P2 | design.md cited `server.go` as importing uiprefs — only `ui_preferences_handlers.go:16` + test do (`server.go:68` holds `uiPrefsDir`) | Fixed |
| 13 | P2 | `gen_hash` reads with `2>/dev/null`: a missing generated file hashes as nothing → no drift reported | Fixed: a `[[ -f ]]` check before the hash (task 3.3) |
| 14 | P2 | Gate wording: 5.5a must be PATH-anchored (a loose `grep -v uiprefs` matches the import string itself → vacuous); 5.5b's `*.go` includes `_test.go` (a CLI test cannot start `internal/server` in-process — say so); 5.5a as specified also bans `cmd/zbotd` (consistent with the graph — state it); a second grep for the literals `ui.yaml`/`ui.epoch` is the only mechanical proxy for "no agent surface" | All taken: the reviewer's exact greps are in tasks 3.1/3.2; the literals grep is 5.5a′; the `_test.go` consequence is written into `backend/AGENTS.md` (3.4) and go-rules 5.5 |
| 15 | P2 | D-C4 lands with known exceptions: `client.ts:20–31, 80–85` carries UI-usable derivations (`MutationFailure`, `ModelsFailureReason = … \| "unknown" \| "daemon"`) | Taken: recorded in design.md Context, task 3.4 and the handoff as the conformance suite's first inputs |
| 16 | P2 | Style: every `api-contract` title is endpoint-shaped | Taken: "Preferences endpoints" |

Reviewer's questions it could not run itself, answered by the parent
with command output: (1) the contract/codegen tree is clean (`git status
--porcelain` shows only the operator's `.gitignore`/`AGENTS.md` edits);
(2) `apigen/gen.go` = 4,951 lines; (3) the probe: `models: true, client:
true` → **15,145 lines, 80 `Client` methods**, imports only stdlib +
`oapi-codegen/runtime` (+ `runtime/types`); compiles and vets clean
inside the module (a scratch `internal/zzprobe`, removed; tree clean).
