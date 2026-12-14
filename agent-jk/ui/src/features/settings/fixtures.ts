export const sections = ['Appearance', 'Providers', 'MCP', 'Logging', 'Advanced'] as const;
export type Section = typeof sections[number];
