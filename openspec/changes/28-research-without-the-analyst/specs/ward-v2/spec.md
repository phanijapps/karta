# ward-v2

## MODIFIED Requirements

### Requirement: The ward v2 layout

Every ward SHALL carry the v2 body alongside the v1 roles:
`.zbot/config.yaml` (name, description, last_used, agents, skills —
user-owned; the daemon touches only last_used, on ward entry),
`wiki/` (dated knowledge entries — `wiki/YYYY-MM-DD-<slug>.md`),
`reports/` (run outputs organized by run date
`reports/YYYY-MM-DD/`), and `apps/` (the ward's code, organized).
Existing wards migrate additively (directories created write-once;
nothing moved or deleted); the v1 roles (canonical, spec/plan, log,
sources) keep their meaning.

#### Scenario: A new ward instantiates the full template

- **WHEN** ward_create instantiates a ward from an archetype
- **THEN** the v2 directories exist with starter files and the ward
  lints clean against the v2 layout

#### Scenario: A legacy ward migrates on boot

- **WHEN** the daemon opens a vault whose wards predate v2
- **THEN** the missing directories are created (write-once) and the
  ward's existing files are untouched

#### Scenario: last_used tracks ward entries

- **WHEN** a run enters a ward
- **THEN** the ward's `.zbot/config.yaml` last_used updates
  (best-effort) and the read surface exposes it

The research archetype's template SHALL be four entries — `AGENTS.md`,
`wiki/` (the deliverable), `.attachments/` (images and files), `src/`
(sources) — with its layout declared in `ward-conf.yaml`. A vault whose
`.templates/research` is still byte-identical to the earlier seed SHALL be
carried forward to it; an edited template and every existing ward SHALL
be left untouched.

#### Scenario: A fresh research ward

- **WHEN** a research ward is created on a carried-forward vault
- **THEN** its tree is exactly `AGENTS.md`, `ward-conf.yaml`, `wiki/`,
  `.attachments/`, `src/` (plus the ward's identity file) and it lints
  clean

#### Scenario: An edited template stays

- **WHEN** the vault's `.templates/research` differs from the earlier seed
  anywhere
- **THEN** bootstrap leaves it as it is
