<script lang="ts">
  import { tick } from 'svelte';
  import { X, Bot, BookOpen, Settings, CalendarClock, Brain, MessageSquare, ChevronDown, Plus } from '@lucide/svelte';
  import AgentMark from '../shared/ui/AgentMark.svelte';
  import type { Sessions, SessionGroups } from '../entities/session/session.svelte';
  import type { AgentRoster } from '../entities/agent/agents.svelte';
  import type { AgentEntry } from '../shared/api/client';

  let {
    sessions, roster, activeAgentName = '', rail = false, inDrawer = false, splitWidth = 0, ontoggle, onselect, onstartAgent, onnewchat, onagents, onskills, onsettings, onschedules, onmemory, current = 'chat',
  }: {
    sessions: Sessions; roster?: AgentRoster; activeAgentName?: string; rail?: boolean; inDrawer?: boolean; splitWidth?: number;
    /** The main area's view — the matching nav row is marked current (aria-current="page"). */
    current?: 'chat' | 'agents' | 'skills' | 'schedules' | 'memory';
    ontoggle: () => void;
    onselect: (id: string) => void;
    onstartAgent?: (agent: AgentEntry) => Promise<string | undefined>; onnewchat: (ward?: string) => Promise<string | undefined>; onagents?: () => void;
    onskills: () => void; onsettings: () => void; onschedules: () => void; onmemory: () => void;
  } = $props();

  let creating = $state(false);
  let choosing = $state(false);
  let chatActions = $state<HTMLDivElement>();
  let newChatButton = $state<HTMLButtonElement>();
  let agentChoices = $state<HTMLDivElement>();
  const choicesId = $derived(inDrawer ? 'new-chat-choices-drawer' : 'new-chat-choices');
  const agentsHeadingId = $derived(inDrawer ? 'drawer-agents-heading' : 'sidebar-agents-heading');
  const split = $derived(splitWidth > 0);
  const groups = $derived<SessionGroups>(sessions.groups);
  const wardDefault = $derived(sessions.active?.is_warden && roster?.wardAgents.find((agent) => agent.ward === sessions.active?.ward && agent.ward_default));
  let agentExpanded = $state<Record<string, boolean>>({});
  const knownAgentNames = $derived(new Set(roster?.wardAgents.map((agent) => agent.name) ?? []));
  const agentLabelCounts = $derived.by(() => {
    const counts = new Map<string, number>();
    for (const agent of roster?.wardAgents ?? []) {
      const label = agentName(agent);
      counts.set(label, (counts.get(label) ?? 0) + 1);
    }
    return counts;
  });
  const otherAgentConversations = $derived(
    [...groups.byAgent.entries()].filter(([agent]) => !knownAgentNames.has(agent)).flatMap(([, chats]) => chats),
  );

  function agentName(agent: AgentEntry): string {
    return agent.display_name?.trim() || agent.name;
  }

  function agentLabel(name: string, handle: string): string {
    return (agentLabelCounts.get(name) ?? 0) > 1 ? `${name} ($${handle})` : name;
  }

  function timeHint(iso: string): string {
    const ms = Date.now() - new Date(iso).getTime();
    if (Number.isNaN(ms)) return '';
    const mins = Math.floor(ms / 60_000);
    if (mins < 1) return 'now';
    if (mins < 60) return `${mins}m ago`;
    const hours = Math.floor(mins / 60);
    if (hours < 24) return `${hours}h ago`;
    return `${Math.floor(hours / 24)}d ago`;
  }
  // Rail tooltips (2.2): ONE fixed-position tooltip rendered outside the
  // scrolling list (the list clips overflow). Shows while the control is
  // hovered (hover-capable pointers) OR focused — tracked separately, so
  // the pointer leaving never hides a focused control's tooltip — and is
  // itself hoverable (WCAG 1.4.13: a short grace lets the pointer cross
  // the gap onto it). Escape dismisses it for that control until the
  // pointer leaves or the control blurs. The focused control names itself
  // (aria-label) and points at the tooltip (aria-describedby).
  const tipTexts = new Map<string, string>();
  // Each control's tooltip position, recorded when it was entered or
  // focused — the shown tooltip always sits by the control it describes,
  // also when the pointer leaves a hovered control and the FOCUSED one's
  // tooltip returns.
  let tipPos = $state(new Map<string, { x: number; y: number }>());
  let hoverKey = $state<string | null>(null);
  let focusKey = $state<string | null>(null);
  /** Controls whose tooltip Escape dismissed — until the pointer leaves them or they blur/re-focus. */
  let dismissed = $state(new Set<string>());
  let overTip = $state(false);
  let leaveTimer: ReturnType<typeof setTimeout> | null = null;
  // The shown tooltip: the hovered control's, else the focused control's —
  // whichever is not dismissed. Escape dismisses the SHOWN one; a second
  // Escape dismisses the next in line, never re-arming the first.
  const tipKey = $derived.by<string | null>(() => {
    if (hoverKey && !dismissed.has(hoverKey)) return hoverKey;
    if (focusKey && !dismissed.has(focusKey)) return focusKey;
    return null;
  });
  const tipAt = $derived(tipKey ? tipPos.get(tipKey) ?? null : null);
  function showTip(key: string, text: string, el: HTMLElement) {
    if (!rail) return;
    tipTexts.set(key, text);
    const r = el.getBoundingClientRect();
    tipPos.set(key, { x: r.right + 8, y: r.top + r.height / 2 });
  }
  function rearm(key: string) {
    if (!dismissed.has(key)) return;
    const next = new Set(dismissed);
    next.delete(key);
    dismissed = next;
  }
  function enterTip(key: string, text: string, el: HTMLElement) {
    if (leaveTimer !== null) { clearTimeout(leaveTimer); leaveTimer = null; }
    rearm(key);
    showTip(key, text, el);
    hoverKey = key;
  }
  function leaveTip(key: string) {
    // Grace period: the pointer may move onto the tooltip itself.
    if (leaveTimer !== null) clearTimeout(leaveTimer);
    leaveTimer = setTimeout(() => {
      leaveTimer = null;
      if (!overTip && hoverKey === key) { hoverKey = null; rearm(key); }
    }, 120);
  }
  function blurTip(key: string) {
    if (focusKey === key) focusKey = null;
    rearm(key);
  }
  // Escape dismisses a shown tooltip wherever focus is (WCAG 1.4.13) —
  // the listener lives on the window only while a tooltip is visible.
  $effect(() => {
    if (!tipKey) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape') return;
      event.preventDefault();
      if (tipKey) dismissed = new Set([...dismissed, tipKey]);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });
  // Hide the tooltip when the rail is expanded.
  $effect(() => {
    if (!rail) {
      hoverKey = null; focusKey = null; dismissed = new Set(); overTip = false;
      if (leaveTimer !== null) { clearTimeout(leaveTimer); leaveTimer = null; }
    }
  });
  function tipAttrs(key: string, text: string) {
    if (!rail) return {};
    return {
      'aria-describedby': tipKey === key ? 'rail-tip' : undefined,
      onpointerenter: (e: PointerEvent) => {
        if (e.pointerType !== 'mouse') return;
        enterTip(key, text, e.currentTarget as HTMLElement);
      },
      onpointerleave: () => { if (hoverKey === key) leaveTip(key); },
      onfocus: (e: FocusEvent) => {
        rearm(key); showTip(key, text, e.currentTarget as HTMLElement); focusKey = key;
      },
      onblur: () => blurTip(key),
    };
  }

  async function toggleChatChoices() {
    choosing = !choosing;
    if (!choosing) return;
    await tick();
    agentChoices?.querySelector('button')?.focus();
  }

  function closeChatChoices(event: PointerEvent | FocusEvent) {
    const next = event.type === 'focusout' ? (event as FocusEvent).relatedTarget : event.target;
    if (choosing && next instanceof Node && !chatActions?.contains(next)) choosing = false;
  }

  function onChoiceKey(event: KeyboardEvent) {
    if (!choosing || !chatActions?.contains(document.activeElement)) return;
    if (event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      choosing = false;
      newChatButton?.focus();
      return;
    }
    const options = Array.from(agentChoices?.querySelectorAll('button') ?? []);
    const index = options.indexOf(document.activeElement as HTMLButtonElement);
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    event.preventDefault();
    const offset = event.key === 'ArrowDown' ? 1 : -1;
    const next = index === -1 ? (offset > 0 ? 0 : options.length - 1) : (index + offset + options.length) % options.length;
    options[next]?.focus();
  }

  async function startNewChat(agent?: AgentEntry, ward?: string) {
    if (creating) return;
    choosing = false;
    if (agent) agentExpanded[agent.name] = true;
    creating = true;
    try {
      if (agent) await onstartAgent?.(agent);
      else {
        const owner = await onnewchat(ward);
        if (owner) agentExpanded[owner] = true;
      }
    } finally {
      creating = false;
      await tick();
      // A successful launch moves focus to the conversation. Return focus
      // to the launcher when creation failed and the picker has closed.
      if (!document.activeElement || document.activeElement === document.body) newChatButton?.focus();
    }
  }
