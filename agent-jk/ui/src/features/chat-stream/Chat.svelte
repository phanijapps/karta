<script module lang="ts">
  // In-memory only: keep an unfinished draft when the chat view remounts.
  const sessionDrafts = new Map<string, string>();
  const draftListeners = new Set<(session: string, text: string) => void>();
</script>

<script lang="ts">
  import { onDestroy, tick, untrack } from 'svelte';
  import { ArrowUp, Square, Brain, Sparkles, Microscope, FolderOpen, RefreshCw, Info, X, Users } from '@lucide/svelte';
  import { sendChatMessage, streamChatMessage, continueSession, steerSession, cancelSession, type AgentEntry } from '../../shared/api/client';
  import type { AgentRoster } from '../../entities/agent/agents.svelte';
  import { matchDollarPrefix, applyDollarChoice, parseLeadingDollarAgent } from './dollar-autocomplete';
  import { codeCopy } from '../../shared/markdown/code-copy';
  import DelegationSlideout from './DelegationSlideout.svelte';
  import { openDelegationTracker, parseCalls } from './steps';
  import { delegationGroups, type DelegationGroup } from './delegation-groups';
  import { renderMarkdown } from '../../shared/markdown/render';
  import type { Sessions } from '../../entities/session/session.svelte';
  import type { ChatMessage } from '../../shared/api/client';
  import { withPendingTurn, awaitingRow, PENDING_TURN_KEY } from './pending-turn';
  import { isDelegationLaunch } from './delegation';
  import { steeringDelivered } from '../../shared/sse/steering-status';
  import LiveNarration from './LiveNarration.svelte';
  import { deriveLive } from './live-activity';
  let { sessions, roster, activeAgent = null, modelOverrideFor = '', onconfigureAgent, onresearch }: {
    sessions: Sessions;
    roster?: AgentRoster;
    activeAgent?: AgentEntry | null;
    /** The agent whose pin the person overrode by choosing a header model. */
    modelOverrideFor?: string;
    onconfigureAgent?: (name: string) => void;
    onresearch?: () => void;
  } = $props();
  let draft = $state('');
  let draftSession = '';
  let alive = true;
  const acknowledgeDraft = (session: string, text: string) => {
    if (sessions.activeId === session && draft.trim() === text) draft = '';
  };
  draftListeners.add(acknowledgeDraft);
  onDestroy(() => {
    alive = false;
    draftListeners.delete(acknowledgeDraft);
    if (draftSession) sessionDrafts.set(draftSession, draft);
  });
  $effect(() => {
    const next = sessions.activeId ?? '';
    untrack(() => {
      if (next === draftSession) return;
      if (draftSession) sessionDrafts.set(draftSession, draft);
      draft = sessionDrafts.get(next) ?? '';
      draftSession = next;
    });
  });
  let sending = $state(false);
  let transcriptEl: HTMLElement;
  let composerEl: HTMLTextAreaElement;
  const steeringToReview = $derived(Object.values(sessions.timeline.steering).filter((item) => !steeringDelivered(item.status)));
  function addSteeringToDraft(text: string) {
    draft = draft ? `${draft}\n\n${text}` : text;
    composerEl?.focus();
  }
  // Live stream state (volatile view; the transcript stays the truth).
  let reasoning = $state('');
  let content = $state('');
  let streaming = $state(false);
  let thinkingOpen = $state(true);
  let announced = $state('');
  let dollarDismissed = $state(false);
  let dollarIndex = $state(0);
  const dollarMatch = $derived.by(() => {
    if (dollarDismissed || !roster) return null;
    return matchDollarPrefix(draft, roster.list);
  });
  const dollarOpen = $derived(!!dollarMatch && dollarMatch.items.length > 0);
  // Escape closes the picker for the text as typed; the next real edit to the
  // draft (even one that keeps the `$`) re-arms it — otherwise the picker
  // could never be recalled. Only a DRAFT change re-arms: writing the flag
  // inside the effect would otherwise undo the Escape that just set it.
  let dollarArmedFor = '';
  $effect(() => {
    if (dollarArmedFor !== draft) {
      dollarArmedFor = draft;
      dollarDismissed = false;
    }
  });
  $effect(() => {
    if (dollarMatch && dollarIndex >= dollarMatch.items.length) dollarIndex = 0;
  });
  function pickDollarAgent(name: string) {
    draft = applyDollarChoice(name);
    dollarDismissed = false;
    dollarIndex = 0;
    composerEl?.focus();
  }
  function requirementStatus(status: string): string {
    return status === 'evidence_attached' ? 'Evidence attached' : status.replaceAll('_', ' ');
  }
  function modelSelection(source?: string): string {
    return ({ user: 'Selected by you', ward: 'Ward setting', agent_pin: 'Agent setting', intent: 'Task assignment', inherited: 'Inherited from parent', fallback: 'Fallback' } as Record<string, string>)[source ?? ''] ?? 'Unknown';
  }
  // Continue bar (research sessions near budget).
  let budgetRemaining = $state<number | null>(null);
  let activeDollarAgent = $state('');
  // Which agent chat the person last chose a header model for (an explicit
  // override of that agent's pin; "" = no override in the current chat).

  // The session a send originated in: volatile output and the pending
  // bubble render ONLY while that session is active (switching away
  // mid-send must not leak the live exchange into another transcript).
  let sendSessionId = $state('');
  // The message of the in-flight send, shown as its own optimistic turn
  // until the durable user row lands (research writes it after intent
  // analysis — a 3s+ hole in which the thread used to show nothing).
  let pendingText = $state('');
  // Newest transcript seq when the send began: the row is "landed" only
  // past it (content alone would misread a re-sent identical message).
  let pendingAfterSeq = $state(0);
  // The live work stream (research runs): the session's Timeline SSE —
  // steps, tool calls, delegations, the analysis the moment it lands.
  // ONE stream per active session, owned by the session entity and
  // shared with the right panel (workspace-panels G1 F4): this view only
  // reads it.
  const timeline = $derived(sessions.timeline);
  const rootTelemetry = $derived.by(() => {
    const root = sessions.executions.find((execution) => execution.role === 'root');
    const id = sessions.goalPlan?.execution_id ?? root?.id;
    return (id ? timeline.executionTelemetry[id] : undefined) ?? root?.telemetry;
  });
  async function scrollToLatest() {
    await tick();
    transcriptEl?.scrollTo({ top: transcriptEl.scrollHeight });
  }
  // A new session's rows: always land on the latest.
  $effect(() => {
    sessions.messages;
    follow = true;
    void scrollToLatest();
  });
  // The live reply: follow it while it grows — but only while the reader is
  // at the bottom (scrolled up to read, the thread never yanks them back).
  // Keying on `sessions.messages` missed the streaming bubble (local state)
  // and ran before layout: in WebKitGTK, once the page was full, a new reply
  // stayed below the fold under the composer and the Thinking block with it.
  // Watching the transcript's own content, after a frame, is engine-proof.
  let follow = true;
  const atBottom = () => {
    const el = transcriptEl;
    return !!el && el.scrollHeight - el.scrollTop - el.clientHeight < 32;
  };
  const followLatest = () => {
    if (!follow || !transcriptEl) return;
    transcriptEl.scrollTop = transcriptEl.scrollHeight;
  };
  $effect(() => {
    const el = transcriptEl;
    if (!el) return;
    const onScroll = () => { follow = atBottom(); };
    el.addEventListener('scroll', onScroll, { passive: true });
    const afterFrame = () => requestAnimationFrame(() => requestAnimationFrame(followLatest));
    const mutations = new MutationObserver(afterFrame);
    mutations.observe(el, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['open'] });
    const sizes = new ResizeObserver(afterFrame);
    sizes.observe(el);
    for (const child of el.children) sizes.observe(child);
    return () => {
      el.removeEventListener('scroll', onScroll);
      mutations.disconnect();
      sizes.disconnect();
    };
  });
  // The run's latest narration (agent_step text) — the main thread's
  // live narration while the work itself fills the sidebar. Labelled
  // narration, not thought: Thinking is the model's reasoning.
  // The thread's live card reads the same Timeline frames the Work panel
  // does (one derivation, one truth): the agent's narration and tool calls
  // AS THEY HAPPEN, under the user's message — where the reader is looking.
  // Before this the thread showed a static "Running the full pipeline…"
  // while every sign of life sat in a side panel (2026-12-02).
  const liveActivity = $derived(deriveLive(timeline.events));
  // The live execution's agent, for the card's label (newest attributed frame).
  const liveAgentLabel = $derived.by<string | undefined>(() => {
    const exec = liveActivity.executionId;
    if (!exec) return undefined;
    for (let i = timeline.events.length - 1; i >= 0; i--) {
      const e = timeline.events[i];
      if (e.executionId === exec && e.agent && e.agent !== 'root') return e.agent;
    }
    return undefined;
  });
  // Research sessions show their work in the right sidebar: open it
  // (on wide screens) every time a research session becomes active (the
  // session id and the type are tracked). The callback is UNTRACKED: the
  // effect never re-runs because the layout the callback reads changed
  // (closing the panel while a research session is active stays closed).
  $effect(() => {
    sessions.activeId; // every research session activation, not just the type flip
    if (sessions.isResearch) untrack(() => onresearch?.());
  });
  // A session switch drops the previous session's stream (the entity
  // reconnects for the new one) — nothing of ours is pending at open.
  const canSend = $derived(draft.trim() !== '' && !sending);
  // The message most recently handed to a live run, shown until its row lands.
  let pendingSteer = $state('');
  $effect(() => {
    if (pendingSteer && sessions.messages.some((m) => m.role === 'user' && m.content === pendingSteer)) pendingSteer = '';
  });
  const isResearch = $derived(sessions.isResearch);
  // Turns: the transcript split at USER rows — each turn carries the
  // rows that follow (tool intents + results → steps; final assistant
  // content → answers). Children's injected user rows (delegation
  // context) are absorbed into the preceding turn so the step tree
  // nests them instead of breaking the view.
  // A turn's dialogue roles: the ROOT's tool-free assistant rows are
  // answers (the last one is THE answer); any other agent's tool-free
  // row is a sub-agent report — never in the answer style; it rides
  // the rows and surfaces through the delegation pills' slideout.
  // Rows without an agent predate attribution and read as root.
  type Turn = { key: string; user: ChatMessage | null; rows: ChatMessage[]; answers: ChatMessage[]; groups: DelegationGroup[]; live: boolean };
  const turns = $derived.by<Turn[]>(() => {
    const out: Turn[] = [];
    let cur: Turn | null = null;
    // OPEN delegations of the current turn: while one awaits its result,
    // a user row is the child's injected context and a tool-free assistant
    // row is a report — neither breaks the turn or poses as an answer.
    // Legacy rows arrive as "root" (no attribution), so position is the
    // only signal that a row belongs to a delegation.
    let open = openDelegationTracker();
    // Terminal child executions (the orphan sweep marks them interrupted;
    // finished ones are completed/failed). A delegation bound to one is
    // closed even without a result row.
    const terminalExecs = new Set(sessions.executions.filter((e) => e.finished_at || e.status === 'interrupted' || e.status === 'cancelled' || e.status === 'failed').map((e) => e.id));
    const msgs = sessions.messages;
    for (let idx = 0; idx < msgs.length; idx++) {
      const m = msgs[idx];
      if (m.role === 'assistant' && m.tool_calls) {
        open.openIntent(parseCalls(m));
        // Bind each open delegation call to the child execution that
        // follows: the next row's execution_id is the child's.
        const next = msgs[idx + 1];
        if (next?.execution_id) for (const c of parseCalls(m)) if (isDelegationLaunch(c.name)) open.bindExecution(c.id, next.execution_id);
        open.closeSettled((exec) => terminalExecs.has(exec));
      }
      if (m.role === 'user') {
        const isChildContext = (!!m.agent && m.agent !== 'root') || open.size > 0;
        if (cur && isChildContext) {
          cur.rows.push(m);
          continue;
        }
        cur = { key: m.id, user: m, rows: [], answers: [], groups: [], live: false };
        open = openDelegationTracker();
        out.push(cur);
        continue;
      }
      if (!cur) continue;
      if (m.role === 'tool' && isDelegationLaunch(m.tool_name)) open.closeResult(m);
      if (m.role === 'assistant' && !m.tool_calls && (m.content || '').trim() !== '' && (!m.agent || m.agent === 'root') && open.size === 0) cur.answers.push(m);
      else cur.rows.push(m); // tool rows, intents, and sub-agent reports (shown via the delegation pills)
    }
    // Delegation groups are derived once per turn here (not per render).
    for (const t of out) t.groups = delegationGroups(t.rows);
    // A send in flight is LIVE only as its own (optimistic or just-landed)
    // turn — never by marking the previous turn, whose narration would then
    // replay as if it answered the new message.
    const pending = sending && sessions.activeId === sendSessionId ? { text: pendingText, afterSeq: pendingAfterSeq } : null;
    return withPendingTurn(out, pending);
  });
  const pendingRow = $derived(awaitingRow(turns, sending && sessions.activeId === sendSessionId ? { text: pendingText, afterSeq: pendingAfterSeq } : null));
  // A run is LIVE for the active session when this client's send is in
  // flight (Enter → the engine's terminal) OR the engine reports a live run
  // (started from another tab, a schedule, the API). The live card is
  // gated on THIS — the whole run — not on the user row's arrival: the row
  // lands seconds before the first frame, and a card that vanished there
  // left the thread blank while the agent worked (2026-12-02).
  const runLive = $derived(sending && sessions.activeId === sendSessionId ? true : sessions.isRunning(sessions.activeId));
  // Delegation pills: one per delegate_agent call in a turn; the
  // slideout shows the chosen one. The pill keeps the focus for return.
  let openDelegation = $state<{ turn: string; callId: string } | null>(null);
  let pillTrigger = $state<HTMLButtonElement | null>(null);
  const openGroup = $derived.by<DelegationGroup | null>(() => {
    if (!openDelegation) return null;
    const want = openDelegation;
    const turn = turns.find((t) => t.key === want.turn);
    return turn ? turn.groups.find((g) => g.callId === want.callId) ?? null : null;
  });
  function showDelegation(turnKey: string, g: DelegationGroup, el: HTMLButtonElement) {
    pillTrigger = el;
    openDelegation = { turn: turnKey, callId: g.callId };
  }
  function closeDelegation() {
    openDelegation = null;
    pillTrigger?.focus();
  }
  // The run-details popover (the (i) chip): open state + the
  // trigger ref for focus return on close.
  let analysisOpen = $state(false);
  let analysisTrigger = $state<HTMLButtonElement | null>(null);
  // The goal plan, provisional progress and the original purpose are run
  // telemetry: they live in the run-details dialog, never in the main
  // content area.
  const hasRunTelemetry = $derived(
    isResearch
      && (sessions.originalResearchIntent !== undefined
        || (rootTelemetry?.model ?? '') !== ''
        || (sessions.goalPlan?.steps.length ?? 0) > 0
        || (sessions.goalProgress?.findings.length ?? 0) > 0
        || (sessions.goalProgress?.unresolved.length ?? 0) > 0),
  );
  $effect(() => {
    if (analysisOpen) void tick().then(() => document.getElementById('analysis-popover')?.focus());
  });
  async function closeAnalysis() {
    analysisOpen = false;
    await tick();
    analysisTrigger?.focus();
  }
  const ward = $derived(sessions.activeWard);

  /** The root's last narration before the answer: the latest row of the
   *  turn that carried tool calls and said something. */
  function narration(turn: Turn): string {
    for (let i = turn.rows.length - 1; i >= 0; i--) {
      const r = turn.rows[i];
      if (r.role === 'assistant' && r.tool_calls && (r.content ?? '').trim() !== '' && (!r.agent || r.agent === 'root')) return (r.content ?? '').trim();
    }
    return '';
  }

  // Steering: a research run that is already live takes the message INTO
  // the run — the engine injects it as a user turn before the next model
  // call — instead of starting a second, concurrent turn. The transcript
  // shows it like any user turn; the live rail picks it up as a frame.
  // A message typed while a run is LIVE goes INTO the run (steered: read
  // at its next model call). The roster's "running" is only the HINT for
  // the placeholder — the ENGINE is the truth: if it reports no live run
  // (409) the message falls through to a normal send, so a stale roster
  // can never misroute a turn (2026-12-01).
  async function steer(sessionId: string, text: string): Promise<boolean> {
    sessions.sendError = '';
    try {
      await steerSession(sessionId, text);
      if (sessionDrafts.get(sessionId)?.trim() === text) {
        sessionDrafts.delete(sessionId);
      }
      for (const listener of draftListeners) listener(sessionId, text);
      if (alive && sessions.activeId === sessionId) pendingSteer = text;
      // Visible confirmation: the injected row lands at the run's next
      // model call; until then show the user their message was taken.
      return true;
    } catch (e) {
      const status = (e as { status?: number }).status;
      if (status === 409) {
        if (!alive || sessions.activeId !== sessionId) return true;
        if (draft.trim() !== text) {
          sessions.sendError = 'The run ended before your instruction was sent. Review your message and send it again.';
          return true;
        }
        return false;
      }
      if (alive && sessions.activeId === sessionId) sessions.sendError = e instanceof Error ? e.message : String(e);
      return true; // a real failure: keep the draft, don't double-send
    }
  }

  async function send() {
    const rawText = draft.trim();
    if (!rawText || sending) return;
    const sessionId = sessions.activeId;
    if (sessions.isRunning(sessionId)) {
      if (await steer(sessionId, rawText)) return;
    }
    if (sessions.activeId !== sessionId) return;
    // In an explicit Agent Chat, automatically prefix `$<agent>` unless already specified.
    const parsedDollar = parseLeadingDollarAgent(rawText);
    const wireText = activeAgent && !parsedDollar ? `$${activeAgent.name} ${rawText}` : rawText;
    const dollarTarget = parsedDollar?.name ?? activeAgent?.name ?? '';
    const targetSpec = dollarTarget ? roster?.byName(dollarTarget) : undefined;
    // Model precedence for an agent run: the agent's own pin wins unless the
    // person actively chose a model in the header picker DURING THIS chat (an
    // explicit override). The picker's startup default — loaded from the
    // daemon's last-used model — is not a choice, so it must not silently
    // override the pin. One rule for every send: an explicit choice wins, then
    // the addressed agent's pin, then the picker.
    const userOverride = modelOverrideFor === sessions.activeId && sessions.model !== '';
    const sendModel = userOverride
      ? sessions.model
      : targetSpec?.model || sessions.model || '';

    sending = true;
    streaming = true;
    reasoning = '';
    content = '';
    thinkingOpen = false;
    announced = '';
    budgetRemaining = null;
    activeDollarAgent = dollarTarget;
    sessions.sendError = '';
    sendSessionId = sessionId;
    sessions.beginRun();
    draft = '';
    pendingText = rawText;
    pendingAfterSeq = sessions.messages.reduce((m, x) => Math.max(m, x.seq ?? 0), 0);
    // Lazily attach timeline SSE during active `$<agent>` runs in Quick Chat
    // (idle EventSource stays 0). A FRESH home has no `default` row until the
    // send creates it, so the events route answers 404 and EventSource gives
    // up for good — retry with a bounded backoff while the send is in flight,
    // and only while the person is still on this chat.
    let lazySSE = false;
    let sseTimer: ReturnType<typeof setTimeout> | null = null;
    if (!isResearch && dollarTarget) {
      lazySSE = true;
      const attach = (attempt: number) => {
        if (!sending || sessions.activeId !== sessionId || attempt > 12) return;
        sessions.timeline.connect(sessionId);
        // Connected once replay_done lands; otherwise the route was not ready — retry.
        sseTimer = setTimeout(() => {
          if (sessions.timeline.connected) return;
          attach(attempt + 1);
        }, Math.min(250 * (attempt + 1), 1000));
      };
      attach(0);
    }
    try {
      let result: Awaited<ReturnType<typeof sendChatMessage>>;
      if (isResearch) {
        const rosterTick = setInterval(() => void sessions.loadRoster(), 4000);
        try {
          result = await sendChatMessage(wireText, sendModel, sessionId);
        } finally {
          clearInterval(rosterTick);
        }
      } else {
        try {
          result = await streamChatMessage(wireText, sendModel, (d) => {
            if (d.kind === 'reasoning') {
              reasoning += d.text;
            } else {
              content += d.text;
            }
          }, sessionId);
        } catch {
          if (dollarTarget) {
            // Engine-backed `$<agent>` sends must never blindly re-POST on stream drop; reconcile truth instead.
            await sessions.reconcile(sessionId);
            result = { ok: false, messages: [], endCursor: 0, errorMessage: 'Connection interrupted during agent run — transcript refreshed.' };
          } else {
            result = await sendChatMessage(wireText, sendModel, sessionId);
          }
        }
      }
      await sessions.reconcile(sessionId);
      if (!result.ok) {
        sessions.sendError = result.errorMessage ?? 'send failed';
        announced = 'Reply failed.';
      } else {
        announced = 'Reply complete.';
      }
    } finally {
      if (sseTimer !== null) clearTimeout(sseTimer);
      // Close only OUR stream: if the person switched to another session the
      // timeline is that session's now (or soon will be) — never close it.
      if (lazySSE && sessions.activeId === sessionId) sessions.timeline.close();
      sending = false;
      streaming = false;
      pendingText = '';
      activeDollarAgent = '';
    }
  }
  async function stopRun() {
    const stopped = await cancelSession(sessions.activeId);
    announced = stopped ? 'Stop requested.' : 'Could not stop the run — the daemon did not accept the request.';
  }
  function onkeydown(event: KeyboardEvent) {
    if (dollarOpen && dollarMatch) {
      if (event.key === 'ArrowDown') {
        event.preventDefault();
        dollarIndex = (dollarIndex + 1) % dollarMatch.items.length;
        return;
      }
      if (event.key === 'ArrowUp') {
        event.preventDefault();
        dollarIndex = (dollarIndex - 1 + dollarMatch.items.length) % dollarMatch.items.length;
        return;
      }
      if (event.key === 'Enter' || event.key === 'Tab') {
        event.preventDefault();
        const picked = dollarMatch.items[dollarIndex] ?? dollarMatch.items[0];
        if (picked) pickDollarAgent(picked.name);
        return;
      }
      if (event.key === 'Escape') {
        event.preventDefault();
        dollarDismissed = true;
        return;
      }
    }
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      void send();
    }
  }
  /** Leave the active session's ward, then hand focus to the composer
   * (the strip — and the focused button — disappears on success). */
  async function leaveWard() {
    const sid = sessions.activeId;
    const leftName = ward; // capture BEFORE the binding clears (derived)
    await sessions.leaveActiveWard();
    if (sessions.activeId !== sid || sessions.activeWard) return; // failed or switched
    announced = `Left ${leftName}. The session moved under Research.`;
    await tick();
    composerEl?.focus();
  }
  async function extend() {
    const res = await continueSession(sessions.activeId, 25);
    if (res.ok) {
      budgetRemaining = (budgetRemaining ?? 0) + res.granted;
      announced = `Extended by ${res.granted} iterations.`;
    }
  }
  // The composer's acknowledgment. The roster's running flag lags a send
  // by up to its 4s refresh, so right after Enter the placeholder used to
  // fall from "Steer…" back to "Research question" — the "it heard me"
  // signal vanished for the whole intent-analysis window. `sending` is the
  // engine's truth for THIS client's run; while the row has not landed the
  // placeholder says so outright.
  const sessionPlaceholder = $derived.by<string>(() => {
    if (!isResearch) return sessions.model === '' ? 'Pick a model first…' : 'Message Karta';
    if (sending && sessions.activeId === sendSessionId) return 'Steer the running research — read at its next step…';
    if (sessions.isRunning(sessions.activeId)) return 'Steer the running research — read at its next step…';
    return ward ? `Continue researching in ${ward}…` : 'Research question — the run picks its wards and tools, delegates…';
  });
