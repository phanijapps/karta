<script lang="ts">
  import { listAgents, type AgentEntry } from '../../shared/api/client';

  let { onopenAgents }: { onopenAgents?: () => void } = $props();

  let agents = $state<AgentEntry[]>([]);
  let loaded = $state(false);

  $effect(() => {
    void (async () => {
      agents = await listAgents();
      loaded = true;
    })();
  });
</script>

{#if !loaded}
  <p class="muted">Loading agents…</p>
{:else}
  <div class="agents-summary">
    <p class="muted">
      {agents.length === 0
        ? 'No agents configured under ~/.zbot/agents/*.yaml.'
        : `${agents.length} agent${agents.length === 1 ? '' : 's'} configured under ~/.zbot/agents/*.yaml.`}
    </p>
    {#if onopenAgents}
      <button type="button" class="primary" onclick={onopenAgents}>Open Agents Hub</button>
    {/if}
  </div>
  {#if agents.length > 0}
    <ul class="agent-list" aria-label="Configured agents">
      {#each agents as a (a.name)}
        <li class="agent-card">
          <div class="agent-head">
            <span class="agent-pill">${a.name}</span>
            {#if a.display_name && a.display_name !== a.name}<strong>{a.display_name}</strong>{/if}
            {#if a.ward}<span class="badge mono">ward:{a.ward}</span>{:else if a.folder}<span class="badge mono">folder:{a.folder}</span>{/if}
          </div>
          {#if a.description}<p class="muted">{a.description}</p>{/if}
        </li>
      {/each}
    </ul>
  {/if}
{/if}

<style>
  .agents-summary { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-3); margin-bottom: var(--ds-space-4); flex-wrap: wrap; }
  .agent-list { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-2); }
  .agent-card { border: 1px solid var(--ds-color-border); border-radius: 8px; padding: var(--ds-space-3) var(--ds-space-4); display: grid; gap: 4px; }
  .agent-head { display: flex; align-items: center; gap: var(--ds-space-2); flex-wrap: wrap; }
</style>
