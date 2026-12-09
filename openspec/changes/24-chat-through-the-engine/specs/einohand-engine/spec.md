# einohand-engine

## ADDED Requirements

### Requirement: einohand's command surface is a tool any plane can mount

The engine package SHALL expose its model-facing surface as one
`domain.Tool` (`einohand.NewCommandTool`): named `bash`, with FreeHand's
schema; a `karta …` command is parsed once and dispatched to the
mounting plane's capability provider under the inner capability name
through the engine's seam — hooks match the inner name — and the result
names what ran (`domain.Result.ExecutedAs`). A plain shell command is
refused `ward_required` until the ward shell exists (change 20). Under
the einohand build the chat exchange mounts this tool over the guarded
capabilities it computes today; under the eino build the chat exchange is
unchanged.

#### Scenario: The chat exchange dispatches under the inner name

- **WHEN** a quick-chat exchange on the einohand build runs
  `karta memory recall "x"` through the command tool
- **THEN** the chat plane's `memory_recall` capability executes with
  that argument, its hooks see `memory_recall`, and the transcript's
  tool row is recorded under `memory_recall`

#### Scenario: The chat exchange offers one definition

- **WHEN** a quick-chat exchange on the einohand build calls the model
- **THEN** the request carries exactly one tool definition, named `bash`
