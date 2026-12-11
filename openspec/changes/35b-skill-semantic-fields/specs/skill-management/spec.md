# skill-management delta (35b)

## ADDED Requirements

### Requirement: The index's semantic fields are written by the cheapest configured model

The daemon SHALL fill each indexed skill's `semantic_meaning` and `usecases` in the background — at boot, and again when a run's rows name a skill the index has not seen — asking one skill at a time and rewriting the index after each answer. The model SHALL be `skills.semantic_model` when it names a configured model, else the cheapest configured one (a local-tier model is free; else the lowest published input price). A skill version SHALL be asked about at most once per daemon start: a refusal, a timeout or an unusable answer leaves its fields empty and is named once. The work SHALL never run on a request's path.

#### Scenario: Written once per skill version
- **WHEN** the index holds three skills — one already described, one not, one the person keeps for themselves — and the writer runs
- **THEN** the undescribed one gains its fields, the other two are untouched, and the model is asked exactly once

#### Scenario: An answer that cannot be used
- **WHEN** the model refuses, times out, or answers something that is not the JSON object
- **THEN** the skill keeps empty fields, the failure is named once, and that skill version is not asked again until the next daemon start

#### Scenario: Nothing qualifies
- **WHEN** no configured model can be chosen
- **THEN** one line names `skills.semantic_model` and no request is made

#### Scenario: Providers that are not Ollama
- **WHEN** the only configured providers list their models without a fingerprint (every non-Ollama listing)
- **THEN** their models qualify — the override names one, and the cheapest by published price is chosen

#### Scenario: A skill installed after boot
- **WHEN** a run's rows name a skill the index lacks
- **THEN** the next drain adds it to the index and fills its fields, without the run waiting

#### Scenario: Never on a request's path
- **WHEN** a run's rows include a skill that still lacks its meaning
- **THEN** the run proceeds immediately and the skill is described in the background
