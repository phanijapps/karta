# einohand-engine

## Purpose

A second engine under `engines/` (the chess-engine model: different inner
workings, one protocol), built from scratch on Eino with the first engine as
its reference: one `bash` schema for every run, a
command whose first token is `karta` mediated onto the engine's tool seam
under the inner capability name — so hooks, allowlists and typed results
hold as they do on the per-tool surface — durable-first rows and events in
the contract's existing kinds, and Eino confined to the two engine packages.
This change adds the seam's requirements; the shell, skill discovery, the
context view, delegation threads and selectability are later changes.

## ADDED Requirements

### Requirement: einohand is a separate engine behind the seam

The system SHALL provide a second engine, `einohand`, in the package
`engines/einohand` (its own module, `zbot/engine/einohand` — the `engines`
capability's rules apply), implementing `zh/domain.AgentEngine`: `Name`
SHALL return `einohand`; `RunGoal` SHALL stream durable-first timeline
events until the run completes or is cancelled; `Cancel` SHALL be idempotent
and SHALL stop the model call, the tool call and the event stream; `IsLive`
SHALL report the run's live state; `Steer` SHALL queue a bounded user input
that is delivered at the next turn boundary; `Resume` SHALL keep the
reference's parity for a waiting run. The package SHALL NOT import the first
engine's package at runtime. The engine SHALL pass the engine-contract suite
(`shards/engine/seams/contracttest`) that the first engine passes.

#### Scenario: The seam answers

- **WHEN** a goal run starts on `einohand` with a fake model that answers
  without a tool call
- **THEN** `Name` is `einohand`, the run streams a `session` event, its
  steps and a terminal `session` event, and `IsLive` is false afterwards

#### Scenario: Cancellation is idempotent

- **WHEN** `Cancel` is called twice on a live run
- **THEN** the run ends cancelled once, both calls succeed, and no event is
  published after the terminal one

#### Scenario: The contract suite passes

- **WHEN** `contracttest.Suite` runs against the engine
- **THEN** every case passes, including streaming order and the fold-back

### Requirement: The model is offered exactly one tool, `bash`

Every einohand run, root or child, SHALL be offered exactly one tool
definition: `bash`, with `command` (a required non-blank string),
`timeout_s` (an optional integer) and `description` (a required one-line
string of at most 160 characters), and no other properties. No builtin
tool SHALL be offered under einohand. No middleware SHALL add a
model-facing schema. The tool's description SHALL name `karta help`, safe
examples and the ward requirement for shell commands.

#### Scenario: One definition, root and child

- **WHEN** a root run and a child run each make a model call
- **THEN** each request carries exactly one tool definition, named `bash`

#### Scenario: No builtin, no alias

- **WHEN** the engine's requests are inspected across a whole run,
  including the nudge and any fallback model
- **THEN** no definition named `clock.now`, `echo`, or any inner
  capability name appears

### Requirement: A command whose first token is `karta` is mediated

The engine SHALL treat a command whose first token — after leading
whitespace, unquoted and unescaped — is the literal word `karta` as a
Karta command: parsed once into a verb and its arguments, never passed to a
shell. Once classified, a command that does not parse SHALL return a typed
`invalid_input` result and execute nothing. A command of any other shape
SHALL NOT be mediated; in this change it SHALL return a typed
`not_available` result naming the follow-up, and no process SHALL start.

#### Scenario: Mediated

- **WHEN** the model sends `karta memory recall "the auth decision"`
- **THEN** the command is parsed as the verb `memory recall` with its
  argument, and no shell is involved

#### Scenario: Invalid after `karta` refuses, never falls back

- **WHEN** the model sends `karta; date` or `karta memory recall`
- **THEN** the result is the typed `invalid_input` error and nothing runs

#### Scenario: Only the first token

- **WHEN** the model sends `ls | karta help`, `sudo karta help` or
  `$(karta help)`
- **THEN** the command is not mediated and returns the typed
  `not_available` result

### Requirement: A verb executes under its inner name with policy parity

A mediated verb SHALL resolve to an inner capability name and execute
through the engine's tool seam with that name: PreToolUse hooks SHALL match
on it, the run's tool allowlist, the local-only rule and the depth and role
rules SHALL apply to it, the durable tool row and the `tool_call` event
SHALL carry it, and PostToolUse SHALL receive the inner tool's typed result
(`Delegation`, `AfterApproval`) unchanged. A verb for a capability the run
is not offered SHALL return the typed not-offered refusal and execute
nothing. A denied mutation SHALL NOT run.

#### Scenario: A hook blocks the verb

- **WHEN** a PreToolUse hook matcher is configured for an inner name and
  the model reaches that capability through a verb
- **THEN** the hook decides, its `hook_decision` event carries the inner
  name, and the refused verb does not run

#### Scenario: An allowlisted-out verb is refused

- **WHEN** a child whose allowlist excludes a capability sends the verb for
  it
- **THEN** the result is the typed not-offered refusal naming the verb

#### Scenario: The record carries the inner name

- **WHEN** a verb completes
- **THEN** the durable tool row and the `tool_call` event carry the inner
  name, while the assistant row's tool call carries `bash`

### Requirement: Every step is durable before it is published

The engine SHALL append a tool-call intent before execution and a result
row after it, and SHALL persist every `agent_step`, `tool_call`,
`hook_decision` and `session` event before publishing it on the event bus,
using only the event kinds the contract already defines, with the run's
session and execution attribution.

#### Scenario: Persisted first

- **WHEN** a tool call completes and the bus is inspected at publish time
- **THEN** the result row and the event row already exist in the store

#### Scenario: Refusals are events too

- **WHEN** a verb is refused by policy
- **THEN** a `tool_call` event with the refusal is persisted and published,
  attributed to the run
