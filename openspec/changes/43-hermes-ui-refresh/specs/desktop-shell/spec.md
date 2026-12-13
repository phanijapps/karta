# desktop-shell Delta Specification

## MODIFIED Requirements

### Requirement: Open WebUI desktop visual language

The shell SHALL adopt a calm, Hermes Desktop 1.0 + Discord + Slack inspired editorial visual language in light and dark themes across all five curated OKLCH themes (`graphite`, `violet`, `amber`, `teal`, `high-contrast`), with zero sign-in or cloud chrome: a single collapsible left panel (expanded ↔ 48px icon rail ↔ hidden) with Discord's active-edge cue and section rhythm, Hermes' quiet centered reading canvas (`68ch`, `~1.6` line-height), Slack's clean rounded composer, and shared semantic CSS primitives. Every colour SHALL come from the three-tier OKLCH token registry (WCAG 2.2 AA, 7:1 High Contrast), and every live indicator SHALL be static (WCAG 2.2.2).

#### Scenario: Desktop visual review
- **WHEN** the shell is reviewed at 1440 by 900 in both themes
- **THEN** its navigation density, surface hierarchy, typography, chat width, composer shape, and settings layout match the Hermes + Discord + Slack reference characteristics documented in the design
- **AND** the layout stays a single-panel chat workspace rather than a permanent two-column rail or card dashboard

#### Scenario: Token compliance, static indicators, and bundle budget
- **WHEN** Stage 1 styles are built and checked across all five themes × light and dark schemes
- **THEN** `no-literal-colours.test.ts`, `palette.test.ts` (measuring every new role pair including 7:1 HC), and `tokens-fallback.test.ts` pass
- **AND** no live running indicator (`Sidebar`, `Chat`, `LiveNarration`, `ContextMeter`) runs an infinite animation
- **AND** `scripts/ui-budget.sh sizes` passes within budget

## ADDED Requirements

### Requirement: The Agents view is a main-navigation destination

The workspace navigation SHALL offer an **Agents** row in primary navigation beside Chats, Wards, Memory, and Schedules that opens `/agents` (the `agents` feature); the row SHALL carry an accessible name, active `aria-current="page"` state, and tooltip when collapsed to the icon rail, and `/agents` SHALL suppress chat-only header controls and the right ContextPanel (matching `/memory`).

#### Scenario: Navigate to Agents from expanded sidebar and collapsed rail

- **WHEN** a user activates the **Agents** navigation item from either the expanded sidebar or the collapsed icon rail
- **THEN** the URL updates to `/agents`, the Agents Hub renders in the main workspace without chat-only chrome, and keyboard focus moves cleanly to the main landmark
