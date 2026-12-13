# Karta product context

Karta lets people configure local agents, hand them work, and inspect the result and its history.

## Who it serves

Developers and power users who want a desktop or browser workspace with direct
ownership of their configuration and local data. There is no Karta account or
shared cloud workspace. A model provider is configured separately and may be
local or remote; local ownership is not the same as air-gapped operation.

## What people do

| Surface | Workflow |
| --- | --- |
| Quick Chat | Ask a question and see the answer stream. Address a named agent with `$<agent>` when its instructions or workspace matter. |
| Agents Hub | Create, configure or delete a named agent. Definitions are YAML files in `~/.zbot/agents/`. A model pin and a ward **or** folder can be set per agent. Launching an agent starts a new chat; it does not open a durable canonical thread for that agent. |
| Research and Work | Start goal-driven work, inspect its Timeline, see tool calls and delegated work, and stop a live run when needed. |
| Wards | Organize user-owned knowledge in the local ward vault. A ward can host sessions; it is not a cloud workspace or the daemon’s data directory. |
| Memory | Browse and search Alaya’s local memory records and knowledge graph. Agents share the service; what a run can recall is subject to configuration and policy. |

The embedded browser UI and Wails window expose the same app. The `zbot` CLI
uses the same generated daemon contract. A headless daemon can run without a
ward vault. Skill and hook files remain local, user-owned configuration; no
content refresh is implied by enabling agent management.

## Product boundaries

- No hosted workspaces, shared accounts, or multi-tenant security model.
- No inference-provider lock-in; no user-selectable agent-engine switch.
- Work should be visible and controllable, not described as guaranteed or
  completely isolated. See [Security](../../SECURITY.md) for the trust boundary.

[Architecture](../../ARCHITECTURE.md) explains ownership and state; the
[product-spec index](index.md) points to the detailed behavior contracts.
