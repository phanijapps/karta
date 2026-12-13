<script lang="ts">
  import { tick } from 'svelte';
  import { clearChat, deleteWardSession, type AgentEntry } from '../shared/api/client';
  import { PanelLeft, PanelRight, Sun, Moon, Trash2 } from '@lucide/svelte';
  import Sidebar from './Sidebar.svelte';
  import ContextPanel from './ContextPanel.svelte';
  import Chat from '../features/chat-stream/Chat.svelte';
  import AgentsHub from '../features/agents/AgentsHub.svelte';
  import Schedules from '../features/schedules/Schedules.svelte';
  import Wards from '../features/wards/Wards.svelte';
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
  let sessionAgentNames = $state<Record<string, string>>({});
  const activeAgent = $derived.by<AgentEntry | null>(() => {
    const name = sessionAgentNames[sessions.activeId];
    return name ? (agentRoster.byName(name) ?? null) : null;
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
  let removeButton = $state<HTMLButtonElement>();
  let removalError = $state('');
  let removing = $state(false);
  // Any ordinary research session — bound or not. A New Research shell that
  // never entered a ward used to fall back to "clear the conversation",
  // which left the session itself behind forever (the daemon protected
  // unbound sessions too; corrected in delete-ward-sessions, 2026-12-01).
  const canDeleteSession = $derived(sessions.isResearch && !sessions.active?.is_warden);
  $effect(() => { removalDialog?.showModal(); });

  function askRemoval() {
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
  let view = $state<'chat' | 'agents' | 'schedules' | 'wards' | 'memory'>('chat');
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
    const generation = ++routeGeneration;
    const path = window.location.pathname;
    let id = 'default';
    if (path === '/agents' || path === '/schedules' || path === '/wards' || path === '/memory') {
      routePending = false;
      routeError = '';
      view = path.slice(1) as 'agents' | 'schedules' | 'wards' | 'memory';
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
        routeError = sessions.rosterError ? 'Could not load sessions. Check that the daemon is running and reload.' : 'Research session not found.';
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
      : !routeError && view === 'chat' && activeAgent
        ? `$${activeAgent.name} | Karta`
        : !routeError && view === 'chat' && sessions.isResearch
          ? `${sessions.active?.title || 'Research'} | Karta`
          : 'Karta';
  });
  const suppressChatChrome = $derived(view === 'memory' || view === 'agents');
  const tracks = $derived(gridTracks(suppressChatChrome ? { ...layout.view, effRight: 'closed', rightW: 0 } : layout.view));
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
    const observer = new ResizeObserver((entries) => {
      const entry = entries.at(-1);
      if (entry) layout.setViewport(entry.contentRect.width);
    });
    observer.observe(root);
    return () => observer.disconnect();
  });
  /** Focus recovery (design.md): when a user action collapses or closes
   *  a docked panel that holds focus, focus moves to its header toggle
   *  once the DOM has updated. The drawers restore it themselves. */
  function recoverFocus(panelId: string, toggle: HTMLButtonElement | undefined, change: () => void) {
    const inside = !!document.getElementById(panelId)?.contains(document.activeElement);
    change();
    if (inside) void tick().then(() => toggle?.focus());
  }
  function onToggleLeft() { recoverFocus('left-sidebar', leftToggle, layout.toggleLeft); }
  function onToggleRight() { recoverFocus('right-sidebar', rightToggle, layout.toggleRight); }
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
    if (event.metaKey === event.ctrlKey) return; // neither, or both
    if (removal || document.querySelector('dialog[open]')) return;
    const target = event.target as HTMLElement | null;
    if (target?.isContentEditable) return;
    if (event.code === 'KeyB' && !event.shiftKey) { event.preventDefault(); onToggleLeft(); }
    else if (event.code === 'KeyB' && event.shiftKey) { event.preventDefault(); recoverFocus('left-sidebar', leftToggle, layout.toggleLeftHidden); }
    else if (event.code === 'KeyJ' && !event.shiftKey && !suppressChatChrome) { event.preventDefault(); onToggleRight(); }
  }
  async function showSession(id: string) { routeGeneration++; routePending = false; routeError = ''; layout.drawer = null; view = 'chat'; writePath(sessionPath(id)); await sessions.select(id); await tick(); main.focus(); }
  /** A ward row (expanded or rail): the rail expands, the entity opens
   *  the ward and activates its last session. */
  async function showWard(ward: string) {
    const generation = ++routeGeneration;
    if (layout.view.effLeft === 'rail') layout.expandLeft();
    layout.drawer = null;
    view = 'chat';
    await sessions.selectWard(ward, () => generation === routeGeneration);
    if (generation !== routeGeneration) return;
    routePending = false;
    routeError = '';
    writePath(sessionPath(sessions.activeId));
    await tick();
    main.focus();
  }
  async function showAgents(editName = '') { routeGeneration++; routePending = false; routeError = ''; editAgentName = editName; writePath('/agents'); layout.drawer = null; view = 'agents'; void agentRoster.refresh(); await tick(); main.focus(); }
  async function startAgentChat(agent: AgentEntry) {
    routeGeneration++;
    routePending = false;
    routeError = '';
    layout.drawer = null;
    if (await sessions.newResearch()) {
      sessionAgentNames = { ...sessionAgentNames, [sessions.activeId]: agent.name };
      modelOverrideSession = '';
      view = 'chat';
      writePath(sessionPath(sessions.activeId));
      await tick();
      main.focus();
    }
  }
  async function showSchedules() { routeGeneration++; routePending = false; routeError = ''; writePath('/schedules'); layout.drawer = null; view = 'schedules'; await tick(); main.focus(); }
  async function showWards() { routeGeneration++; routePending = false; routeError = ''; writePath('/wards'); layout.drawer = null; view = 'wards'; await tick(); main.focus(); }
  async function showMemory() { routeGeneration++; routePending = false; routeError = ''; writePath('/memory'); layout.drawer = null; view = 'memory'; await tick(); main.focus(); }
  async function wardDeleted(name: string) {
    const activeRemoved = await sessions.deletedWardLocally(name);
    if (activeRemoved) await showSession('default');
  }
  let settingsSection = $state<'Appearance' | 'Advanced'>('Appearance');
  async function openSettings(section: 'Appearance' | 'Advanced' = 'Appearance') { settingsSection = section; layout.drawer = null; await tick(); settings = true; }
