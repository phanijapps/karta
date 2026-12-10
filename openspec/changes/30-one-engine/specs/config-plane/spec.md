# config-plane delta (30)

## ADDED Requirements

### Requirement: Retired engine keys are parsed and ignored

`config.yaml`'s `engine` and `engine_loop` SHALL be optional and SHALL NOT be validated: one engine (einohand) means one run path, so any value loads. `Default()` SHALL write neither key into a fresh config. When either is present the daemon SHALL say once at boot that the keys are retired, then ignore them.

#### Scenario: A home that still names the engine
- **WHEN** config sets `engine: eino` and `engine_loop: legacy`
- **THEN** the daemon starts, logs one notice naming the retired keys, and runs on its one engine

#### Scenario: No value of a retired key is validated
- **WHEN** config sets `engine_loop: spaghetti`
- **THEN** the daemon starts as above (no strict-decode error)

#### Scenario: A fresh home writes neither
- **WHEN** bootstrap writes the initial config.yaml
- **THEN** it carries no `engine:` and no `engine_loop:` line

### Requirement: Context budget knobs

The daemon config SHALL strictly decode under `compaction`: `summarizer` (optional qualified `provider/model`; absent = the run's own model) and `tool_result_cap` (size in BYTES; absent = 12 KB); unknown values SHALL hard-fail. `skills.injection` (`progressive` | `bodies`) and the `delegation` block SHALL be strictly decoded as before, with no reader on the one engine until skills (34), the compaction seam (37) and agents (F7) return — recorded as an inventory in change 30's ACCEPTANCE.

#### Scenario: An invalid value fails loudly
- **WHEN** config sets `compaction.tool_result_cap: many`
- **THEN** startup fails with a strict-decode error naming the field

## REMOVED Requirements

### Requirement: Engine run path and context budget knobs

**Reason**: it SHALLed a selectable `engine_loop` and a legacy loop — retired with the eino engine (30); its scenarios "The run path is selectable" and "An invalid value fails loudly" (for `engine_loop`) describe the retired behaviour, and its skills-injection scenario a setting the one engine does not read. The two requirements above carry what remains true.
