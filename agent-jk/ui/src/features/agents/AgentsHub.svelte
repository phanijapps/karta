<script lang="ts">
  import { tick } from 'svelte';
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import AgentMark from '../../shared/ui/AgentMark.svelte';
  import { deleteAgent, getAgent, type AgentDetail, type AgentEntry } from '../../shared/api/client';
  import type { AgentRoster } from '../../entities/agent/agents.svelte';
  import AgentForm from './AgentForm.svelte';
  import WardLocations from './WardLocations.svelte';
  let showLocations = $state(false);

  let {
    roster,
    initialEdit = '',
    onstartchat,
  }: {
    roster: AgentRoster;
    initialEdit?: string;
    onstartchat: (agent: AgentEntry) => void;
  } = $props();

  let mode = $state<'list' | 'edit'>('list');
  let creating = $state(false);
  let selectedName = $state('');
  const selected = $derived(roster.wardAgents.find((agent) => agent.name === selectedName));
  let rosterList = $state<HTMLUListElement>();
  let detailHeading = $state<HTMLHeadingElement>();
  let editing = $state<AgentDetail | null>(null);
  let loadErr = $state('');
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
    newAgentButton?.focus();
    creating = true;
  }

  async function openEdit(name: string) {
    await roster.refresh();
    if (!roster.wardAgents.some((agent) => agent.name === name)) return;
    loadErr = '';
    const res = await getAgent(name);
    if (!res.ok) {
      loadErr = `${res.code}: ${res.error}`;
      return;
    }
    editing = res.data;
    mode = 'edit';
  }

  async function onSaved(saved: AgentDetail) {
    const wasCreating = creating;
    creating = false;
    if (wasCreating) selectedName = '';
    mode = 'list';
    editing = null;
    await roster.refresh();
    if (wasCreating) await focusRow(saved.name);
  }

  async function focusRow(name: string) {
    await tick();
    const row = Array.from(rosterList?.querySelectorAll<HTMLButtonElement>('button[data-agent]') ?? [])
      .find((button) => button.dataset.agent === name);
    (row ?? newAgentButton)?.focus();
  }

  async function openDetails(agent: AgentEntry) {
    selectedName = agent.name;
    await tick();
    detailHeading?.focus();
  }

  function closeDetails() {
    const name = selectedName;
    selectedName = '';
    void focusRow(name);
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
    selectedName = '';
    await roster.refresh();
    await tick();
    newAgentButton?.focus();
  }

  function workspaceLabel(a: AgentEntry): string {
    if (a.folder) return `folder:${a.folder}`;
    return 'run dir';
  }
</script>