</script>

<svelte:window onkeydown={onShortcut} onpopstate={onHistory} />
<a class="skip-link" href="#workspace">{view === 'memory' ? 'Skip to Memory' : 'Skip to conversation'}</a>
<div class="workspace" bind:this={workspace!} class:dragging style:grid-template-columns={tracks}>
  {#if layout.view.effLeft === 'expanded' || layout.view.effLeft === 'rail'}
    <div class="left-panel" id="left-sidebar">
      <Sidebar {sessions} roster={agentRoster} activeAgentName={activeAgent?.name ?? ''} current={view} rail={layout.view.effLeft === 'rail'} ontoggle={onToggleLeft} onselect={showSession} onselectWard={showWard} onstartAgent={(a) => void startAgentChat(a)} onagents={() => void showAgents()} onsettings={() => void openSettings()} onschedules={showSchedules} onwards={showWards} onmemory={showMemory} />
      {#if layout.view.effLeft === 'expanded'}
        <SplitHandle side="left" label="Resize left sidebar" controls="left-sidebar" value={layout.view.leftW} min={layout.view.leftRange[0]} max={layout.view.leftRange[1]} onchange={layout.setLeftWidth} onreset={layout.resetLeftWidth} ondrag={(d) => (dragging = d)} />
      {/if}
    </div>
  {/if}
  <div class="main-column">
    <header class="workspace-header">
      <button class="icon-button" bind:this={leftToggle!} onclick={onToggleLeft} aria-label="Toggle left sidebar" title={`Toggle left sidebar (${mod}B · ${shift}B hides)`} aria-expanded={layout.leftExpanded} aria-controls={layout.view.effLeft !== 'closed' ? 'left-sidebar' : undefined}><PanelLeft size={18} strokeWidth={1.6} /></button>
      <div class="header-model">{#if !suppressChatChrome}<ModelPicker id="header-model" label="Header model" bind:value={sessions.model} onchoose={() => (modelOverrideSession = sessions.activeId)} />{/if}</div>
      <div class="header-actions">{#if view === 'chat' && !routeError && !routePending}<button class="icon-button" bind:this={removeButton!} onclick={askRemoval} aria-label={canDeleteSession ? 'Delete session' : 'Clear conversation'} title={canDeleteSession ? 'Delete session' : 'Clear conversation'}><Trash2 size={17} strokeWidth={1.6} /></button>{/if}<button class="icon-button" onclick={appearance.toggleScheme} aria-label={appearance.resolved === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}>{#if appearance.resolved === 'dark'}<Sun size={17} />{:else}<Moon size={17} />{/if}</button>{#if !suppressChatChrome && !routeError && !routePending}<button class="icon-button" bind:this={rightToggle!} onclick={onToggleRight} aria-label="Toggle right sidebar" title={`Toggle right sidebar (${mod}J)`} aria-expanded={layout.rightExpanded} aria-controls={layout.view.effRight !== 'closed' ? 'right-sidebar' : undefined}><PanelRight size={18} strokeWidth={1.6} /></button>{/if}</div>
    </header>
    <main id="workspace" bind:this={main!} tabindex="-1">
      {#if routePending}<div class="route-error" role="status">Loading session…</div>{:else if routeError}<div class="route-error" role="alert"><p>{routeError}</p><button onclick={() => void showSession('default')}>Open Quick Chat</button></div>{:else if view === 'agents'}<AgentsHub roster={agentRoster} initialEdit={editAgentName} onstartchat={(a) => void startAgentChat(a)} />{:else if view === 'schedules'}<Schedules onopenSession={() => void showSession(sessions.activeId)} />{:else if view === 'wards'}<Wards ondeleted={wardDeleted} />{:else if view === 'memory'}<Memory onopenSession={showSession} sessionKnown={(id) => sessions.knows(id)} onregistry={() => void openSettings('Advanced')} />{:else}<Chat {sessions} roster={agentRoster} {activeAgent} onconfigureAgent={(n) => void showAgents(n)} modelOverrideFor={modelOverrideSession} onresearch={layout.openRight} />{/if}
    </main>
  </div>
  {#if !suppressChatChrome && !routeError && !routePending && layout.view.effRight === 'docked'}
    <div class="right-panel" id="right-sidebar">
      <ContextPanel {sessions} {layout} onclose={onToggleRight} />
      <SplitHandle side="right" label="Resize right context panel" controls="right-sidebar" value={layout.view.rightW} min={layout.view.rightRange[0]} max={layout.view.rightRange[1]} onchange={layout.setRightWidth} onreset={layout.resetRightWidth} ondrag={(d) => (dragging = d)} />
    </div>
  {/if}
</div>
{#if layout.drawer === 'left'}<Modal label="Workspace navigation" kind="left" onclose={() => (layout.drawer = null)}><div id="left-sidebar" class="drawer-content"><Sidebar {sessions} roster={agentRoster} activeAgentName={activeAgent?.name ?? ''} current={view} inDrawer ontoggle={() => (layout.drawer = null)} onselect={showSession} onselectWard={showWard} onstartAgent={(a) => void startAgentChat(a)} onagents={() => void showAgents()} onsettings={() => void openSettings()} onschedules={showSchedules} onwards={showWards} onmemory={showMemory} /></div></Modal>{:else if layout.drawer === 'right' && !suppressChatChrome && !routeError && !routePending}<Modal label="Session context" kind="right" onclose={() => (layout.drawer = null)}><div id="right-sidebar" class="drawer-content"><ContextPanel {sessions} {layout} inDrawer onclose={() => (layout.drawer = null)} /></div></Modal>{/if}
{#if removal}
  <dialog bind:this={removalDialog} class="confirm-card" role="alertdialog" aria-labelledby={removal.deleteSession ? 'removal-title' : undefined} aria-label={removal.deleteSession ? undefined : 'Clear conversation'} aria-describedby="removal-description" oncancel={(event) => { event.preventDefault(); closeRemoval(); }}>
    <h3 id="removal-title">{removal.deleteSession ? 'Delete this session?' : 'Clear this conversation?'}</h3>
    <p id="removal-description" class="muted">{removal.deleteSession
      ? `“${removal.title}”, its messages, and all its execution history will be permanently deleted. Ward files and other sessions will stay.`
      : 'All messages in this session will be permanently deleted from your local database. This cannot be undone.'}</p>
    {#if removalError}<p role="alert">{removalError}</p>{/if}
    <div class="confirm-actions">
      <button class="cancel" disabled={removing} onclick={closeRemoval}>Cancel</button>
      <button class="danger" disabled={removing} onclick={confirmRemoval}>{removal.deleteSession ? 'Delete session' : 'Clear everything'}</button>
    </div>
  </dialog>
{/if}
{#if settings}<Settings {appearance} initialSection={settingsSection} onopenAgents={() => void showAgents()} onclose={() => settings = false} />{/if}

<style>
  /* The tracks come from the layout store (inline): 260/48/0 left, 320/0 right, the centre minmax(0, 1fr). */
  .workspace { height: 100dvh; display: grid; background: var(--ds-color-background); color: var(--ds-color-text); }
  @media (prefers-reduced-motion: no-preference) { .workspace:not(.dragging) { transition: grid-template-columns 160ms ease-out; } }
  .workspace.dragging { cursor: col-resize; user-select: none; }
  .left-panel, .right-panel, .main-column { min-width: 0; min-height: 0; }
  .left-panel, .right-panel { position: relative; }
  .main-column { display: flex; flex-direction: column; }
  .workspace-header { display: flex; align-items: center; gap: var(--ds-space-2); height: 48px; flex-shrink: 0; padding: 0 var(--ds-space-4); border-bottom: 1px solid var(--ds-color-border-subtle); }
  .header-model { display: flex; align-items: center; gap: var(--ds-space-1); min-width: 0; }
  .header-actions { margin-left: auto; display: flex; gap: var(--ds-space-1); }
  main { flex: 1; min-height: 0; outline: none; }
  .route-error { padding: var(--ds-space-6); }
  .drawer-content { height: 100%; }
  @media (max-width: 767px) { .workspace-header { padding: 0 var(--ds-space-2); } }
</style>
