<script lang="ts">
  import { tick } from 'svelte';
  import { clearChat, deleteWardSession, type AgentEntry } from '../shared/api/client';
  import { PanelLeft, PanelRight, Ellipsis } from '@lucide/svelte';
  import Sidebar from './Sidebar.svelte';
  import ContextPanel from './ContextPanel.svelte';
  import Chat from '../features/chat-stream/Chat.svelte';
  import AgentsHub from '../features/agents/AgentsHub.svelte';
  import Skills from '../features/skills/Skills.svelte';
  import Schedules from '../features/schedules/Schedules.svelte';
  import Memory from '../features/memory/Memory.svelte';
  import Settings from '../features/settings/Settings.svelte';
  import Modal from '../shared/ui/Modal.svelte';
  import SplitHandle from '../shared/ui/SplitHandle.svelte';
  import { createSessions } from '../entities/session/session.svelte';
  import { createAgentRoster } from '../entities/agent/agents.svelte';
  import { createLayout } from './layout.svelte';
  import { createAppearance } from './appearance.svelte';
  import { createPreferences } from './preferences.svelte';
  import { gridTracks } from './layout-rules';
  import ModelPicker from '../shared/ui/ModelPicker.svelte';
  const sessions = createSessions();
  const agentRoster = createAgentRoster();
  const activeAgent = $derived.by<AgentEntry | null>(() => {
    const name = sessions.active?.agent;
    return agentRoster.wardAgents.find((agent) => agent.name === name) ?? null;
  });
  let editAgentName = $state('');
  // The SESSION the person last chose a header model in ("" = none): an
  // explicit choice overrides the agent's pin for THAT chat only, so a new
  // chat with the same agent starts from its pin again.
  let modelOverrideSession = $state('');
  // First paint at the right breakpoint: the viewport is read once
  // synchronously (no SSR), then MEASURED by the ResizeObserver below.
  const layout = createLayout();
  layout.setViewport(window.innerWidth);
  const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform);
  const mod = isMac ? '⌘' : 'Ctrl+';
  const shift = isMac ? '⇧⌘' : 'Ctrl+Shift+';
  let settings = $state(false);
  let removal = $state<{ id: string; title: string; deleteSession: boolean } | null>(null);
  let removalDialog = $state<HTMLDialogElement>();
  let removeButton = $state<HTMLElement>();
  let chatActions = $state<HTMLDetailsElement>();
  let workRequest = $state<{ key: string; trigger: HTMLButtonElement }>();
  let modelStatus = $state<'loading' | 'failed' | 'empty' | 'ready'>('loading');
  let removalError = $state('');
  let removing = $state(false);
  const canDeleteSession = $derived(sessions.isResearch && !sessions.active?.is_warden);
  $effect(() => { removalDialog?.showModal(); });

  function dismissChatActions(event: FocusEvent) {
    if (chatActions && event.relatedTarget instanceof Node && !chatActions.contains(event.relatedTarget)) chatActions.open = false;
  }
  function askRemoval() {
    if (chatActions) chatActions.open = false;
    removalError = '';
    removal = { id: sessions.activeId, title: sessions.active?.title ?? 'Untitled session', deleteSession: canDeleteSession };
  }
  function closeRemoval() {
    if (removing) return;
    removalDialog?.close();
    removal = null;
    void tick().then(() => removeButton?.focus());
  }
  async function confirmRemoval() {
    const target = removal;
    if (!target || removing) return;
    removing = true;
    if (target.deleteSession) {
      const result = await deleteWardSession(target.id);
      removing = false;
      if (!result.ok) { removalError = result.error; return; }
      void sessions.deletedLocally(target.id);
      if (sessions.activeId === 'default') writePath('/', true);
    } else {
      const ok = await clearChat(target.id);
      removing = false;
      if (!ok) { removalError = 'Could not confirm that the conversation was cleared.'; return; }
      sessions.clearedLocally(target.id);
    }
    closeRemoval();
  }
  const workspaceViews = { '/agents': 'agents', '/skills': 'skills', '/schedules': 'schedules', '/memory': 'memory' } as const;
  type WorkspaceView = (typeof workspaceViews)[keyof typeof workspaceViews];
  let view = $state<'chat' | WorkspaceView>('chat');
  let routeError = $state('');
  let routePending = $state(true);
  let routeReady = false;
  let routeGeneration = 0;

  function sessionPath(id: string) {
    return id === 'default' ? '/' : `/research/${encodeURIComponent(id)}`;
  }
  function writePath(path: string, replace = false) {
    if (window.location.pathname === path) return;
    if (replace) history.replaceState(history.state, '', path);
    else history.pushState(null, '', path);
  }
  async function restoreRoute() {
    workRequest = undefined;
    const generation = ++routeGeneration;
    const path = window.location.pathname.replace(/^\/wards\/?$/, '/');
    if (path !== window.location.pathname) writePath(path, true);
    let id = 'default';
    if (Object.hasOwn(workspaceViews, path)) {
      routePending = false;
      routeError = '';
      view = workspaceViews[path as keyof typeof workspaceViews];
      return;
    }
    if (path !== '/') {
      routePending = true;
      const match = /^\/research\/([^/]+)\/?$/.exec(path);
      try { id = match ? decodeURIComponent(match[1]) : ''; } catch { id = ''; }
      const result = id ? await sessions.findResearch(id, () => generation === routeGeneration) : 'missing';
      if (generation !== routeGeneration) return;
      if (result !== 'found') {
        routePending = false;
        routeError = result === 'unavailable' || sessions.rosterError ? 'Could not load sessions. Check that the daemon is running and reload.' : 'Research session not found.';
        view = 'chat';
        return;
      }
    }
    routeError = '';
    view = 'chat';
    await sessions.select(id);
    if (generation !== routeGeneration) return;
    routePending = false;
  }
  $effect(() => {
    let cancelled = false;
    const initialGeneration = routeGeneration;
    void agentRoster.refresh();
    void sessions.load().then(() => {
      if (cancelled) return;
      routeReady = true;
      if (routeGeneration === initialGeneration) void restoreRoute();
    });
    return () => { cancelled = true; };
  });
  function onHistory() { if (routeReady) void restoreRoute(); }
  $effect(() => {
    document.title = view === 'agents'
      ? 'Agents | Karta'
      : view === 'skills' ? 'Skills | Karta'
      : !routeError && view === 'chat' && activeAgent
        ? `$${activeAgent.name} | Karta`
        : !routeError && view === 'chat' && sessions.isResearch
          ? `${sessions.active?.title || 'Research'} | Karta`
          : 'Karta';
  });
  const suppressChatChrome = $derived(view !== 'chat');
  const navigationWidth = 158;
  const standaloneNav = $derived(view !== 'chat' && layout.view.effLeft === 'expanded');
  const splitNav = $derived(view === 'chat' && layout.view.effLeft === 'expanded'
    && layout.view.leftMax >= layout.view.leftW + navigationWidth);
  const tracks = $derived(gridTracks({
    ...layout.view,
    leftW: standaloneNav ? navigationWidth : layout.view.leftW + (splitNav ? navigationWidth : 0),
    rightW: suppressChatChrome ? 0 : layout.view.rightW,
  }));
  // Browser-only SPA (no SSR): the appearance store reads the OS scheme
  // synchronously so the first paint matches it instead of flashing.
  const appearance = createAppearance();
  // The daemon remembers the preferred layout + appearance (ui-preferences):
  // loads once at start, saves on change. Nothing to bind — its effects run.
  createPreferences(layout, appearance);
  let main: HTMLElement;
  let workspace: HTMLElement;
  let leftToggle: HTMLButtonElement;
  let rightToggle = $state<HTMLButtonElement>();
  // A separator drag suspends the grid's width transition (the panel
  // must follow the pointer exactly).
  let dragging = $state(false);
  // The viewport is MEASURED on the stable workspace root (ResizeObserver
  // in an effect, disconnected on teardown) and only ever feeds the
  // derived widths — never the preferred state.
  $effect(() => {
    const root = workspace;
    layout.setViewport(root.clientWidth);
    let resizeFrame = 0;
    const observer = new ResizeObserver((entries) => {
      const entry = entries.at(-1);
      if (!entry) return;
      // Apply track changes outside the observer delivery. WebKit can
      // report a resize loop when docking changes another observed box.
      cancelAnimationFrame(resizeFrame);
      resizeFrame = requestAnimationFrame(() => layout.setViewport(entry.contentRect.width));
    });
    observer.observe(root);
    return () => {
      observer.disconnect();
      cancelAnimationFrame(resizeFrame);
    };
  });
  /** Focus recovery (design.md): when a user action collapses or closes
   *  a docked panel that holds focus, focus moves to its header toggle
   *  once the DOM has updated. The drawers restore it themselves. */
  function recoverFocus(panelId: string, toggle: HTMLButtonElement | undefined, change: () => void) {
    const inside = !!document.getElementById(panelId)?.contains(document.activeElement);
    change();
    if (inside) void tick().then(() => toggle?.focus());
  }
  function onToggleLeft() { recoverFocus('left-panel-frame', leftToggle, layout.toggleLeft); }
  function closeWork() {
    const trigger = workRequest?.trigger;
    if (layout.drawer === 'right') layout.drawer = null;
    else if (layout.view.effRight === 'docked') layout.toggleRight();
    workRequest = undefined;
    if (trigger) void tick().then(() => trigger.focus({ preventScroll: true }));
  }
  function onToggleRight() {
    if (workRequest && layout.rightExpanded) closeWork();
    else recoverFocus('right-sidebar', rightToggle, layout.toggleRight);
  }
  function viewWork(key: string, trigger: HTMLButtonElement) {
    workRequest = { key, trigger };
    if (layout.view.wideR) layout.openRight();
    else layout.drawer = 'right';
  }
  function modelSetup() {
    if (modelStatus === 'failed') window.dispatchEvent(new Event('karta:models-refreshed'));
    else if (modelStatus === 'empty') void openSettings('Providers');
    else if (modelStatus === 'ready') document.getElementById('header-model')?.click();
  }
  /** Shortcuts (design.md "Shortcuts", G1 F6): exact chords — ⌘/Ctrl+B
   *  left expanded ↔ rail, ⇧⌘/Ctrl+Shift+B hide ↔ show, ⌘/Ctrl+J right
   *  docked ↔ closed. Exactly ONE of ⌘/Ctrl (never both); skipped for an
   *  event already handled, an IME composition, a held (repeated) key,
   *  Alt chords, an open <dialog> (the drawers, Settings) or the clear
   *  confirmation, or a rich-text editor (contenteditable owns its chords
   *  — plain inputs and the composer do not: the composer's own
   *  Enter/Escape handling has no chord). Otherwise preventDefault
   *  (Ctrl+J is "downloads" in browsers). */
  function onShortcut(event: KeyboardEvent) {
    if (event.defaultPrevented || event.isComposing || event.repeat || event.altKey) return;
    if (event.key === 'Escape' && chatActions?.open && chatActions.contains(document.activeElement)) {
      event.preventDefault();
      chatActions.open = false;
      removeButton?.focus();
      return;
    }
    if (event.key === 'Escape' && workRequest && layout.view.effRight === 'docked'
        && document.getElementById('right-sidebar')?.contains(document.activeElement)) {
      event.preventDefault();
      closeWork();
      return;
    }
    if (event.metaKey === event.ctrlKey) return; // neither, or both
    if (removal || document.querySelector('dialog[open]')) return;
    const target = event.target as HTMLElement | null;
    if (target?.isContentEditable) return;
    if (event.code === 'KeyB' && !event.shiftKey) { event.preventDefault(); onToggleLeft(); }
    else if (event.code === 'KeyB' && event.shiftKey) { event.preventDefault(); recoverFocus('left-panel-frame', leftToggle, layout.toggleLeftHidden); }
    else if (event.code === 'KeyJ' && !event.shiftKey && !suppressChatChrome) { event.preventDefault(); onToggleRight(); }
  }
  async function showSession(id: string) { workRequest = undefined; routeGeneration++; routePending = false; routeError = ''; layout.drawer = null; view = 'chat'; writePath(sessionPath(id)); await sessions.select(id); await tick(); main.focus(); }
  async function showAgents(editName = '') { chatLaunchError = ''; routeGeneration++; routePending = false; routeError = ''; editAgentName = editName; writePath('/agents'); layout.drawer = null; view = 'agents'; void agentRoster.refresh(); await tick(); main.focus(); }
  let startingConversation = false;
  let chatLaunchError = $state('');
  async function startConversation(agent?: AgentEntry, ward?: string) {
    if (startingConversation) return;
    startingConversation = true;
    chatLaunchError = '';
    const generation = ++routeGeneration;
    try {
      if (await sessions.newChat(agent?.name, () => generation === routeGeneration, ward)) {
        routePending = false;
        routeError = '';
        layout.drawer = null;
        modelOverrideSession = '';
        workRequest = undefined;
        view = 'chat';
        writePath(sessionPath(sessions.activeId));
        await tick();
        main.focus();
        return sessions.active?.agent;
      } else if (generation === routeGeneration) {
        chatLaunchError = sessions.sendError;
      }
    } finally {
      startingConversation = false;
    }
  }
  async function openScheduleHistory(id: string) {
    const generation = ++routeGeneration;
    const result = await sessions.findResearch(id, () => generation === routeGeneration);
    if (generation !== routeGeneration) return 'cancelled' as const;
    if (result === 'found') { await showSession(id); return 'found' as const; }
    return result;
  }
  async function showSkills() { routeGeneration++; routePending = false; routeError = ''; writePath('/skills'); layout.drawer = null; view = 'skills'; await tick(); main.focus(); }
  async function showSchedules() { routeGeneration++; routePending = false; routeError = ''; writePath('/schedules'); layout.drawer = null; view = 'schedules'; await tick(); main.focus(); }
  async function showMemory() { routeGeneration++; routePending = false; routeError = ''; writePath('/memory'); layout.drawer = null; view = 'memory'; await tick(); main.focus(); }
  let settingsSection = $state<'Appearance' | 'Advanced' | 'Providers'>('Appearance');
  async function openSettings(section: 'Appearance' | 'Advanced' | 'Providers' = 'Appearance') { settingsSection = section; layout.drawer = null; await tick(); settings = true; }