</script>

<div class="chat-region" class:research={isResearch}>
  {#if sessions.sendError === 'daemon'}
    <div class="chat-banner" role="alert">
      <strong>Daemon unreachable.</strong> Start it with <code>task dev:all</code>; your transcript is safe locally.
    </div>
  {:else if sessions.sendError}
    <div class="chat-banner" role="alert">{sessions.sendError}</div>
  {/if}
  <!-- Steer confirmation: the user handed a message to the live run; it
       is read at the run's next model call. Shown until that row lands. -->
  {#if pendingSteer}
    <div class="chat-banner steer-banner" role="status">
      <strong>↑ Sent into the running research.</strong> It is read at the agent's next step — <em>{pendingSteer}</em>
    </div>
  {/if}
  <span class="sr-only" aria-live="polite">{announced}</span>
  <div class="transcript" bind:this={transcriptEl} aria-label="Conversation transcript">
    {#if rootTelemetry?.termination_reason === 'deadline_exceeded'}
      <p class="chat-banner" role="status">Time limit reached. Completed work remains available, but this research may be incomplete.</p>
    {:else if rootTelemetry?.termination_reason === 'model_timeout'}
      <p class="chat-banner" role="status">A model took too long to respond. Completed work remains available; this research may be incomplete.</p>
    {:else if rootTelemetry?.termination_reason === 'model_call_limit'}
      <p class="chat-banner" role="status">Model call limit reached. Completed work remains available, but this research may be incomplete.</p>
    {:else if rootTelemetry?.termination_reason === 'plan_incomplete'}
      <p class="chat-banner" role="status">The plan has unfinished steps. This result is partial; review the plan for details.</p>
    {:else if rootTelemetry?.phase === 'partial'}
      <p class="chat-banner" role="status">Some work reached a limit. The result is partial and may have missing evidence.</p>
    {/if}
    {#if activeAgent}
      <div class="agent-context-bar" aria-label={`Active agent $${activeAgent.name}`}>
        <span class="agent-pill">${activeAgent.name}</span>
        {#if activeAgent.ward}
          <span class="badge mono">ward:{activeAgent.ward}</span>
        {:else if activeAgent.folder}
          <span class="badge mono">folder:{activeAgent.folder}</span>
        {/if}
        <span class="muted caption">Shared Alaya memory</span>
        {#if activeAgent.model}<span class="badge mono">pin:{activeAgent.model}</span>{/if}
        {#if onconfigureAgent}
          <button type="button" class="link-btn" onclick={() => onconfigureAgent(activeAgent.name)}>Configure</button>
        {/if}
      </div>
    {/if}
    {#if isResearch}
      <!-- Run details: an (i) button opening the popover with the
           session's run telemetry — the goal plan, progress and the
           original purpose. (The pre-run analyst's chip left in 38c.) -->
      <div class="analysis-chip-row">
        <span class="analysis-chip">
          <Microscope size={13} aria-hidden="true" />
          <span class="chip-intent">Run details</span>
          <button
            type="button"
            class="info-btn"
            bind:this={analysisTrigger}
            aria-label="Run details"
            aria-expanded={analysisOpen}
            aria-controls="analysis-popover"
            disabled={!hasRunTelemetry}
            onclick={() => (analysisOpen = !analysisOpen)}
          ><Info size={14} aria-hidden="true" /></button>
        </span>
      </div>
    {/if}
    {#if analysisOpen && hasRunTelemetry}
      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <div class="analysis-popover-wrap" role="presentation">
        <div id="analysis-popover" class="analysis-popover" role="dialog" aria-label="Run details" tabindex="-1" onkeydown={(e) => { if (e.key === 'Escape') void closeAnalysis(); }}>
          <header class="analysis-head">
            <Microscope size={16} aria-hidden="true" />
            <strong>Run details</strong>
            <button type="button" class="icon-button pop-close" aria-label="Close run details" onclick={() => void closeAnalysis()}><X size={16} /></button>
          </header>
          {#if rootTelemetry?.model}
            <dl class="analysis-facts">
              <div><dt>Model</dt><dd>{rootTelemetry.model} ({modelSelection(rootTelemetry.model_source)})</dd></div>
              {#if rootTelemetry.model_reason}<div><dt>Selection reason</dt><dd>{rootTelemetry.model_reason}</dd></div>{/if}
            </dl>
          {/if}
          {#if sessions.originalResearchIntent}
            <section class="analysis-section" aria-label="Original research purpose">
              <h4>Original research purpose</h4>
              <p class="analysis-prose">{sessions.originalResearchIntent.goal}</p>
              {#if sessions.originalResearchIntent.analysis_availability === 'available'}
                <p class="muted small">Original analysis: recorded before the pre-run analyst was retired.</p>
              {:else if sessions.originalResearchIntent.analysis_availability === 'ambiguous'}
                <p class="muted small">Original analysis could not be reliably attributed.</p>
              {:else}
                <p class="muted small">Original analysis is unavailable.</p>
              {/if}
            </section>
          {/if}
          {#if sessions.goalPlan && sessions.goalPlan.steps.length}
            <section class="analysis-section" aria-label="Goal plan">
              <h4>Goal plan</h4>
              <p class="muted small">Steps show work status; evidence is assessed separately.</p>
              <ol class="analysis-list">
                {#each sessions.goalPlan.steps as step (step.id)}
                  <li>
                    <strong>{step.task}</strong> <span class="muted">{step.status}</span>
                    {#if step.agent}<span> · {step.agent}</span>{/if}
                    {#if step.depends_on.length}<p class="muted small">Depends on: {step.depends_on.join(', ')}</p>{/if}
                    {#if step.acceptance_criteria.length}
                      <ul>{#each step.acceptance_criteria as criterion}<li>{criterion}</li>{/each}</ul>
                    {/if}
                  </li>
                {/each}
              </ol>
            </section>
          {/if}
          {#if sessions.goalProgress && (sessions.goalProgress.findings.length || sessions.goalProgress.unresolved.length)}
            <section class="analysis-section" aria-label="Provisional progress">
              <h4>Provisional progress</h4>
              <p class="muted small">These summaries and requirements are not factually verified.</p>
              {#if sessions.goalProgress.findings.length}
                <ul class="analysis-list">
                  {#each sessions.goalProgress.findings as finding}
                    <li><strong>{finding.agent}</strong> · {finding.status}: {finding.summary}</li>
                  {/each}
                </ul>
              {/if}
              {#if sessions.goalProgress.unresolved.length}
                <ul class="analysis-list">
                  {#each sessions.goalProgress.unresolved as requirement}
                    <li>{requirement.criterion} · {requirementStatus(requirement.status)}{#if requirement.evidence_refs?.length}{' '}({requirement.evidence_refs.length} source reference{requirement.evidence_refs.length === 1 ? '' : 's'}){/if}</li>
                  {/each}
                </ul>
              {/if}
              {#if sessions.goalProgress.truncated}<p class="muted small">Some earlier progress is omitted from this view.</p>{/if}
            </section>
          {/if}
        </div>
      </div>
    {/if}
    {#if sessions.loading}
      <div class="chat-empty"><Sparkles size={28} strokeWidth={1.2} /><p class="muted">Loading the conversation…</p></div>
    {:else if sessions.messages.length === 0 && !pendingRow}
      <!-- Never while a run is live: a session with a message in flight is
           not empty — the welcome banner used to cover the sent message. -->
      <div class="chat-empty">
        <Sparkles size={28} strokeWidth={1.2} />
        {#if isResearch}
          <h3>A research session</h3>
          <p class="muted">Ask a research question — the run picks its wards and skills, and delegates as needed. Everything stays local.</p>
        {:else}
          <h3>A conversation that stays yours</h3>
          <p class="muted">One persistent conversation — every message is kept locally, forever. Pick a model above.</p>
        {/if}
      </div>
    {:else}
      {#each turns as turn (turn.key)}
        {#if turn.user}
          <!-- The optimistic turn (key PENDING_TURN_KEY) carries only the
               text until the durable row lands; it is still the user's
               message and must be on screen the moment Enter is pressed. -->
          <article class="bubble user" class:pending-turn={turn.key === PENDING_TURN_KEY} aria-label={turn.key === PENDING_TURN_KEY ? 'Your message, sending' : 'Your message'}>{turn.user.content}</article>
        {/if}
        {#if turn.key === PENDING_TURN_KEY}
          <!-- Nothing else to render for it yet: the live bubble below is its answer-in-progress. -->
        {:else}
        {#if turn.groups.length}
          <!-- One pill per delegation (from the root's delegate_agent
               intents — legacy sessions too); the slideout shows the
               agent's calls and report. -->
          <div class="delegation-pills" aria-label="Delegations">
            {#each turn.groups as g (g.callId)}
              <button
                type="button"
                class="delegation-pill"
                title={g.task || `Delegated to ${g.agent}`}
                aria-haspopup="dialog"
                aria-expanded={openDelegation?.callId === g.callId}
                onclick={(e) => showDelegation(turn.key, g, e.currentTarget)}
              ><Users size={13} aria-hidden="true" /> {g.agent}{#if timeline.queuedDelegations[g.callId]} <span>Queued</span>{:else if !g.done}<span class="pill-live" aria-label="working"></span>{/if}</button>
            {/each}
          </div>
        {/if}
        {#each turn.answers as m, ai (m.id)}
          {@const isFinal = isResearch && ai === turn.answers.length - 1}
          {@const isPartial = rootTelemetry?.phase === 'partial' && turn.key === turns[turns.length - 1]?.key}
          <article class="bubble assistant" class:final-answer={isFinal} aria-label={isFinal ? (isPartial ? 'Partial answer' : 'Final answer') : 'Assistant message'}>
            {#if isFinal}
              <div class="answer-head">
                <span class="answer-tag">{isPartial ? 'Partial answer' : 'The answer'}</span>
                <!-- Who answered, only when it is NOT the root: "root" said
                     nothing a reader can use and read like a status chip. -->
                {#if m.agent && m.agent !== 'root'}
                  <span class="answer-meta">{m.agent}</span>
                {/if}
                {#if m.reasoning}
                  <details class="thinking answer-thinking">
                    <summary><Brain size={13} aria-hidden="true" /> <span>Thinking</span></summary>
                    <p class="muted">{m.reasoning}</p>
                  </details>
                {/if}
              </div>
              {#if narration(turn)}
                <p class="narration"><span class="narration-label">Narration</span> {narration(turn)}</p>
              {/if}
            {:else if m.reasoning}
              <details class="thinking">
                <summary><Brain size={13} aria-hidden="true" /> Thinking</summary>
                <p class="muted">{m.reasoning}</p>
              </details>
            {/if}
            <div class="prose" use:codeCopy>{@html renderMarkdown(m.content ?? '')}</div>
          </article>
        {/each}
        {/if}
      {/each}
    {/if}
      {#if streaming && sessions.activeId === sendSessionId && (reasoning !== '' || content !== '')}
        <article class="bubble assistant streaming" aria-label="Assistant is responding" aria-busy="true">
          {#if reasoning !== ''}
            <details class="thinking" bind:open={thinkingOpen}>
              <summary><Brain size={13} aria-hidden="true" /> Thinking</summary>
              <p class="muted">{reasoning}</p>
            </details>
          {/if}
          {#if content !== ''}
            <div class="stream-text">{@html renderMarkdown(content)}</div>
          {:else}
            <span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>
          {/if}
        </article>
      {:else if isResearch && runLive}
        <!-- The thread is the stage. ONE live card under the user's message:
             the agent's narration and tool calls as they happen (the same
             frames the Work panel shows), with a single breathing dot as
             the heartbeat. No spinner in the header, no dots here too:
             one calm signal, where the reader is looking. Before the first
             frame lands the card says what is happening right now. -->
        <article class="bubble assistant working" aria-label="Assistant is working">
          {#if liveActivity.lines.length || liveActivity.tools.length}
            <!-- Narration or tool calls: show them (execution id or not —
                 older streams carry none; the lines are still the work). -->
            <LiveNarration activity={liveActivity} agentLabel={liveAgentLabel} compact />
          {:else if liveActivity.executionId}
            <!-- Frames are flowing (the engine's own lines) but nothing
                 narrated yet: a long first model call. Say the truth. -->
            <div class="working-line">
              <span class="pulse" aria-hidden="true"></span>
              <span>Thinking…</span>
            </div>
          {:else}
            <div class="working-line">
              <span class="pulse" aria-hidden="true"></span>
              <span>Reading your question — planning the research…</span>
            </div>
          {/if}
          <span class="sr-only" role="status">Working on your message…</span>
        </article>
      {:else if !isResearch && sending && sessions.activeId === sendSessionId}
        <article class="bubble assistant working" aria-label="Assistant is working" aria-busy="true">
          {#if activeDollarAgent && (liveActivity.lines.length || liveActivity.tools.length)}
            <LiveNarration activity={liveActivity} agentLabel={`$${activeDollarAgent}`} compact />
          {:else if activeDollarAgent}
            <div class="working-line">
              <span class="pulse" aria-hidden="true"></span>
              <span>Running ${activeDollarAgent}…</span>
            </div>
          {:else}
            <span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>
          {/if}
          <span class="sr-only" role="status">Working on your message…</span>
        </article>
      {/if}
  </div>
  {#if openGroup}
    <DelegationSlideout group={openGroup} executions={sessions.executions} telemetry={openGroup.executionId ? timeline.executionTelemetry[openGroup.executionId] : undefined} onclose={closeDelegation} />
  {/if}
  <div class="composer-region">
    {#if steeringToReview.length}
      <details class="steering-recovery">
        <summary>Review {steeringToReview.length} instruction{steeringToReview.length === 1 ? '' : 's'} with unconfirmed delivery</summary>
        <!-- svelte-ignore a11y_no_noninteractive_tabindex: the scroll region needs keyboard scrolling -->
        <div class="steering-list" role="region" aria-label="Instructions with unconfirmed delivery" tabindex="0">
        <ul>
          {#each steeringToReview as instruction (instruction.id)}
            <li>
              <strong>{instruction.status === 'undelivered' ? 'Not delivered' : 'Delivery not confirmed'}</strong>
              <p>{instruction.text}</p>
              <button type="button" onclick={() => addSteeringToDraft(instruction.text)}>Add to message</button>
            </li>
          {/each}
        </ul>
        </div>
      </details>
    {/if}
    <!-- Ward context strip (research sessions with a sticky binding) -->
    {#if isResearch && ward}
      <div class="ward-bar" aria-label="Active ward">
        <FolderOpen size={14} aria-hidden="true" />
        <span>{ward}</span>
        <span class="muted">· research</span>
        {#if sessions.active?.is_warden}
          <span class="muted ward-note">· the warden always lives here</span>
        {:else}
          <button type="button" class="leave-ward" aria-label={`Leave ward ${ward}`} onclick={() => void leaveWard()}>Leave</button>
        {/if}
      </div>
    {/if}
    <!-- Continue bar (research sessions near budget) -->
    {#if isResearch && budgetRemaining !== null && budgetRemaining <= 2}
      <div class="continue-bar" role="alert">
        <span>Budget: {budgetRemaining} steps remaining</span>
        <button type="button" class="continue-btn" onclick={() => void extend()}>
          <RefreshCw size={13} aria-hidden="true" /> Continue +25
        </button>
      </div>
    {/if}
      {#if dollarOpen && dollarMatch}
      <ul id="dollar-listbox" class="dollar-popover" role="listbox" aria-label="Agent commands">
        {#each dollarMatch.items as ag, i (ag.name)}
          <li
            id={`dollar-opt-${ag.name}`}
            role="option"
            aria-selected={i === dollarIndex}
            class:selected={i === dollarIndex}
            onmousedown={(e) => { e.preventDefault(); pickDollarAgent(ag.name); }}
          >
            <span class="agent-pill">${ag.name}</span>
            {#if ag.ward}<span class="badge mono">ward:{ag.ward}</span>{:else if ag.folder}<span class="badge mono">folder:{ag.folder.split('/').filter(Boolean).pop() ?? ag.folder}</span>{/if}
            {#if ag.model}<span class="badge mono">pin:{ag.model}</span>{/if}
            {#if ag.description}<span class="muted opt-desc">{ag.description}</span>{/if}
          </li>
        {/each}
      </ul>
    {/if}
    <form class="composer" onsubmit={(e) => { e.preventDefault(); void send(); }}>
      <label class="sr-only" for="composer-input">{activeAgent ? `Message $${activeAgent.name}` : isResearch ? 'Research question' : 'Message Karta'}</label>
      <!-- The ARIA combobox is the textarea itself (WAI-ARIA 1.2: role=combobox
           on the input permits aria-expanded/controls/activedescendant), so
           the Send and Stop buttons stay OUTSIDE the widget and the widget
           keeps its accessible name. Only present while the listbox is open:
           a plain textbox otherwise. -->
      <textarea
        id="composer-input"
        bind:this={composerEl}
        bind:value={draft}
        onkeydown={onkeydown}
        placeholder={activeAgent ? `Message $${activeAgent.name}…` : sessionPlaceholder}
        role={dollarOpen ? 'combobox' : undefined}
        aria-autocomplete={dollarOpen ? 'list' : undefined}
        aria-expanded={dollarOpen ? 'true' : undefined}
        aria-controls={dollarOpen ? 'dollar-listbox' : undefined}
        aria-haspopup={dollarOpen ? 'listbox' : undefined}
        aria-activedescendant={dollarOpen && dollarMatch?.items[dollarIndex] ? `dollar-opt-${dollarMatch.items[dollarIndex].name}` : undefined}
        aria-label={activeAgent ? `Message $${activeAgent.name}` : isResearch ? 'Research question' : 'Message Karta'}
        autocomplete="off"
        rows="1"></textarea>
      {#if (isResearch && runLive) || (sending && activeDollarAgent && sessions.activeId === sendSessionId)}
        <button type="button" class="stop-btn" onclick={() => void stopRun()} aria-label="Stop run" title="Stop run"><Square size={14} /></button>
      {/if}
      <button type="submit" class="send" disabled={!canSend} aria-label="Send message" title="Send"><ArrowUp size={18} /></button>
    </form>
    <p class="composer-note">
      {#if activeAgent}
        <span class="mono">${activeAgent.name}</span> · {activeAgent.ward ? `ward:${activeAgent.ward}` : activeAgent.folder ? `folder:${activeAgent.folder}` : 'session run dir'} · Shared Alaya memory
      {:else if isResearch}
        Research · full pipeline — wards, skills, delegation, step budget.
      {:else}
        Quick chat · type <code class="mono">$</code> to invoke an agent · saved locally.
      {/if}
    </p>
  </div>
</div>
<style>
  .steer-banner { border-inline-start: 3px solid var(--ds-color-accent); background: var(--ds-color-accent-soft); }
  .steer-banner em { color: var(--ds-color-muted); font-style: normal; }
  .chat-region { display: grid; grid-template-rows: 1fr auto; min-height: 0; height: 100%; }
  .chat-region.research { --accent: var(--ds-color-accent); }
  /* min-height: 0 lets the 1fr transcript row shrink below its content so IT
     scrolls (not the page): the composer region no longer clips its overflow
     (the $ popover must escape it), so the row must constrain itself. */
  .transcript { min-height: 0; overflow-y: auto; padding: 1.25rem clamp(.75rem, 3vw, 2rem); display: grid; gap: .75rem; align-content: start; }
  .agent-context-bar { display: flex; align-items: center; gap: var(--ds-space-2); flex-wrap: wrap; padding: var(--ds-space-2) var(--ds-space-3); border: 1px solid var(--ds-color-border-subtle); border-radius: 8px; background: var(--ds-color-surface); max-width: var(--ds-measure-chat); }
  .agent-context-bar .caption { font-size: var(--ds-font-caption); }
  .agent-context-bar .link-btn { margin-left: auto; font-size: var(--ds-font-caption); color: var(--ds-color-muted); text-decoration: underline; padding: 2px 6px; }
  .agent-context-bar .link-btn:hover { color: var(--ds-color-text); }
  .chat-empty { display: grid; gap: .5rem; justify-items: center; align-content: center; min-height: 50%; text-align: center; }
  .chat-empty h3 { margin: 0; }
  .chat-banner { margin: .5rem 1rem; padding: .6rem 1rem; border-radius: 8px; border: 1px solid var(--ds-color-danger); background: var(--ds-color-danger-soft); }
  .bubble { max-width: min(var(--ds-measure-chat), 92%); padding: .65rem .95rem; border-radius: 10px; font-size: var(--ds-font-chat); line-height: var(--ds-line-chat); overflow-wrap: break-word; }
  .prose :global(.code-copy-btn) { position: absolute; top: 6px; right: 6px; font-size: 0.6875rem; padding: 2px 8px; border-radius: 4px; border: 1px solid var(--ds-color-border); background: var(--ds-color-surface); color: var(--ds-color-muted); cursor: pointer; }
  .prose :global(.code-copy-btn:hover) { color: var(--ds-color-text); background: var(--ds-color-hover); }
  .bubble.user { white-space: pre-wrap; }
  /* The optimistic user turn: the real bubble, slightly settled, until the
     durable row replaces it (no motion of its own — the pending answer
     bubble below carries the live signal). */
  .bubble.user.pending-turn { opacity: 0.85; }
  /* The live card: the agent's activity under the user's message. Quiet
     chrome (the answer bubble's border, no fill) so the content — the
     narration and the tool calls — is what moves. */
  .bubble.assistant.working {
    /* A reply in progress, not a panel: shrink to its content like the
       answer bubble beside it, and stay narrower than the thread. */
    background: transparent; border-style: dashed; border-color: var(--ds-color-border);
    padding: .55rem .8rem; min-width: 16rem; max-width: min(40rem, 88%);
    width: fit-content; align-self: flex-start;
  }
  .working-line { display: flex; align-items: center; gap: .5rem; color: var(--ds-color-muted); font-size: .85rem; }
  /* Static running marker (WCAG 2.2.2): no infinite breathe animation. */
  .pulse { width: .45rem; height: .45rem; border-radius: 50%; background: var(--ds-color-success); flex: none; }
  /* Rendered markdown inside assistant bubbles */
  /* Delegation pills: one per delegation, clickable, opening the slideout. */
  .delegation-pills { display: flex; flex-wrap: wrap; gap: .4rem; align-self: flex-start; }
  .delegation-pill { display: inline-flex; align-items: center; gap: .35rem; padding: .2rem .65rem .2rem .5rem; border-radius: 999px; border: 1px solid color-mix(in oklab, var(--ds-color-accent) 55%, transparent); background: color-mix(in oklab, var(--ds-color-accent) 10%, var(--ds-color-surface)); color: var(--ds-color-text); font-size: .78rem; font-weight: 600; cursor: pointer; }
  .delegation-pill:hover { background: color-mix(in oklab, var(--ds-color-accent) 22%, var(--ds-color-surface)); }
  .delegation-pill[aria-expanded='true'] { border-color: var(--ds-color-accent); }
  .delegation-pill .pill-live { width: 6px; height: 6px; border-radius: 50%; background: var(--ds-color-success); }
  /* THE answer: the root's last assistant row, tagged, with its narration. */
  .bubble.assistant.final-answer { border-color: color-mix(in oklab, var(--ds-color-success) 45%, transparent); }
  .answer-head { display: flex; align-items: center; gap: .5rem; margin-bottom: .35rem; }
  .answer-tag { font-size: .62rem; text-transform: uppercase; letter-spacing: .06em; padding: .05rem .5rem; border-radius: 999px; border: 1px solid var(--ds-color-success); color: var(--ds-color-success-text); font-weight: 600; }
  .answer-meta { font-size: .7rem; color: var(--ds-color-muted); }
  .answer-head .answer-thinking { margin-left: auto; }
  /* The disclosure reads as a control (the tag's own chrome), not as a
     bare status word: outlined, uppercase micro-label, with a chevron
     that turns when open. */
  .answer-head .answer-thinking > summary {
    display: inline-flex; align-items: center; gap: .3rem; cursor: pointer; list-style: none;
    font-size: .62rem; text-transform: uppercase; letter-spacing: .06em;
    padding: .05rem .5rem; border: 1px solid var(--ds-color-border); border-radius: 999px; color: var(--ds-color-muted);
  }
  .answer-head .answer-thinking > summary::-webkit-details-marker { display: none; }
  .answer-head .answer-thinking > summary::after { content: ''; width: .4rem; height: .4rem; border-right: 1.5px solid currentColor; border-bottom: 1.5px solid currentColor; transform: rotate(45deg); margin-left: .1rem; transition: transform 120ms; }
  .answer-head .answer-thinking[open] > summary::after { transform: rotate(225deg); }
  .answer-head .answer-thinking > summary:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 2px; }
  .narration { margin: 0 0 .5rem; font-size: .78rem; color: var(--ds-color-muted); }
  .narration-label { font-size: .6rem; text-transform: uppercase; letter-spacing: .05em; border: 1px solid var(--ds-color-border); border-radius: 999px; padding: 0 .4rem; margin-right: .3rem; }
  .bubble.assistant :global(> :first-child), .bubble.assistant .stream-text :global(> :first-child) { margin-top: 0; }
  .bubble.assistant :global(> :last-child), .bubble.assistant .stream-text :global(> :last-child) { margin-bottom: 0; }
  .bubble.assistant :global(p), .bubble.assistant .stream-text :global(p) { margin: .45rem 0; }
  .bubble.assistant :global(h1), .bubble.assistant :global(h2), .bubble.assistant :global(h3), .bubble.assistant :global(h4) { margin: .9rem 0 .35rem; font-weight: 600; line-height: 1.3; }
  .bubble.assistant :global(h1) { font-size: 1.15rem; }
  .bubble.assistant :global(h2) { font-size: 1.05rem; }
  .bubble.assistant :global(h3), .bubble.assistant :global(h4) { font-size: .95rem; }
  .bubble.assistant :global(ul), .bubble.assistant :global(ol) { margin: .4rem 0; padding-left: 1.3rem; }
  .bubble.assistant :global(li) { margin: .15rem 0; }
  .bubble.assistant :global(li > p) { margin: .1rem 0; }
  .bubble.assistant :global(blockquote) { margin: .5rem 0; padding: .2rem .8rem; border-left: 3px solid var(--ds-color-border); color: var(--ds-color-muted); }
  /* Code: inline spans and fenced blocks, both from the token (one <pre> rule).
     The Copy button (code-copy.ts) is positioned against the block. */
  .bubble.assistant :global(code) { font-family: var(--ds-font-mono); font-size: .82em; padding: .1rem .3rem; border-radius: 4px; background: var(--ds-color-field); }
  .bubble.assistant :global(pre) { position: relative; margin: .5rem 0; padding: .75rem 1rem; border-radius: 8px; background: var(--ds-color-field); border: 1px solid var(--ds-color-border-subtle); overflow-x: auto; font-family: var(--ds-font-mono); font-size: 0.8125rem; }
  .bubble.assistant :global(pre code) { padding: 0; background: none; font-size: .78rem; }
  .bubble.assistant :global(a) { color: var(--ds-color-accent-text); text-decoration: underline; text-underline-offset: 2px; }
  .bubble.assistant :global(a[href^="http"])::after { content: ' ↗'; font-size: .75em; text-decoration: none; }
  .bubble.assistant :global(table) { border-collapse: collapse; margin: .5rem 0; font-size: .86em; display: block; overflow-x: auto; }
  .bubble.assistant :global(th), .bubble.assistant :global(td) { border: 1px solid var(--ds-color-border); padding: .25rem .55rem; text-align: left; }
  .bubble.assistant :global(th) { background: var(--ds-color-hover); font-weight: 600; }
  .bubble.assistant :global(hr) { border: none; border-top: 1px solid var(--ds-color-border); margin: .8rem 0; }
  .stream-text { white-space: normal; }
  .bubble.user { justify-self: end; background: var(--ds-color-accent); color: var(--ds-color-on-accent); border-bottom-right-radius: 4px; }
  .bubble.assistant { justify-self: start; background: var(--ds-color-surface); border: 1px solid var(--ds-color-border); border-bottom-left-radius: 4px; }
  .bubble.streaming { min-height: 2.5rem; display: grid; align-content: center; }
  .thinking { margin-bottom: .5rem; font-size: .8rem; color: var(--ds-color-muted); }
  .thinking summary { cursor: pointer; display: inline-flex; gap: .35rem; align-items: center; list-style: none; }
  /* anywhere, not the bubble's break-word: in WebKitGTK an unbroken run in the
     reasoning (a URL, a hash) made the right-aligned user bubbles fly 5000px
     right and the transcript scroll sideways; anywhere counts the run in
     the intrinsic width. */
  .thinking p { margin: .3rem 0 0; padding: .4rem .6rem; border-left: 2px solid var(--ds-color-border); font-size: .78rem; overflow-wrap: anywhere; min-width: 0; }
  .stream-text { white-space: pre-wrap; }
  /* The working dots are STATIC (WCAG 2.2.2, workspace-panels): a run can
   * last minutes; the status is announced by the live regions instead. */
  .dots { display: inline-flex; gap: 4px; }
  .dots i { width: 6px; height: 6px; border-radius: 50%; background: var(--ds-color-muted); }
  .thinking summary { cursor: pointer; display: inline-flex; gap: .35rem; align-items: center; list-style: none; }

  /* Run details: compact chip + (i) popover (fed by session state) */
  .analysis-chip-row { display: flex; justify-self: start; max-width: min(48rem, 90%); }
  .analysis-chip { position: relative; display: inline-flex; align-items: center; gap: .4rem; padding: .3rem .4rem .3rem .65rem; border-radius: 999px; border: 1px solid var(--accent, var(--ds-color-accent)); background: var(--ds-color-surface); color: var(--ds-color-accent-text); font-size: .76rem; }

  .analysis-chip .chip-intent { max-width: 22rem; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-weight: 500; }

  /* Badges on the chip inherit its accent — the green ward badge on the
     indigo chip failed AA contrast in the light theme. */

  .analysis-chip .info-btn { display: grid; place-items: center; width: 1.5rem; height: 1.5rem; border-radius: 50%; border: 1px solid currentColor; background: transparent; color: inherit; cursor: pointer; }
  .analysis-chip .info-btn:disabled { opacity: .4; cursor: not-allowed; }
  .analysis-chip .info-btn:hover:not(:disabled), .analysis-chip .info-btn[aria-expanded="true"] { background: var(--ds-color-accent); color: var(--ds-color-on-accent); }
  .analysis-popover-wrap { position: relative; display: flex; justify-self: start; width: min(48rem, 90%); }
  .analysis-popover { width: 100%; max-height: min(70vh, 40rem); overflow: auto; border: 1px solid var(--accent, var(--ds-color-accent)); border-radius: 12px; padding: .7rem 1rem; display: grid; gap: .5rem; background: var(--ds-color-surface); box-shadow: var(--ds-shadow-popover); outline: none; }
  .analysis-popover .analysis-section { display: grid; gap: .25rem; }
  .analysis-popover .analysis-section h4 { margin: 0; font-size: .68rem; text-transform: uppercase; letter-spacing: .04em; color: var(--ds-color-muted); }
  .analysis-popover .analysis-list { margin: 0; padding-left: 1.1rem; font-size: .8rem; display: grid; gap: .15rem; }
  .analysis-popover .analysis-prose { margin: 0; font-size: .8rem; line-height: 1.45; }

  .analysis-popover .pop-close { margin-left: auto; }
  .analysis-popover .analysis-facts { display: grid; grid-template-columns: max-content 1fr; gap: .25rem 1rem; margin: 0; font-size: .8rem; }
  .analysis-popover .analysis-facts div { display: contents; }
  .analysis-popover .analysis-facts dt { color: var(--ds-color-muted); font-size: .68rem; text-transform: uppercase; letter-spacing: .04em; }
  .analysis-popover .analysis-facts dd { margin: 0; }

  /* Delegation tree */
  /* The live work stream */
  .composer-region { position: relative; padding: .75rem clamp(.75rem, 3vw, 2rem) .5rem; display: grid; gap: .4rem; border-top: 1px solid var(--ds-color-border-subtle); background: var(--ds-color-background); min-width: 0; max-width: 100%; overflow: visible; }
  .dollar-popover { position: absolute; bottom: calc(100% + 4px); left: clamp(.75rem, 3vw, 2rem); right: clamp(.75rem, 3vw, 2rem); max-width: var(--ds-measure-chat); max-height: 15rem; overflow-y: auto; list-style: none; margin: 0; padding: 4px; border-radius: 10px; border: 1px solid var(--ds-color-border); background: var(--ds-color-surface-raised); box-shadow: var(--ds-shadow-popover); z-index: 20; display: grid; gap: 2px; }
  .dollar-popover li { display: flex; align-items: center; gap: var(--ds-space-2); padding: 6px 8px; border-radius: 6px; cursor: pointer; font-size: var(--ds-font-nav); }
  .dollar-popover li.selected, .dollar-popover li:hover { background: var(--ds-color-hover); }
  .dollar-popover .opt-desc { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: var(--ds-font-caption); }
  .stop-btn { display: grid; place-items: center; width: 2.1rem; height: 2.1rem; border-radius: 8px; border: 1px solid var(--ds-color-border-strong); background: var(--ds-color-surface); color: var(--ds-color-danger-text); cursor: pointer; flex-shrink: 0; }
  .stop-btn:hover { background: var(--ds-color-danger-soft); border-color: transparent; }
  .steering-recovery { color: var(--ds-color-text); font-size: .875rem; min-width: 0; }
  .steering-recovery summary { cursor: pointer; padding-block: .3rem; }
  .steering-list { max-height: min(25vh, 15rem); overflow-y: auto; overscroll-behavior: contain; }
  .steering-recovery ul { padding-inline-start: 1.25rem; }
  .steering-recovery li { margin-block: .6rem; }
  .steering-recovery p { white-space: pre-wrap; overflow-wrap: anywhere; margin-block: .3rem; }
  .steering-recovery button { min-height: 2.25rem; padding: .3rem .65rem; border: 1px solid var(--ds-color-border); border-radius: .4rem; background: var(--ds-color-field); color: var(--ds-color-text); cursor: pointer; }
  .ward-bar .leave-ward { margin-left: auto; min-height: 24px; padding: 0 .25rem; background: none; border: none; color: var(--ds-color-muted); font-size: .72rem; cursor: pointer; text-decoration: underline; }
  .ward-bar .ward-note { font-size: .68rem; }
  /* The ward strip: full-contrast text; the border + icon carry the ward
     green (green text on the tinted strip failed AA in light theme). */
  .ward-bar { display: flex; align-items: center; gap: .45rem; padding: .35rem .7rem; border-radius: 8px; border: 1px solid color-mix(in oklch, var(--ds-color-success) 40%, transparent); background: color-mix(in oklch, var(--ds-color-success) 10%, transparent); font-size: .8rem; color: var(--ds-color-text); }
  .ward-bar :global(svg) { color: var(--ds-color-success); }
  .continue-bar { display: flex; align-items: center; justify-content: space-between; padding: .4rem .7rem; border-radius: 8px; border: 1px solid var(--ds-color-danger); font-size: .8rem; }
  .continue-btn { display: inline-flex; align-items: center; gap: .3rem; padding: .25rem .7rem; border-radius: 6px; border: 1px solid var(--ds-color-border); background: var(--ds-color-surface); color: inherit; font-size: .78rem; cursor: pointer; }
  .continue-btn:hover { background: var(--ds-color-hover); }
  .composer { display: flex; align-items: flex-end; gap: .5rem; padding: .5rem; border-radius: 14px; border: 1px solid var(--ds-color-border-strong); background: var(--ds-color-field); min-width: 0; max-width: 100%; box-sizing: border-box; }
  .composer:focus-within { border-color: var(--ds-color-focus); box-shadow: 0 0 0 2px var(--ds-color-focus); }
  .composer textarea { flex: 1; min-width: 0; resize: none; border: none; background: transparent; color: inherit; font: inherit; padding: .3rem 0; outline: none; max-height: 10rem; }
  .composer textarea::placeholder { color: var(--ds-color-muted); }
  .send { display: grid; place-items: center; width: 2.2rem; height: 2.2rem; border-radius: 10px; border: none; background: var(--ds-color-accent); color: var(--ds-color-on-accent); cursor: pointer; }
  .send:disabled { opacity: .4; cursor: not-allowed; }
  .composer-note { margin: 0; font-size: .72rem; color: var(--ds-color-muted); text-align: center; }
</style>
