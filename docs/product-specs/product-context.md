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
| Quick Chat | Ask a question and see the answer stream with the selected model. In a ward conversation, direct agent commands are limited to eligible ward agents. |
| Agents Hub | Create, configure or delete an agent assigned to a ward, and optionally make it that ward’s default. Launching an agent starts a separate chat. Definitions without an explicit type are companions, available for delegation and hidden from the directory and new-chat choices. |
| Research and Work | Start goal-driven work, inspect plans, progress, tool calls and delegated work, and steer or stop a live run. The Timeline persists with the conversation. |
| Wards | Organize user-owned knowledge in a local vault outside the daemon home. A ward can host sessions. Deleting a ward requires confirmation and removes the ward and its sessions. |
| Memory | Browse and search Alaya’s local memory records and knowledge graph. The browser view is read-only. Agents share the service, with recall and writes subject to runtime policy. |
| Schedules | Configure recurring goal runs. Each schedule keeps its own conversation, with at most one run in flight. |
| Skills and MCP | Manage local skills and configure or test MCP servers. Preview a skill import before installing it. The active run exposes available capabilities through `karta help`. |
| Providers | Configure providers, test connections and inspect model limits and their sources. Daemon-managed credentials live in the OS keyring. Refreshing public model metadata requires an explicit action. |
| Shell preferences | The daemon stores layout and appearance choices. Clients read and update them through the preferences API. |

The embedded browser UI and Wails window expose the same app. The `zbot` CLI
uses the same generated daemon contract. A headless daemon can run without a
ward vault. Skill and hook files are local, user-owned configuration.

Quick Chat and research share the engine's command tool. The model receives
one `bash` tool and discovers the capabilities available to the run through
the `karta` bridge. Hooks can govern run actions. Tool calls, hook decisions,
delegations and compactions appear on the Timeline. See
[Hooks](../development/hooks.md) and the [CLI guide](../development/cli.md).

## Product boundaries

- No hosted workspaces, shared accounts, or multi-tenant security model.
- No inference-provider lock-in; no user-selectable agent-engine switch.
- Work should be visible and controllable, not described as guaranteed or
  completely isolated. See [Security](../../SECURITY.md) for the trust boundary.

[Architecture](../../ARCHITECTURE.md) explains ownership and state. The
[product-spec index](index.md) links to the contracts and conformance checks.
