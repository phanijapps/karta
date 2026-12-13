<script lang="ts">
  import { tick } from 'svelte';
  import { deleteAgent, getAgent, listWards, type AgentDetail, type AgentEntry } from '../../shared/api/client';
  import type { AgentRoster } from '../../entities/agent/agents.svelte';
  import AgentForm from './AgentForm.svelte';

  let {
    roster,
    initialEdit = '',
    onstartchat,
  }: {
    roster: AgentRoster;
    initialEdit?: string;
    onstartchat: (agent: AgentEntry) => void;
  } = $props();

  let mode = $state<'list' | 'create' | 'edit'>('list');
  let editing = $state<AgentDetail | null>(null);
  let loadErr = $state('');
  let wards = $state<string[]>([]);
  let deleting = $state<AgentEntry | null>(null);
  let deleteDialog = $state<HTMLDialogElement>();
  // The Delete button that opened the card: focus returns to it on close
  // (the alertdialog pattern — same as the removal card in App).
  let deleteTrigger = $state<HTMLButtonElement | null>(null);
  // Where focus goes after a confirmed delete: the header's New agent button
  // (the deleted row's own buttons unmount with it).
  let newAgentButton = $state<HTMLButtonElement | null>(null);
  let deleteErr = $state('');
  let deletingBusy = $state(false);
  let handledInitial = '';

  $effect(() => {
    void roster.refresh();
    void listWards().then((r) => { wards = r?.wards.map((w) => w.name) ?? []; });
  });
  $effect(() => {
    if (initialEdit && initialEdit !== handledInitial) {
      handledInitial = initialEdit;
      void openEdit(initialEdit);
    }
  });
  $effect(() => {
    if (deleting) deleteDialog?.showModal();
  });

  function openCreate() {
    loadErr = '';
    editing = null;
    mode = 'create';
  }

  async function openEdit(name: string) {
    loadErr = '';
    const res = await getAgent(name);
    if (!res.ok) {
      loadErr = `${res.code}: ${res.error}`;
      return;
    }
    editing = res.data;
    mode = 'edit';
  }

  async function onSaved() {
    mode = 'list';
    editing = null;
    await roster.refresh();
  }

  function askDelete(agent: AgentEntry, trigger: HTMLButtonElement) {
    deleteErr = '';
    deleteTrigger = trigger;
    deleting = agent;
  }

  function closeDelete() {
    if (deletingBusy) return;
    deleteDialog?.close();
    deleting = null;
    void tick().then(() => deleteTrigger?.focus());
  }

  async function confirmDelete() {
    if (!deleting || deletingBusy) return;
    deletingBusy = true;
    const name = deleting.name;
    const res = await deleteAgent(name);
    deletingBusy = false;
    if (!res.ok) {
      deleteErr = `${res.code}: ${res.error}`;
      return;
    }
    deleteDialog?.close();
    deleting = null;
    await roster.refresh();
    await tick();
    newAgentButton?.focus();
  }

  function workspaceLabel(a: AgentEntry): string {
    if (a.ward) return `ward:${a.ward}`;
    if (a.folder) return `folder:${a.folder}`;
    return 'run dir';
  }
</script>

