# Spec Delta

## Purpose

The agent engine as a shard: it runs goal runs over tools, memory and
registry that arrive through slots, and owns the policy it executes.

## ADDED Requirements

### Requirement: A shard imports zh and itself only

`shards/engine` SHALL import `zbot/zh`, itself, stdlib and third-party
(the Eino framework) — never another shard. Tools, memory and registry
reach it only as slots.

#### Scenario: The closure is clean

- **WHEN** `go list -deps ./shards/engine/...` is inspected
- **THEN** every `zbot/` path is under `zbot/zh/` or `zbot/shard/engine/`

### Requirement: Cross-shard needs are slots

The engine piece SHALL declare `Needs` on the `"tools"` and `"memory"`
slots and read them through the committed view. It SHALL NOT import the
tools or memory shard.

#### Scenario: The engine activates only when tools and memory are live

- **WHEN** the engine piece is mounted before the tools shard
- **THEN** it stays dormant until tools is provided, then activates and
  offers the tools it read through the slot

### Requirement: Wards are a slot the product may leave unbound

The engine SHALL take wards as a `domain.WardHost` on a `"wards"` slot.
With the slot unprovided the engine SHALL still run goal runs; its ward
tool plane SHALL simply not be offered.

#### Scenario: Any combination — no wards

- **WHEN** a product mounts engine + tools + memory without wards
- **THEN** goal runs complete and no ward tool is offered to the model

### Requirement: The kernel grows only by what the engine names

`zh/{store,registry,providers,config,progress}` SHALL enter `zh` in this
change, copied by reference from the engine's imports; `deadcode` over
`zh/` SHALL remain 0.

#### Scenario: No orphan kernel code

- **WHEN** `deadcode -test ./...` runs over `zh/` and `shards/engine`
- **THEN** no exported `zh` type is unreachable
