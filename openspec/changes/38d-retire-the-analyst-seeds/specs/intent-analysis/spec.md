# intent-analysis delta (38d)

## REMOVED Requirements

### Requirement: The analyst is a registered system agent

**Reason**: 38d — the analyst's agent seed is retired with the analyst (38a–38c); a fresh home receives no `intent-analyst.md`, and a home that has it is told once at boot.

**Migration**: the name stays reserved (`registry.SystemAgentIntentAnalyst`), so an old home's file loads as a system agent and is never delegated to.