<section class="agents-hub" aria-label="Agents">
  {#if mode === 'create' || mode === 'edit'}
    <AgentForm initial={editing} {wards} onsaved={() => void onSaved()} oncancel={() => { mode = 'list'; editing = null; }} />
  {:else}
    <header class="hub-head">
      <div>
        <h1>Agents</h1>
        <p class="muted sub">Declarative YAML agents under <code>~/.zbot/agents/</code>. Each owns its folder or ward while sharing common Alaya memory.</p>
      </div>
      <button type="button" class="studio-btn primary" bind:this={newAgentButton} onclick={openCreate}>New agent</button>
    </header>

    {#if loadErr}
      <p class="banner err" role="alert">{loadErr}</p>
    {/if}

    {#if roster.loadErrors.length > 0}
      <div class="banner warn" role="status" aria-label="Agent load errors">
        <strong>{roster.loadErrors.length} agent file{roster.loadErrors.length === 1 ? '' : 's'} failed to load</strong>
        <ul>
          {#each roster.loadErrors as le (le.path)}
            <li><code>{le.path}</code> — {le.message}</li>
          {/each}
        </ul>
      </div>
    {/if}

    {#if !roster.loaded}
      <p class="muted">Loading agents…</p>
    {:else if roster.list.length === 0}
      <div class="empty studio-card">
        <h3>No agents yet</h3>
        <p class="muted">Create your first YAML agent with its own local folder or ward.</p>
        <button type="button" class="studio-btn primary" onclick={openCreate}>New agent</button>
      </div>
    {:else}
      <ul class="roster" aria-label="Configured agents">
        {#each roster.list as agent (agent.name)}
          <li class="studio-card row">
            <div class="row-main">
              <div class="row-title">
                <span class="agent-pill">${agent.name}</span>
                {#if agent.display_name && agent.display_name !== agent.name}
                  <strong>{agent.display_name}</strong>
                {/if}
                <span class="badge mono">{workspaceLabel(agent)}</span>
                {#if agent.model}<span class="badge mono">{agent.model}</span>{/if}
                {#if agent.max_steps}<span class="badge tabular">{agent.max_steps} steps</span>{/if}
              </div>
              {#if agent.description}
                <p class="muted desc">{agent.description}</p>
              {/if}
              <p class="meta muted">
                Tools: {agent.tools === undefined ? 'all' : agent.tools.length === 0 ? 'none' : agent.tools.join(', ')}
                {#if agent.compaction} · Compaction: {agent.compaction}{/if}
              </p>
            </div>
            <div class="row-actions">
              <button type="button" class="studio-btn primary" onclick={() => onstartchat(agent)}>Chat</button>
              <button type="button" class="studio-btn" onclick={() => void openEdit(agent.name)}>Configure</button>
              <button type="button" class="studio-btn danger" onclick={(e) => askDelete(agent, e.currentTarget)}>Delete</button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</section>

{#if deleting}
  <dialog bind:this={deleteDialog} class="confirm-card" role="alertdialog" aria-labelledby="del-agent-title" aria-describedby="del-agent-desc" oncancel={(e) => { e.preventDefault(); closeDelete(); }}>
    <h3 id="del-agent-title">Delete ${deleting.name}?</h3>
    <p id="del-agent-desc" class="muted">This removes <code>{deleting.name}.yaml</code> from disk. Existing sessions and ward/folder files stay untouched.</p>
    {#if deleteErr}<p role="alert">{deleteErr}</p>{/if}
    <div class="confirm-actions">
      <button type="button" class="cancel" disabled={deletingBusy} onclick={closeDelete}>Cancel</button>
      <button type="button" class="danger" disabled={deletingBusy} onclick={() => void confirmDelete()}>Delete agent</button>
    </div>
  </dialog>
{/if}

<style>
  .agents-hub { height: 100%; overflow-y: auto; padding: var(--ds-space-6) clamp(1rem, 4vw, 2.5rem); display: grid; gap: var(--ds-space-4); align-content: start; max-width: 60rem; margin: 0 auto; width: 100%; }
  .hub-head { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--ds-space-4); padding-bottom: var(--ds-space-3); border-bottom: 1px solid var(--ds-color-border-subtle); }
  .hub-head h1 { font-size: 1.25rem; font-weight: 600; letter-spacing: -0.02em; }
  .sub { font-size: var(--ds-font-nav); margin-top: 2px; }
  .banner { padding: var(--ds-space-3) var(--ds-space-4); border-radius: 8px; font-size: var(--ds-font-nav); display: grid; gap: var(--ds-space-1); }
  .banner.err { background: var(--ds-color-danger-soft); color: var(--ds-color-danger-text); }
  .banner.warn { border: 1px solid var(--ds-color-warning); background: var(--ds-color-surface); }
  .banner ul { margin: 0; padding-left: 1.2rem; display: grid; gap: 2px; }
  .empty { padding: var(--ds-space-8) var(--ds-space-4); text-align: center; display: grid; gap: var(--ds-space-3); justify-items: center; }
  .roster { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-3); }
  .row { padding: var(--ds-space-4); display: flex; align-items: flex-start; justify-content: space-between; gap: var(--ds-space-4); flex-wrap: wrap; }
  .row-main { display: grid; gap: 6px; min-width: 0; flex: 1; }
  .row-title { display: flex; align-items: center; gap: var(--ds-space-2); flex-wrap: wrap; }
  .desc { font-size: var(--ds-font-nav); line-height: 1.45; }
  .meta { font-size: var(--ds-font-caption); }
  .row-actions { display: flex; gap: var(--ds-space-2); flex-shrink: 0; }
</style>
