# simple-chat Delta Specification

## ADDED Requirements

### Requirement: Generic / Quick Chat composer supports `$<agent>` command autocomplete

Typing `$` at the start of the Generic / Quick Chat composer SHALL open an accessible ARIA combobox/listbox popover (`aria-activedescendant`, unclipped by `.composer-region`) populated from `GET /api/agents` showing each agent's `$<name>`, workspace pill (`folder:…` or `ward:…`), optional model pin, and description. Accepting a choice SHALL insert `$<name> ` while keeping composer focus; active `$<agent>` runs SHALL lazily attach Timeline SSE (keeping idle `EventSource === 0`), show static live status + Work steps + Stop/Cancel (`cancelSession`), default `model` to `agent.model` when pinned (unless overridden), and reconcile from transcript on transport drop instead of blindly re-POSTing.

#### Scenario: Autocomplete inserts `$<agent>` handle and runs with live steps

- **WHEN** a user types `$cod` in the Quick Chat composer, picks `$coder` with `ArrowDown`/`Enter` (or `Tab`), types `check status`, and submits
- **THEN** the composer sends `$coder check status` (using `$coder`'s pinned model when configured unless overridden), lazily streams live Timeline steps while active, exposes Cancel, and renders the final reply

#### Scenario: Escape dismisses autocomplete without clearing draft

- **WHEN** the `$<agent>` autocomplete popover is open and the user presses `Escape`
- **THEN** the popover closes, focus stays in the composer, and the typed text remains intact

### Requirement: Chat renders grouped turns, canonical tools, and copyable code without retired synthesis UI

Generic / Quick Chat SHALL group consecutive same-sender turns with one accessible sender/timestamp header, render a single compact inline activity summary expanding in the right Work inspector (avoiding duplicate tool dumps), attach one-click Copy buttons to fenced code blocks via a post-DOMPurify Svelte action (keeping `FORBID_TAGS: ['button']`), and remove retired `retrySynthesis` UI/client/state (while keeping `DelegationHandoff.svelte` for historical replay).

#### Scenario: Live tool calls and code blocks render cleanly

- **WHEN** a chat exchange streams reasoning deltas, executes a `bash` / `karta` call, and returns a Markdown answer containing a fenced code block
- **THEN** reasoning appears in a collapsible disclosure, tool activity summarizes inline and expands in Work, the code block exposes a post-sanitization Copy button, and no dead synthesis-retry control appears
