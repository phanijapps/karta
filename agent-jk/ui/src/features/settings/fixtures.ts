export const sections = ['Appearance', 'Providers', 'Speech', 'Artifacts', 'MCP', 'Components', 'Logging', 'Advanced'] as const;
export type Section = typeof sections[number];
