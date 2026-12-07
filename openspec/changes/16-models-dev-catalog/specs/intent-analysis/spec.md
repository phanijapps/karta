# Spec Delta

## MODIFIED Requirements

### Requirement: Token limits derive from the selected model

The analyst's limits SHALL be the selected model's own: the context
window resolves through one chain — the operator's `model_limits.yaml`
entry (source `file`), the provider's own reported window (`ollama`),
the model-metadata snapshot bound to the provider (`catalog`), the
built-in local table (`table`), the snapshot's conservative
cross-provider limit (`catalog-min`), else 128,000 (`fallback`). The
completion SHALL send `max_tokens` equal to the window. The composed
prompt SHALL be measured; per-kind packet caps shrink ONLY when it would
exceed `window − 4,000`. No token knob is exposed.

#### Scenario: The window follows the resolution chain
- **WHEN** the analysis model has a window discovered from Ollama's `/api/show` (`*.context_length`), another has only a `model_limits.yaml` entry, a third only a provider-bound snapshot match, a fourth only the built-in local table, a fifth only a cross-provider snapshot match, and a sixth is unknown
- **THEN** their windows are the discovered value (source `ollama`), the file value (source `file`), the snapshot's value (source `catalog`), the table value (source `table`), the smallest published value (source `catalog-min`), and 128,000 (source `fallback`)

#### Scenario: The analyst asks for the full window
- **WHEN** an analysis call is made for a model with a 128,000 window
- **THEN** the request carries `max_tokens: 128000` and every packet cap stays at its default

#### Scenario: The safety valve fires only on a tiny window
- **WHEN** the composed prompt would exceed `window − 4,000`
- **THEN** the packet's per-kind caps shrink proportionally until it fits, the attempt proceeds, and the completed event reports that trimming fired

#### Scenario: A provider rejecting the full window still analyzes
- **WHEN** the provider rejects the request because of `max_tokens`
- **THEN** the same attempt is retried once without `max_tokens` before any failure is recorded

#### Scenario: The operator's word outranks the snapshot
- **WHEN** the operator's `model_limits.yaml` names the analysis model and the snapshot disagrees
- **THEN** the file's window is used (source `file`) and the snapshot's is not