</script>


{#snippet mainNavigation()}
  <div class="nav-footer">
    {#if split || rail || current !== 'chat'}
      <button {...tipAttrs('chats', 'Chats')} class="nav-row" onclick={() => { if (rail) ontoggle(); onselect(sessions.activeId); }} aria-label="Chats" aria-current={current === 'chat' ? 'page' : undefined}><MessageSquare size={15} aria-hidden="true" /><span>Chats</span></button>
    {/if}
    {#if onagents}
      <button {...tipAttrs('agents', 'Agents')} class="nav-row" onclick={onagents} aria-label="Agents" aria-current={current === 'agents' ? 'page' : undefined} title={rail ? undefined : 'Agents'}><Bot size={15} aria-hidden="true" /><span>Agents</span></button>
    {/if}
    <button {...tipAttrs('skills', 'Skills')} class="nav-row" onclick={onskills} aria-label="Skills" aria-current={current === 'skills' ? 'page' : undefined} title={rail ? undefined : 'Skills'}><BookOpen size={15} aria-hidden="true" /><span>Skills</span></button>
    <button {...tipAttrs('schedules', 'Schedules')} class="nav-row" onclick={onschedules} aria-label="Schedules" aria-current={current === 'schedules' ? 'page' : undefined} title={rail ? undefined : 'Schedules'}><CalendarClock size={15} aria-hidden="true" /><span>Schedules</span></button>
    <button {...tipAttrs('memory', 'Memory')} class="nav-row" onclick={onmemory} aria-label="Memory" aria-current={current === 'memory' ? 'page' : undefined} title={rail ? undefined : 'Memory'}><Brain size={15} aria-hidden="true" /><span>Memory</span></button>
    <button {...tipAttrs('settings', 'Settings')} class="nav-row" onclick={onsettings} aria-label="Settings" title={rail ? undefined : 'Settings'}><Settings size={15} aria-hidden="true" /><span>Settings</span></button>
  </div>
{/snippet}

{#snippet agentConversation(chat: SessionGroups['unassigned'][number])}
  <li>
    <button class="session child" class:active={sessions.activeId === chat.id}
      aria-current={sessions.activeId === chat.id ? 'true' : undefined} onclick={() => onselect(chat.id)}>
      <span class="meta"><span class="name">{chat.title || 'New chat'}</span></span>
      <span class="sub">{timeHint(chat.updated_at)}</span>
      {#if chat.run === 'running'}<span class="live-dot" role="img" aria-label="working"></span>{/if}
    </button>
  </li>
{/snippet}

<nav class="sidebar" class:rail class:split class:destination-only={current !== 'chat'} aria-label="Workspace navigation"
  style:grid-template-columns={split ? `${splitWidth}px minmax(0, 1fr)` : undefined}>
  <div class="brand-row">
    <span class="wordmark" aria-hidden="true">K<span class="brand-text">arta</span></span>
    <span class="sr-only">Karta</span>
    {#if inDrawer}
      <button class="icon-button collapse-left" onclick={ontoggle} aria-label="Close navigation" title="Close navigation"><X size={16} /></button>
    {/if}
  </div>

  {#if split}{@render mainNavigation()}{/if}
  {#if current === 'chat' && !rail}
  <div class="conversation-sidebar" id={split ? 'left-sidebar' : undefined}>
    <div class="chat-tools">
      <p class="chat-title">Chats</p>
      <div class="chat-shortcuts" role="group" aria-label="Chat shortcuts">
        <div class="chat-actions" bind:this={chatActions!} onfocusout={closeChatChoices}>
          <button type="button" class="chat-shortcut new-chat-button" bind:this={newChatButton!}
            onclick={toggleChatChoices} disabled={creating} aria-expanded={choosing} aria-controls={choosing ? choicesId : undefined}>
            <Plus size={15} aria-hidden="true" />
            <span>New chat</span>
            <span class="chat-agent-chevron"><ChevronDown size={14} aria-hidden="true" /></span>
          </button>
          {#if choosing}
            <div class="chat-agent-choices" id={choicesId} role="group" aria-label="Choose an agent" bind:this={agentChoices}>
              <button type="button" onclick={() => void startNewChat()}><MessageSquare size={15} aria-hidden="true" /> No agent</button>
              {#if wardDefault}
                <button type="button" onclick={() => void startNewChat(undefined, wardDefault ? wardDefault.ward : undefined)}>
                  <AgentMark label={agentName(wardDefault)} /><span class="choice-name">Use ward default · {agentName(wardDefault)}</span>
                </button>
              {/if}
              {#each roster?.wardAgents ?? [] as agent (agent.name)}
                {@const name = agentName(agent)}
                {@const label = agentLabel(name, agent.name)}
                <button type="button" onclick={() => void startNewChat(agent)} title={label}>
                  <AgentMark label={name} /><span class="choice-name">{label}<span class="sub"> · {agent.ward}</span></span>
                </button>
              {/each}
            </div>
          {/if}
        </div>
        {#if groups.chat}
          <button type="button" class="chat-shortcut quick-chat-button" aria-current={!activeAgentName && sessions.activeId === groups.chat.id ? 'true' : undefined} onclick={() => onselect(groups.chat!.id)}>
            <MessageSquare size={15} aria-hidden="true" /><span>Quick Chat</span>
          </button>
        {/if}
      </div>
    </div>
  <ul class="sessions" aria-label="Sessions">
    {#if !rail && roster}
      <li class="agents-group">
        <div class="group-label">
          <h2 id={agentsHeadingId}>Agents</h2>
          {#if onagents}
            <button type="button" class="group-action" onclick={onagents} aria-label="Manage agents" title="Manage agents">+</button>
          {/if}
        </div>
        <ul class="group" aria-labelledby={agentsHeadingId}>
          {#each roster.wardAgents as ag (ag.name)}
            {@const chats = groups.byAgent.get(ag.name) ?? []}
            {@const expanded = typeof agentExpanded[ag.name] === 'boolean' ? agentExpanded[ag.name] : activeAgentName === ag.name}
            {@const name = agentName(ag)}
            {@const label = agentLabel(name, ag.name)}
            {@const historyId = `${inDrawer ? 'drawer' : 'sidebar'}-agent-history-${ag.name}`}
            <li>
              <button
                type="button"
                class="session agent-row"
                class:active={activeAgentName === ag.name}
                aria-label={`Chats with ${label}`}
                title={label}
                aria-expanded={expanded}
                aria-controls={expanded ? historyId : undefined}
                onclick={() => (agentExpanded[ag.name] = !expanded)}
              >
                <AgentMark label={name} />
                <span class="meta">
                  <span class="name">{label}</span>
                  {#if chats.length}
                    <span class="sub">{chats.length} {chats.length === 1 ? 'chat' : 'chats'}</span>
                  {:else if ag.description}
                    <span class="sub">{ag.description}</span>
                  {/if}
                </span>
                <span class="agent-chevron" class:expanded aria-hidden="true"><ChevronDown size={14} /></span>
              </button>
              {#if expanded}
                {#if chats.length}
                  <ul class="group agent-conversations" id={historyId} aria-label={`Chats with ${label}`}>
                    {#each chats as chat (chat.id)}
                      {@render agentConversation(chat)}
                    {/each}
                  </ul>
                {:else}
                  <p class="empty agent-history-empty" id={historyId}>No chats yet</p>
                {/if}
              {/if}
            </li>
          {:else}
            <li class="empty">No ward agents yet</li>
          {/each}
        </ul>
      </li>
    {/if}

    {#if groups.unassigned.length || otherAgentConversations.length}
    <li class="other-chats" aria-labelledby="other-chats"><p class="group-label" id="other-chats">Other chats</p>
    <ul class="group">
      {#each otherAgentConversations as conversation (conversation.id)}
        {@render agentConversation(conversation)}
      {/each}
      {#each groups.unassigned as s (s.id)}
        {@const title = s.title || (s.is_warden ? s.id.replace(/^ward-/, '') : `Chat ${s.id.slice(0, 8)}`)}
          <li>
            <button class="session" class:active={sessions.activeId === s.id} aria-current={sessions.activeId === s.id ? 'true' : undefined} onclick={() => onselect(s.id)} title={title}>
              <span class="meta"><span class="name">{title}</span><span class="sub">{timeHint(s.updated_at)}</span></span>
              {#if s.run === 'running'}<span class="live-dot" role="img" aria-label="working"></span>{/if}
            </button>
          </li>
      {/each}
    </ul></li>
    {/if}
  </ul>

  </div>
  {/if}

  {#if !split}{@render mainNavigation()}{/if}
  {#if rail && tipKey && tipAt}
    <span
      id="rail-tip"
      role="tooltip"
      class="rail-tip"
      style:left={`${tipAt.x}px`}
      style:top={`${tipAt.y}px`}
      onpointerenter={() => { overTip = true; if (leaveTimer !== null) { clearTimeout(leaveTimer); leaveTimer = null; } }}
      onpointerleave={() => { overTip = false; const key = hoverKey; hoverKey = null; if (key) rearm(key); }}
    >{tipTexts.get(tipKey) ?? ''}</span>
  {/if}
</nav>

<svelte:window onkeydown={onChoiceKey} onpointerdown={closeChatChoices} />

<style>
  .sidebar { background: var(--ds-color-sidebar); height: 100%; display: flex; flex-direction: column; padding: var(--ds-space-3) var(--ds-space-2); font-size: var(--ds-font-nav); min-height: 0; }
  .sidebar.split { display: grid; grid-template-rows: auto minmax(0, 1fr); padding: 0; }
  .split .brand-row { grid-area: 1 / 1; padding: var(--ds-space-3) var(--ds-space-4); }
  .split .nav-footer { grid-area: 2 / 1; display: flex; flex-direction: column; border: 0; padding: var(--ds-space-2); }
  .split .nav-footer .nav-row[aria-label='Settings'] { margin-block-start: auto; }
  .conversation-sidebar { display: flex; flex-direction: column; flex: 1; min-width: 0; min-height: 0; }
  .split .conversation-sidebar { grid-area: 1 / 2 / 3 / 3; background: var(--ds-color-surface); border-inline-end: 1px solid var(--ds-color-border-subtle); border-inline-start: 1px solid var(--ds-color-border); padding: var(--ds-space-3) var(--ds-space-2); }
  .chat-tools { display: grid; grid-template-columns: minmax(0, 1fr); padding: var(--ds-space-2); gap: var(--ds-space-3); }
  .chat-title { font-size: var(--ds-font-dialog); font-weight: var(--ds-weight-heading); letter-spacing: var(--ds-tracking-heading); }
  .chat-shortcuts { display: grid; grid-auto-rows: 1fr; gap: var(--ds-space-1); }
  .chat-actions { position: relative; min-width: 0; }
  .chat-shortcut {
    display: flex; align-items: center; gap: var(--ds-space-2); width: 100%; height: 100%; min-height: var(--ds-control-standard);
    padding: var(--ds-space-1) var(--ds-space-2); text-align: start; font-size: var(--ds-font-nav); font-weight: 500;
    border: 1px solid transparent; border-radius: var(--ds-radius-control);
  }
  .chat-shortcut > :global(svg) { flex: none; }
  .new-chat-button { background: var(--ds-color-surface-raised); border-color: var(--ds-color-border); padding-block: 0; padding-inline-end: 0; }
  .chat-shortcut:hover, .new-chat-button[aria-expanded='true'], .quick-chat-button[aria-current='true'] { background: var(--ds-color-hover); }
  .quick-chat-button[aria-current='true'] { font-weight: var(--ds-weight-semibold); }
  .chat-agent-chevron { margin-inline-start: auto; align-self: stretch; display: grid; place-items: center; min-inline-size: var(--ds-control-standard); color: var(--ds-color-muted); }
  .chat-agent-choices { position: absolute; z-index: 24; inset: calc(100% + var(--ds-space-1)) 0 auto; display: grid; gap: 2px; max-block-size: min(18rem, 46vh); overflow: auto; padding: var(--ds-space-1); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); background: var(--ds-color-surface-raised); box-shadow: var(--ds-shadow-popover); }
  .chat-agent-choices button { display: flex; align-items: center; gap: var(--ds-space-2); min-height: var(--ds-control-standard); padding: var(--ds-space-1) var(--ds-space-2); text-align: start; border-radius: var(--ds-radius-control); }
  .chat-agent-choices button:focus-visible { outline-offset: -2px; }
  .chat-agent-choices .choice-name { min-width: 0; overflow-wrap: anywhere; }
  .chat-agent-choices :global(.agent-mark) { width: 24px; height: 24px; font-size: var(--ds-font-caption); }
  .sidebar:not(.rail, .split) { border-right: 1px solid var(--ds-color-border-subtle); }
  .brand-row { display: flex; justify-content: space-between; align-items: center; min-height: var(--ds-control-standard); padding: 0 var(--ds-space-2); margin-bottom: var(--ds-space-2); }
  .wordmark { font-size: var(--ds-font-dialog); font-weight: 600; letter-spacing: -0.03em; }
  :is(.split, .destination-only) .wordmark { display: flex; align-items: center; font-size: 1.3rem; }
  :is(.split, .destination-only) .wordmark::before { content: ''; width: 22px; height: 22px; margin-inline-end: var(--ds-space-2); background: var(--ds-color-accent-text); clip-path: polygon(0 0, 30% 0, 30% 45%, 76% 0, 100% 0, 60% 46%, 100% 100%, 69% 100%, 44% 66%, 30% 80%, 30% 100%, 0 100%); }
  .sessions { flex: 1; min-height: 0; overflow-y: auto; overscroll-behavior: contain; display: grid; gap: var(--ds-space-2); align-content: start; margin: 0; padding: 0; list-style: none; }
  .agent-row { margin-block: var(--ds-space-1); }
  .agent-row .name { font-weight: var(--ds-weight-semibold); }
  .agent-chevron { display: inline-flex; flex: none; transform: rotate(-90deg); color: var(--ds-color-muted); }
  .agent-chevron.expanded { transform: none; }
  .group.agent-conversations { padding-inline-start: var(--ds-space-6); }
  .group { display: grid; gap: 2px; margin: 0; padding: 0; list-style: none; }
  .group-label { display: flex; align-items: center; justify-content: space-between; padding: var(--ds-space-3) var(--ds-space-2) var(--ds-space-1); color: var(--ds-color-muted); font-size: var(--ds-font-caption); font-weight: 600; text-transform: uppercase; letter-spacing: 0.06em; margin: 0; }
  .group-label h2 { font: inherit; margin: 0; }
  .group-action { display: inline-grid; place-items: center; width: 24px; height: 24px; border-radius: 4px; color: var(--ds-color-muted); font-size: 0.95rem; line-height: 1; }
  .group-action:hover { background: var(--ds-color-hover); color: var(--ds-color-text); }
  .session { display: flex; align-items: center; gap: var(--ds-space-2); width: 100%; text-align: left; padding: 6px var(--ds-space-2); min-height: var(--ds-control-standard); font-weight: 400; border-radius: 6px; cursor: pointer; border: 1px solid transparent; }
  .live-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--ds-color-success); flex-shrink: 0; }
  .session.active { background: var(--ds-color-hover); }
  .session.active .name { font-weight: var(--ds-weight-semibold); }
  .meta { display: grid; gap: 1px; min-width: 0; flex: 1; }
  .name { font-size: var(--ds-font-nav); font-weight: 500; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
  .sub { font-size: var(--ds-font-caption); color: var(--ds-color-muted); overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
  .empty { padding: var(--ds-space-1) var(--ds-space-2); font-size: var(--ds-font-caption); color: var(--ds-color-muted); margin: 0; list-style: none; }
  .agent-history-empty { padding-inline-start: var(--ds-space-8); }
  .session.child { min-height: 30px; padding: .2rem .5rem; }
  .session.child .name { font-size: var(--ds-font-nav); }
  .session.child .sub { font-size: var(--ds-font-caption); }
  .nav-footer { display: grid; gap: 2px; padding-top: var(--ds-space-2); border-top: 1px solid var(--ds-color-border-subtle); }
  .nav-row { display: flex; align-items: center; gap: var(--ds-space-2); padding: 6px var(--ds-space-2); width: 100%; text-align: left; min-height: var(--ds-control-standard); border-radius: 6px; font-weight: 500; color: var(--ds-color-muted); }
  .destination-only .nav-footer { flex: 1; display: flex; flex-direction: column; border: 0; }
  :is(.destination-only, .split) .nav-row { min-height: var(--ds-control-standard); font-size: var(--ds-font-control); }
  .destination-only .nav-row[aria-label='Settings'] { margin-block-start: auto; }
  .nav-row[aria-current='page'] {
    background: color-mix(in oklch, var(--ds-color-hover) 90%, var(--ds-color-text));
    color: var(--ds-color-text);
    font-weight: var(--ds-weight-semibold);
  }
  .nav-row span, .session .meta { flex: 1; }
  @media (hover: hover) {
    .session:hover { background: var(--ds-color-hover); }
    .nav-row:not([aria-current]):hover { background: var(--ds-color-hover); color: var(--ds-color-text); }
  }

  .rail { padding: var(--ds-space-3) var(--ds-space-1); }
  .rail .brand-text, .rail .nav-row span { display: none; }
  .rail .brand-row { justify-content: center; padding: 0; }
  .rail .nav-footer { display: flex; flex: 1; flex-direction: column; }
  .rail .nav-row { justify-content: center; padding: var(--ds-space-2) 0; }
  .rail .nav-row[aria-current='page'] :global(svg) { stroke-width: 2.75; }
  .rail .nav-row[aria-label='Settings'] { margin-block-start: auto; }
  /* The rail tooltip: fixed (the list scrolls and clips); hoverable but never focusable. */
  .rail-tip { position: fixed; transform: translateY(-50%); z-index: 20; cursor: default; max-width: min(20rem, 60vw); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; padding: 2px 8px; border-radius: 6px; border: 1px solid var(--ds-color-border); background: var(--ds-color-surface); color: var(--ds-color-text); font-size: 0.75rem; box-shadow: var(--ds-shadow-tooltip); }
</style>
