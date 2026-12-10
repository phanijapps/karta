# Design

## D1 — The switch, not a bypass
The wrapper already has `Cfg.Enabled`; off, it emits `analysis_bypassed`
("intent analysis disabled (config)") and runs the goal unbudgeted by an
analysis. The hand build's wiring sets `Enabled = cfg.Intent.On() &&
kit.engineName != "einohand"`. The bypass reason is made specific ("the
hand build: the model picks its own ward, plan and tools") so the
Timeline reads why. The analyst's own code is untouched (eino keeps it).

## D2 — The budget
`budget` is a new wrapper input: with an analysis "Step budget: N
(<complexity>)"; without, "Step budget: N steps." where N is
`kit.defaultSteps` (the hand mount sets einohand's `DefaultMaxSteps`, 32).
The hand build's research kind lists `einohand.budget: $budget`.

## D3 — The script bound
`parseBashArgs` bounds the whole command at `maxScriptBytes` (64 KiB);
`Parse` keeps `maxCommandBytes` (16 KiB) for a mediated `karta …` line, so
a 20 KiB mediated command is still refused while a 60 KiB script runs.

## D4 — The research kind
Seeded: `protocol` → `eino.protocol`; `einohand.protocol: hand-research.md`
and `einohand.budget: $budget` after `method`. `task_analysis` and the two
`ward_step` lines stay (they render empty without an analysis and cost
nothing). Migration (`migrateResearchKind`): when a home's research.yaml
has exactly the previously shipped non-comment lines, it is rewritten to
the new shipped lines; an owner's edit anywhere leaves it alone (a boot
leaves it alone). `hand-research.md` seeds write-once under its own
marker, before the kinds marker's return — a home marked by 27 gets it
too (reviewer round 1, P1-1). The os line matches as the home shipped
it (auto → `os-<goos>`, none → no line); the file keeps its mode.

## D5 — The template
`agent-jk/wards/templates/research/` = `AGENTS.md`, `ward-conf.yaml`,
`wiki/`, `.attachments/`, `src/` (each with `.gitkeep`), `.zbot/config.yaml`
(the ward identity file, kept). The conf: `AGENTS.md` required; `wiki/`
required; `src/` and `.attachments/` — which the v1 conf did not declare —
are required nodes too: the linter matches dot entries like any other
(only unclaimed entries skip dot names). The seeding walk adds nothing
to a research template the carry refused (round 2): the owner's older
tree stays whole, and a ward created from it lints against its own
conf. A carry that cannot write leaves the tree as it is, with a notice
— boot never fails on it (round 3). `MigrateV2` no longer adds
`reports/` and `apps/` to a research ward at boot (the v2 homes stay
for every other archetype). The v1 research seed is
embedded under `templates_v1/research/` for the comparison only:
`upgradeResearchTemplate` replaces `.templates/research` when every file
there is byte-identical to v1 or already the new text, and nothing else
is present (an emptied directory is seeded like an absent one); otherwise
untouched. Wards are never touched.

## D6 — Proof
The replay measurement: a research run on the hand product from goal to
first shell step in under 5 s (today 72.7 s), with an `analysis_bypassed`
event and no `analysis_completed`; a fresh research ward with exactly the
template's entries; a 40 KiB script running in one step.
