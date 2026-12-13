// Shared reactive agent roster store (entities layer: imports shared/ only).
// Consumed by App/Sidebar, Chat ($ autocomplete), and features/agents/ without
// any cross-feature imports.
import { listAgentsWithErrors, type AgentEntry, type RegistryLoadError } from '../../shared/api/client';

export interface AgentRoster {
  readonly list: AgentEntry[];
  readonly loadErrors: RegistryLoadError[];
  readonly loaded: boolean;
  readonly loading: boolean;
  refresh: () => Promise<void>;
  byName: (name: string) => AgentEntry | undefined;
}

export function createAgentRoster(): AgentRoster {
  let list = $state<AgentEntry[]>([]);
  let loadErrors = $state<RegistryLoadError[]>([]);
  let loaded = $state(false);
  let loading = $state(false);
  let gen = 0;

  async function refresh() {
    const myGen = ++gen;
    loading = true;
    try {
      const res = await listAgentsWithErrors();
      if (myGen !== gen) return;
      list = res.agents;
      loadErrors = res.loadErrors;
      loaded = true;
    } finally {
      if (myGen === gen) loading = false;
    }
  }

  return {
    get list() { return list; },
    get loadErrors() { return loadErrors; },
    get loaded() { return loaded; },
    get loading() { return loading; },
    refresh,
    byName(name: string) { return list.find((a) => a.name === name); },
  };
}