</script>

<svelte:window onkeydown={onShortcut} onpopstate={onHistory} />
<a class="skip-link" href="#workspace">{view === 'memory' ? 'Skip to Memory' : view === 'skills' ? 'Skip to Skills' : 'Skip to conversation'}</a>
<div class="workspace" bind:this={workspace!} class:dragging style:grid-template-columns={tracks}>
  {#if layout.view.effLeft === 'expanded' || layout.view.effLeft === 'rail'}
    <div class="left-panel" id="left-panel-frame">
      <div class="sidebar-region" id={splitNav ? undefined : 'left-sidebar'}>
      <Sidebar {sessions} roster={agentRoster} activeAgentName={activeAgent?.name ?? ''} current={view} rail={layout.view.effLeft === 'rail'} splitWidth={splitNav ? navigationWidth : 0} ontoggle={onToggleLeft} onselect={showSession} onstartAgent={startConversation} onnewchat={(ward) => startConversation(undefined, ward)} onagents={() => void showAgents()} onsettings={() => void openSettings()} onskills={showSkills} onschedules={showSchedules} onmemory={showMemory} />
      </div>
      {#if layout.view.effLeft === 'expanded' && !standaloneNav}
        <SplitHandle side="left" label="Resize left sidebar" controls="left-sidebar" value={layout.view.leftW} min={layout.view.leftRange[0]} max={layout.view.leftRange[1]} onchange={layout.setLeftWidth} onreset={layout.resetLeftWidth} ondrag={(d) => (dragging = d)} />
      {/if}
    </div>
  {/if}
  <div class="main-column">
    <header class="workspace-header" class:thread-header={view === 'chat' && !routePending && !routeError}>
      <button class="icon-button" bind:this={leftToggle!} onclick={onToggleLeft} aria-label="Toggle left sidebar" title={`Toggle left sidebar (${mod}B · ${shift}B hides)`} aria-expanded={layout.leftExpanded} aria-controls={layout.view.effLeft !== 'closed' ? 'left-sidebar' : undefined}><PanelLeft size={18} strokeWidth={1.6} /></button>
      {#if view === 'chat' && !routePending && !routeError}
        <div class="thread-heading">
          <strong>{sessions.activeId === 'default' ? 'Quick Chat' : sessions.active?.title || 'New chat'}</strong>
          {#if activeAgent}<span>{activeAgent.display_name || activeAgent.name}</span>{/if}
        </div>
      {/if}
      <div class="header-model">{#if !suppressChatChrome}<ModelPicker id="header-model" label="Header model" bind:value={sessions.model} onchoose={() => (modelOverrideSession = sessions.activeId)} onstatus={(status) => (modelStatus = status)} />{/if}</div>
      <div class="header-actions">{#if view === 'chat' && !routeError && !routePending}<details class="chat-actions" bind:this={chatActions} onfocusout={dismissChatActions}>
        <summary class="icon-button" bind:this={removeButton} aria-label="Conversation actions"><Ellipsis size={18} /></summary>
        <button class="chat-action" onclick={askRemoval}>{canDeleteSession ? 'Delete session' : 'Clear conversation'}</button>
      </details>{/if}{#if !suppressChatChrome && !routeError && !routePending}<button class="icon-button" bind:this={rightToggle!} onclick={onToggleRight} aria-label="Toggle right sidebar" title={`Toggle right sidebar (${mod}J)`} aria-expanded={layout.rightExpanded} aria-controls={layout.view.effRight !== 'closed' ? 'right-sidebar' : undefined}><PanelRight size={18} strokeWidth={1.6} /></button>{/if}</div>
    </header>
    <main id="workspace" bind:this={main!} tabindex="-1">
      {#if view === 'agents' && chatLaunchError}<p class="route-error" role="alert">{chatLaunchError}</p>{/if}
      {#if routePending}<div class="route-error" role="status">Loading session…</div>{:else if routeError}<div class="route-error" role="alert"><p>{routeError}</p><button onclick={() => void showSession('default')}>Open Quick Chat</button></div>{:else if view === 'agents'}<AgentsHub roster={agentRoster} initialEdit={editAgentName} onstartchat={(a) => void startConversation(a)} />{:else if view === 'skills'}<Skills />{:else if view === 'schedules'}<Schedules roster={agentRoster} onopenSession={openScheduleHistory} />{:else if view === 'memory'}<Memory onopenSession={showSession} sessionKnown={(id) => sessions.knows(id)} onregistry={() => void openSettings('Advanced')} />{:else}<Chat {sessions} roster={agentRoster} {activeAgent} onopenQuickChat={() => void showSession('default')} onconfigureAgent={(n) => void showAgents(n)} modelOverrideFor={modelOverrideSession} onresearch={layout.openRight} onviewwork={viewWork} {modelStatus} onmodelsetup={modelSetup} />{/if}
    </main>
  </div>
  {#if !suppressChatChrome && !routeError && !routePending && layout.view.effRight === 'docked'}
    <div class="right-panel" id="right-sidebar">
      <ContextPanel {sessions} {layout} {workRequest} onclose={onToggleRight} />
      <SplitHandle side="right" label="Resize right context panel" controls="right-sidebar" value={layout.view.rightW} min={layout.view.rightRange[0]} max={layout.view.rightRange[1]} onchange={layout.setRightWidth} onreset={layout.resetRightWidth} ondrag={(d) => (dragging = d)} />
    </div>
  {/if}
</div>
{#if layout.drawer === 'left'}<Modal label="Workspace navigation" kind="left" onclose={() => (layout.drawer = null)}><div id="left-sidebar" class="drawer-content"><Sidebar {sessions} roster={agentRoster} activeAgentName={activeAgent?.name ?? ''} current={view} inDrawer ontoggle={() => (layout.drawer = null)} onselect={showSession} onstartAgent={startConversation} onnewchat={(ward) => startConversation(undefined, ward)} onagents={() => void showAgents()} onsettings={() => void openSettings()} onskills={showSkills} onschedules={showSchedules} onmemory={showMemory} /></div></Modal>{:else if layout.drawer === 'right' && !suppressChatChrome && !routeError && !routePending}<Modal label="Session context" kind="right" onclose={closeWork}><div id="right-sidebar" class="drawer-content"><ContextPanel {sessions} {layout} {workRequest} inDrawer onclose={closeWork} /></div></Modal>{/if}
{#if removal}
  <dialog bind:this={removalDialog} class="confirm-card" role="alertdialog" aria-labelledby={removal.deleteSession ? 'removal-title' : undefined} aria-label={removal.deleteSession ? undefined : 'Clear conversation'} aria-describedby="removal-description" oncancel={(event) => { event.preventDefault(); closeRemoval(); }}>
    <h3 id="removal-title">{removal.deleteSession ? 'Delete this session?' : 'Clear this conversation?'}</h3>
    <p id="removal-description" class="muted">{removal.deleteSession
      ? `“${removal.title}”, its messages, and all its execution history will be permanently deleted. Workspace files and other conversations stay available.`
      : 'All messages in this session will be permanently deleted from your local database. This cannot be undone.'}</p>
    {#if removalError}<p role="alert">{removalError}</p>{/if}
    <div class="confirm-actions">
      <button class="cancel" disabled={removing} onclick={closeRemoval}>Cancel</button>
      <button class="danger" disabled={removing} onclick={confirmRemoval}>{removal.deleteSession ? 'Delete session' : 'Clear everything'}</button>
    </div>
  </dialog>
{/if}
{#if settings}<Settings {appearance} initialSection={settingsSection} onclose={() => settings = false} />{/if}

<style>
  /* The tracks come from the layout store (inline): 260/48/0 left, 320/0 right, the centre minmax(0, 1fr). */
  .workspace { height: 100dvh; overflow: clip; display: grid; background: var(--ds-color-background); color: var(--ds-color-text); }
  @media (prefers-reduced-motion: no-preference) { .workspace:not(.dragging) { transition: grid-template-columns 160ms ease-out; } }
  .workspace.dragging { cursor: col-resize; user-select: none; }
  .left-panel, .right-panel, .main-column { min-width: 0; min-height: 0; }
  .left-panel, .right-panel { position: relative; }
  .sidebar-region { height: 100%; }
  .main-column {
    --chat-leading-inset: max(3.25rem, calc((100% - var(--ds-measure-chat)) / 2));
    --chat-trailing-inset: max(var(--ds-space-4), calc((100% - var(--ds-measure-chat)) / 2));
    display: flex; flex-direction: column;
  }
  .workspace-header { display: flex; align-items: center; gap: var(--ds-space-2); height: 48px; flex-shrink: 0; padding: 0 var(--ds-space-4); border-bottom: 1px solid var(--ds-color-border-subtle); }
  .chat-actions { position: relative; }
  .chat-actions summary { list-style: none; cursor: pointer; }
  .chat-actions summary::-webkit-details-marker { display: none; }
  .chat-action { position: absolute; z-index: 25; inset-block-start: calc(100% + 4px); inset-inline-end: 0; padding: var(--ds-space-2) var(--ds-space-3); white-space: nowrap; border-radius: var(--ds-radius-control); background: var(--ds-color-surface-raised); box-shadow: var(--ds-shadow-popover); color: var(--ds-color-danger-text); }
  .chat-action:hover { background: var(--ds-color-danger-soft); }
  .header-model { display: flex; align-items: center; gap: var(--ds-space-1); min-width: 0; }
  .header-actions { margin-inline-start: auto; display: flex; gap: var(--ds-space-1); }
  .thread-heading { display: grid; gap: 2px; min-width: 0; flex: 1; }
  .thread-heading > * { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .thread-heading strong { font-size: var(--ds-font-control); font-weight: 650; }
  .thread-heading span { color: var(--ds-color-muted); font-size: var(--ds-font-caption); }
  .workspace-header.thread-header {
    display: grid; grid-template-columns: var(--chat-leading-inset) minmax(0, 1fr) auto auto;
    gap: 0; padding: 0;
  }
  .thread-header > .icon-button { justify-self: center; }
  .thread-header .header-model { margin-inline: var(--ds-space-1); }
  .thread-header .header-actions { margin-inline: 0 var(--ds-space-4); }
  main { flex: 1; min-height: 0; outline: none; }
  .route-error { padding: var(--ds-space-6); }
  .drawer-content { height: 100%; }
  @media (max-width: 767px) {
    .workspace-header { padding: 0 var(--ds-space-2); gap: var(--ds-space-1); }
    .workspace-header .icon-button { width: var(--ds-control-compact); }
    .thread-heading span { display: none; }
    .thread-header .header-actions { margin-inline-end: var(--ds-space-2); }
  }
</style>