<section class="workspace-page" aria-label="Agents">
  {#if mode === 'edit'}
    <AgentForm initial={editing} onsaved={(agent) => void onSaved(agent)} oncancel={() => { mode = 'list'; editing = null; }} />
  {:else}
    <header class="workspace-page-head">
      <h1>Agents</h1>
      <div class="header-actions">
        <button type="button" class="studio-btn" onclick={() => { showLocations = true; }}>Ward locations</button>
        <button type="button" class="studio-btn primary" bind:this={newAgentButton} onclick={openCreate}>Create agent</button>
      </div>
    </header>

    {#if loadErr}
      <p class="banner err" role="alert">{loadErr}</p>
    {/if}

    {#if roster.unavailable}
      <div class="banner err"><p role="alert">Could not load agents.</p><button class="studio-btn" type="button" disabled={roster.loading} onclick={() => void roster.refresh()}>Retry</button></div>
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

    {#if selected}
      <section class="detail studio-card" aria-labelledby="agent-details-title">
        <button type="button" class="directory-back" onclick={closeDetails}><ChevronLeft size={16} /> All agents</button>
        <div class="detail-title">
          <AgentMark label={selected.display_name || selected.name} />
          <div><h2 id="agent-details-title" tabindex="-1" bind:this={detailHeading!}>{selected.display_name || selected.name}</h2>
            <p class="mono muted">${selected.name}</p>
          </div>
        </div>
        {#if selected.description}<p>{selected.description}</p>{/if}
        <p class="muted detail-meta">{workspaceLabel(selected)}
          {#if selected.model} · <span class="mono">{selected.model}</span>{/if}
        </p>
        <div class="row-actions">
          <button type="button" class="studio-btn primary" onclick={() => selected && onstartchat(selected)}>Chat</button>
          <button type="button" class="studio-btn" onclick={() => void openEdit(selectedName)}>Configure</button>
          <button type="button" class="studio-btn danger" onclick={(e) => selected && askDelete(selected, e.currentTarget)}>Delete</button>
        </div>
      </section>
    {:else if !roster.loaded && !roster.unavailable}
      <p class="muted">Loading agents…</p>
    {:else if roster.wardAgents.length === 0 && !roster.unavailable}
      <div class="empty studio-card">
        <h3>No agents yet</h3>
      </div>
    {:else if roster.wardAgents.length > 0}
      <ul class="directory-list" aria-label="Configured agents" bind:this={rosterList!}>
        {#each roster.wardAgents as agent (agent.name)}
          <li class="directory-line">
            <button type="button" class="directory-row" data-agent={agent.name} aria-labelledby={`agent-name-${agent.name}${agent.description ? ` agent-purpose-${agent.name}` : ''}`} aria-describedby={`agent-meta-${agent.name}`} onclick={() => void openDetails(agent)}>
              <AgentMark label={agent.display_name || agent.name} />
              <span class="directory-label">
                <strong id={`agent-name-${agent.name}`}>{agent.display_name || agent.name}</strong>
                {#if agent.description}<span class="directory-description" id={`agent-purpose-${agent.name}`}>{agent.description}</span>{/if}
                <span class="directory-meta muted" id={`agent-meta-${agent.name}`}><code>${agent.name}</code>{#if agent.ward} · {agent.ward}{/if}{#if agent.model} · {agent.model}{/if}</span>
              </span>
              <ChevronRight size={16} />
            </button>
            <div class="row-actions">
              <button type="button" class="studio-btn" aria-label={`Chat with ${agent.display_name || agent.name}`} onclick={() => onstartchat(agent)}>Chat</button>
              <button type="button" class="studio-btn" aria-label={`Configure ${agent.display_name || agent.name}`} onclick={() => void openEdit(agent.name)}>Configure</button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</section>

{#if creating}
  <AgentForm onsaved={(agent) => void onSaved(agent)} oncancel={() => (creating = false)} />
{/if}

{#if deleting}
  <dialog bind:this={deleteDialog} class="confirm-card" role="alertdialog" aria-labelledby="del-agent-title" aria-describedby="del-agent-desc" oncancel={(e) => { e.preventDefault(); closeDelete(); }}>
    <h3 id="del-agent-title">Delete ${deleting.name}?</h3>
    <p id="del-agent-desc" class="muted">This removes <code>{deleting.name}.yaml</code> from disk. Existing sessions and workspace files stay untouched.</p>
    {#if deleteErr}<p role="alert">{deleteErr}</p>{/if}
    <div class="confirm-actions">
      <button type="button" class="cancel" disabled={deletingBusy} onclick={closeDelete}>Cancel</button>
      <button type="button" class="danger" disabled={deletingBusy} onclick={() => void confirmDelete()}>Delete agent</button>
    </div>
  </dialog>
{/if}

{#if showLocations}<WardLocations onclose={() => { showLocations = false; }} />{/if}

<style>
  .header-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--ds-space-2); }
  .banner { padding: var(--ds-space-3) var(--ds-space-4); border-radius: 8px; font-size: var(--ds-font-nav); display: grid; gap: var(--ds-space-1); }
  .banner.err { background: var(--ds-color-danger-soft); color: var(--ds-color-danger-text); }
  .banner.warn { border: 1px solid var(--ds-color-warning); background: var(--ds-color-surface); }
  .banner ul { margin: 0; padding-left: 1.2rem; display: grid; gap: 2px; }
  .empty { padding: var(--ds-space-8) var(--ds-space-4); text-align: center; display: grid; gap: var(--ds-space-3); justify-items: center; }
  .directory-line .row-actions { padding-inline-end: var(--ds-space-2); }
  .directory-line .row-actions button { background: transparent; border-color: transparent; }
  .directory-line .row-actions button:hover { background: var(--ds-color-hover); }
  .detail { padding: var(--ds-space-4); display: grid; gap: var(--ds-space-3); overflow-wrap: anywhere; }
  .detail-title { display: flex; align-items: center; gap: var(--ds-space-3); }
  .detail-meta { font-size: var(--ds-font-caption); }
  @media (max-width: 43rem) {
    .directory-line { display: grid; gap: 0; padding-block-end: var(--ds-space-2); }
    .directory-line .row-actions { padding-inline-start: var(--ds-space-2); }
  }
  .row-actions { display: flex; gap: var(--ds-space-2); flex-shrink: 0; }
</style>
