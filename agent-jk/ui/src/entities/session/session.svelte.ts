// The session model (add-chat-modes): the session roster (Chat /
// Ward Bots / Research shells), the ACTIVE session, and per-session
// transcript state. The session's type IS the mode — there is no
// toggle anywhere; switching sessions switches the conversation.
import {
  createSession,
  ensureWarden,
  leaveWard,
  getDefaultModel,
  getSessionState,
  listSessions,
  listWards,
  syncChatMessages,
  type ChatMessage,
  type SessionExecution,
  type SessionView,
} from '../../shared/api/client';
import { createTimeline, type Timeline, type GoalPlan } from '../../shared/sse/timeline.svelte';
import { parseStamp, type Stamp } from '../timeline-event/stamps';

/** One UNIQUE ward row: the ward plus its sessions (recency-ordered —
 * index 0 is the last executed). The warden (ward-<name>) is tagged. */
export type WardGroup = {
  ward: string;
  title: string;
  sessions: { session: SessionView; isWarden: boolean }[];
  /** The session to activate when the ward is selected (the last
   * executed; the warden when it is the only one). */
  latestId: string;
};

export type SessionGroups = {
  chat: SessionView | null;
  wardBots: WardGroup[];
  research: SessionView[];
};

export function createSessions() {
  let sessions = $state<SessionView[]>([]);
  let activeId = $state('default');
  let transcripts = $state<Record<string, ChatMessage[]>>({});
  let cursors = $state<Record<string, number>>({});
  let model = $state(''); // catalog-backed picker sets this
  let loading = $state(true);
  let rosterError = $state('');
  // The ward roster (v2): wards WITHOUT a live session still render as
  // rows — selecting one ensures the ward's warden session.
  let wards = $state<{ name: string; title?: string }[]>([]);
  // The EXPANDED ward (its sessions render under it). Null = collapsed.
  let expandedWard = $state<string | null>(null);
  let originalResearchIntent = $state<import('../../shared/api/schema').components['schemas']['OriginalResearchIntent'] | undefined>();
  // The session's execution rows (root, analyst, children) with their
  // cost — the Work tab's run footer (run-legibility).
  let executions = $state<SessionExecution[]>([]);
  let snapshotPlan = $state<GoalPlan | undefined>();
  let snapshotProgress = $state<import('../../shared/sse/timeline.svelte').GoalProgress | undefined>();
	let synthesisCandidate = $state<import('../../shared/api/schema').components['schemas']['SynthesisCandidate'] | undefined>();
  // Guards the executions/cost read: only the NEWEST state response may
  // write them.
  let stateGeneration = 0;
  let purposeGeneration = 0;
  let sendError = $state('');

  const groups = $derived.by<SessionGroups>(() => {
    // Ward name → its bound sessions, RECENCY-ORDERED (the roster is
    // recency-sorted globally, so insertion preserves that order —
    // index 0 is the ward's last-executed session).
    const byWard = new Map<string, SessionView[]>();
    const g: SessionGroups = { chat: null, wardBots: [], research: [] };
    for (const s of sessions) {
      if (s.id === 'default') g.chat = s; // the ONE quick chat
      else if (s.type === 'research') {
        if (s.ward) byWard.set(s.ward, [...(byWard.get(s.ward) ?? []), s]);
        else g.research.push(s);
      }
      // Legacy chat-typed engine sessions (pre-migration goal runs)
      // stay out of the navigator until run-state surfacing lands.
    }
    // ONE row per ward (unique): the ward + its sessions nested; the
    // latest session is the selection target. Wards absent from the
    // roster but holding sessions still group (deleted vault entries).
    const rosterNames = new Set(wards.map((w) => w.name));
    const names = new Set<string>([...rosterNames, ...byWard.keys()]);
    for (const name of names) {
      const bound = byWard.get(name) ?? [];
      const meta = wards.find((w) => w.name === name);
      g.wardBots.push({
        ward: name,
        title: meta?.title ?? name,
        sessions: bound.map((s) => ({ session: s, isWarden: s.is_warden })),
        latestId: bound[0]?.id ?? '',
      });
    }
    // Most recently used ward first (its newest session's timestamp).
    const at = (w: WardGroup) => w.sessions[0]?.session.updated_at ?? '';
    g.wardBots.sort((a, b) => (at(b) ?? '').localeCompare(at(a) ?? ''));
    return g;
  });
  const active = $derived.by<SessionView | null>(
    () => sessions.find((s) => s.id === activeId) ?? null,
  );
  // A bound active session auto-expands its ward (selecting any
  // session of a ward reveals its siblings) — an EFFECT, never a
  // state write inside the derived.
  $effect(() => {
    if (active?.ward) expandedWard = active.ward;
  });
  const isResearch = $derived.by(() => active?.type === 'research');
  const activeWard = $derived.by(() => active?.ward ?? '');
  // The active session's Timeline stream — ONE EventSource per active
  // research session, owned here above the views (workspace-panels G1
  // F4): Chat's live narration and the right panel's Work tab read the
  // same stream, so closing the panel keeps the connection and
  // reopening loses nothing. Chat sessions never connect (no work to
  // stream); the stream drops on session switch and unmount.
  const timeline: Timeline = createTimeline();
  $effect(() => {
    const id = activeId;
    if (!isResearch) {
      timeline.close();
      return;
    }
    timeline.connect(id);
    return () => timeline.close();
  });
  // The run a view started in the active session (the anchor for
  // "live" reads of the timeline); null after a switch.
  let run: { session: string; at: Stamp } | null = null;
  /** Bumped when live rows are appended to the active transcript (so
   *  derived views re-run without replacing the array identity twice). */
  let transcriptEpoch = $state(0);
  // Live transcript: the steps panel is built from transcript ROWS, and the
  // rows are written to the store as the run progresses — but the store
  // only loaded them once at session open, so a running subagent never
  // appeared until a page refresh. Pull them incrementally, driven by the
  // frames the SSE stream already delivers (no polling): on a frame that
  // produces rows, fetch everything after the saved cursor and append.
  // Bursts coalesce: a fast tool loop emits many frames per second, and
  // one fetch per quiet moment is enough.
  let refreshTimer: ReturnType<typeof setTimeout> | null = null;
  let refreshPending = false;
  // The daemon's contract: a sync answers rows strictly after the cursor
  // it was asked for. A replay, a proxy or a mock may re-send what we
  // already hold; a re-sent row must not land twice — a duplicated user
  // row doubles its turn and the transcript's keyed each collides (17; a
  // row without a seq is kept, never guessed away).
  function afterCursor(rows: ChatMessage[], cursor: number): ChatMessage[] {
    return rows.filter((m) => (m.seq ?? Number.MAX_SAFE_INTEGER) > cursor);
  }
  async function refreshTranscript() {
    refreshPending = false;
    const id = activeId;
    const cursor = cursors[id];
    if (cursor === undefined) return;
    try {
      // Page through whatever landed since the cursor (bounded per pass).
      let after = cursor;
      let added = 0;
      for (;;) {
        const page = await syncChatMessages(after, 200, id);
        if (id !== activeId || deletedAt.has(id)) return; // switched or deleted mid-fetch
        const fresh = afterCursor(page.messages, after);
        if (fresh.length) {
          transcripts = { ...transcripts, [id]: [...(transcripts[id] ?? []), ...fresh] };
          added += fresh.length;
        }
        after = page.nextCursor;
        if (!page.truncated) break;
      }
      cursors = { ...cursors, [id]: after };
      if (added) transcriptEpoch++;
    } catch {
      /* transient: the next frame retries */
    }
  }
  function scheduleTranscriptRefresh(delay = 120) {
    refreshPending = true;
    if (refreshTimer !== null) return;
    refreshTimer = setTimeout(() => {
      refreshTimer = null;
      if (refreshPending) void refreshTranscript();
    }, delay);
  }
  // A run's LAST row (the answer) is committed within ~2ms of its terminal
  // `session` frame — but the step frame 1ms before it already armed the
  // 120ms coalescer, so the terminal's own refresh was absorbed and the
  // pull ran before the row existed. Nothing follows a terminal, so the
  // answer stayed missing until the next unrelated sync (measured: 2.7s
  // with the roster already saying "completed"). One delayed re-pull
  // closes it; the daemon's ordering makes 400ms comfortably safe.
  function scheduleTerminalRefresh() {
    setTimeout(() => { refreshPending = true; void refreshTranscript(); }, 400);
  }
  $effect(() => () => {
    purposeGeneration++;
  });
  $effect(() => timeline.onFrame((ev) => {
    // Frames that write transcript rows: a tool result, a model step, a
    // delegation edge, a terminal. (chat_delta is volatile; the row lands
    // with the step frame.)
    if (ev.kind === 'tool_call' || ev.kind === 'agent_step' || ev.kind === 'delegation_completed' || ev.kind === 'session') {
      if (ev.executionId === undefined || ev.executionId.startsWith('exec-')) {
        scheduleTranscriptRefresh();
        if (ev.kind === 'session' && /completed|failed|cancelled/i.test(ev.text ?? '')) scheduleTerminalRefresh();
      }
    }
    // The sidebar's "working" badge reads the roster's run flag: set when
    // a run starts, cleared when it ends — and the end is this terminal
    // frame. Without re-reading the roster here, a run started from
    // another tab or the API left the badge stuck on "working" until a
    // manual reload (2026-12-01).
    if (ev.kind === 'session' && /completed|failed|cancelled|partial/i.test(ev.text ?? '')) {
      void loadRoster();
      if (!ev.replayed) void loadState(activeId);
    }
    if (ev.kind === 'agent_step' && run !== null && !stateRefreshedForRun) {
      stateRefreshedForRun = true;
      void loadState(activeId);
    }
    if (ev.kind === 'session' && ev.text === 'Synthesis retry started' && !ev.replayed) void loadRoster();
  }));
  /** A send started in the ACTIVE session: terminal frames stamped before
   *  this moment (or from another session) are previous runs' decisions. */
  function beginRun() {
    run = { session: activeId, at: { ms: Date.now(), ns: 0 } };
    stateRefreshedForRun = false; // the run's first live step re-reads the state
  }
  // A run claims the session's purpose and opens its execution rows as
  // it starts: the first step frame a run's stream delivers (replayed
  // or live — a reconnect re-delivers the run's own steps) re-reads the
  // state once, so the run details (the original purpose, the plan) are
  // there mid-run.
  let stateRefreshedForRun = true;

  let deletionEpoch = 0;
  const deletedAt = new Map<string, number>();

  async function loadRoster() {
    const epoch = deletionEpoch;
    let all: SessionView[] | null = null;
    // Page the roster until complete (bounded: 5 pages x 100 — beyond
    // that the cap holds and a "show all" control lands later). The
    // cursor is the server's `next_cursor`, passed through — never
    // constructed here (contract-parity); a truncated page without one
    // ends the loop.
    let cursor: string | undefined;
    let incomplete = false;
    for (let page = 0; page < 5; page++) {
      const res = await listSessions(100, cursor);
      if (!res.ok) { incomplete = true; break; }
      all = page === 0 ? res.sessions : [...(all ?? []), ...res.sessions];
      incomplete = res.truncated;
      if (!res.truncated || !res.nextCursor) break;
      cursor = res.nextCursor;
    }
    if (epoch !== deletionEpoch) return; // a stale roster could resurrect a deleted session
    if (all !== null) {
      const active = sessions.find((s) => s.id === activeId);
      if (incomplete && active && !all.some((s) => s.id === active.id)) all.push(active);
      sessions = all;
      rosterError = '';
    } else {
      rosterError = 'daemon';
    }
    // The ward roster rides along (fail-soft: wards are enrichment).
    try {
      const roster = await listWards();
      if (roster) {
        wards = roster.wards
          .map((w) => ({ name: w.name, title: w.canonical_title ?? undefined }));
      }
    } catch {
      /* wards are enrichment; sessions stand alone */
    }
    // The quick chat is ALWAYS there — locally injected when the daemon
    // omits it or the roster call fails (it is created on first send).
    if (!sessions.some((s) => s.id === 'default')) {
      sessions = [
        {
          id: 'default',
          type: 'chat',
          status: 'created',
          is_warden: false,
          updated_at: new Date().toISOString(),
        },
        ...sessions,
      ];
    }
  }

  async function loadTranscript(sessionId: string) {
    const deletion = deletedAt.get(sessionId);
    // FULL reload from seq 0: mounting replaces the cache with the
    // complete history (an incremental read from the saved cursor
    // would blank a remounted Chat when no new rows exist).
    let cursor = 0;
    const rows: ChatMessage[] = [];
    for (;;) {
      const asked = cursor;
      const page = await syncChatMessages(asked, 200, sessionId);
      rows.push(...afterCursor(page.messages, asked));
      cursor = page.nextCursor;
      if (!page.truncated) break;
    }
    if (deletedAt.get(sessionId) !== deletion) return;
    if (sessionId !== 'default' && !sessions.some((s) => s.id === sessionId)) return;
    cursors = { ...cursors, [sessionId]: cursor };
    transcripts = { ...transcripts, [sessionId]: rows };
  }

  /** Initial load: roster + the active session's transcript. */
  async function load() {
    loading = true;
    sendError = '';
    try {
      try {
        const model0 = await getDefaultModel();
        if (model0 && model === '') model = model0;
      } catch {
        /* non-critical */
      }
      await loadRoster();
      await loadTranscript(activeId);
      await loadState(activeId);
    } catch {
      sendError = 'daemon';
    } finally {
      loading = false;
    }
  }

  /** Load the active session's state: the original research purpose, the
   *  execution rows, the goal plan and progress. */
  async function loadState(sessionId: string) {
    const mineState = ++stateGeneration;
    const minePurpose = ++purposeGeneration;
    const state = await getSessionState(sessionId);
    if (sessionId !== activeId) return; // switched away
    if (mineState !== stateGeneration) return; // a newer state response won (no stale totals)
    if (state === null) return; // a FAILED request is not a snapshot: keep what is known
    // The original purpose and the terminal event commit together.
    if (minePurpose === purposeGeneration) originalResearchIntent = state.original_research_intent;
    executions = state.executions ?? [];
    snapshotPlan = state.goal_plan;
    snapshotProgress = state.goal_progress;
		synthesisCandidate = state.synthesis_candidate;
  }

  async function refreshOriginalPurpose(sessionId: string) {
    const mine = ++purposeGeneration;
    const state = await getSessionState(sessionId);
    if (sessionId === activeId && mine === purposeGeneration && state !== null) {
      originalResearchIntent = state.original_research_intent;
    }
  }

  /** Switch the active session (loads its transcript on first visit). */
  async function select(sessionId: string) {
    if (sessionId === activeId) return;
    activeId = sessionId;
    sendError = '';
    originalResearchIntent = undefined;
    run = null;
    stateRefreshedForRun = true; // the previous session's run is not this one's
    executions = [];
    snapshotPlan = undefined;
		snapshotProgress = undefined;
		synthesisCandidate = undefined;
    purposeGeneration++;
    if (!(sessionId in transcripts)) {
      try {
        await loadTranscript(sessionId);
      } catch {
        sendError = 'daemon';
      }
    }
    void loadState(sessionId);
  }

  /** Select a WARD (its unique row): expand it and activate its LAST
   * EXECUTED session — the warden is ensured only when the ward has
   * no sessions at all. Selecting a session row picks that one. */
  async function selectWard(ward: string, isCurrent: () => boolean = () => true) {
    expandedWard = ward;
    const group = groups.wardBots.find((g) => g.ward === ward);
    if (group && group.latestId) {
      await select(group.latestId);
      return;
    }
    const res = await ensureWarden(ward);
    if (!isCurrent()) return;
    if (res.ok) {
      await loadRoster();
      if (!isCurrent()) return;
      expandedWard = ward;
      await select(res.sessionId);
    } else {
      sendError = res.error;
    }
  }

  /** Resolve an older session that is outside the bounded sidebar roster. */
  async function findResearch(id: string, isCurrent: () => boolean) {
    if (sessions.some((s) => s.id === id && s.type === 'research')) return 'found';
    const state = await getSessionState(id);
    if (!isCurrent()) return 'cancelled';
    if (!state?.session || state.session.type !== 'research') return 'missing';
    sessions = [...sessions, state.session];
    return 'found';
  }

  /** [+ New Research]: create a shell session and activate it. */
  async function newResearch(title?: string) {
    const res = await createSession(title);
    if (res.ok) {
      await loadRoster();
      await select(res.session.id);
      return true;
    }
    sendError = res.error;
    return false;
  }

  /** Reconcile after every send outcome, failures included: the
   * transcript re-syncs and the roster re-lists (a ward binding may
   * have changed — the sidebar re-groups). */
  async function reconcile(sessionId = activeId) {
    const deletion = deletedAt.get(sessionId);
    if (deletion !== undefined && !sessions.some((s) => s.id === sessionId)) return;
    try {
      const seen = new Set(transcripts[sessionId] ?? []);
      let cursor = cursors[sessionId] ?? 0;
      for (;;) {
        const asked = cursor;
        const page = await syncChatMessages(asked, 200, sessionId);
        for (const m of afterCursor(page.messages, asked)) if (!seen.has(m)) seen.add(m);
        cursor = page.nextCursor;
        if (!page.truncated) break;
      }
      if (deletedAt.get(sessionId) !== deletion) return;
      cursors = { ...cursors, [sessionId]: cursor };
      transcripts = { ...transcripts, [sessionId]: [...seen] };
      await loadRoster();
      await loadState(sessionId);
    } catch {
      /* next load() surfaces daemon state */
    }
  }

  /** Leave the active session's ward (clears the binding; the session
   * re-groups under Research; the roster refreshes). */
  async function leaveActiveWard() {
    const res = await leaveWard(activeId);
    if (res.ok) {
      await loadRoster();
    } else {
      sendError = res.error;
    }
  }

  /** Clear the ACTIVE session's transcript locally after a daemon clear. */
  function clearedLocally(sessionId: string) {
    transcripts = { ...transcripts, [sessionId]: [] };
    cursors = { ...cursors, [sessionId]: 0 };
    if (sessionId === activeId) {
      // Ignore a state request started before the clear completed.
      stateGeneration++;
      purposeGeneration++;
      originalResearchIntent = undefined;
    }
  }

  async function deletedLocally(sessionId: string) {
    deletedAt.set(sessionId, ++deletionEpoch);
    sessions = sessions.filter((s) => s.id !== sessionId);
    delete transcripts[sessionId];
    delete cursors[sessionId];
    if (activeId === sessionId) await select('default');
  }

  async function deletedWardLocally(ward: string) {
    const removed = sessions.filter((s) => s.ward === ward || (s.id === `ward-${ward}` && !s.ward));
    const activeRemoved = removed.some((s) => s.id === activeId);
    for (const s of removed) deletedAt.set(s.id, ++deletionEpoch);
    sessions = sessions.filter((s) => !removed.some((r) => r.id === s.id));
    wards = wards.filter((w) => w.name !== ward);
    if (expandedWard === ward) expandedWard = null;
    for (const s of removed) { delete transcripts[s.id]; delete cursors[s.id]; }
    if (activeRemoved) await select('default');
    await loadRoster();
    return activeRemoved;
  }

  return {
    load,
    loadRoster,
    select,
    selectWard,
    findResearch,
    leaveActiveWard,
    newResearch,
    reconcile,
    clearedLocally,
    deletedLocally,
    deletedWardLocally,
    get groups() { return groups; },
    get sessions() { return sessions; },
    /** Whether a session id is in the client's roster — the Memory view
     *  offers "Open session" only then (memory-browse D-MB7). */
    knows(id: string) {
      return sessions.some((s) => s.id === id);
    },
    get activeId() { return activeId; },
    get active() { return active; },
    get isResearch() { return isResearch; },
    get activeWard() { return activeWard; },
    get messages() { return transcripts[activeId] ?? []; },
    get cursor() { return cursors[activeId] ?? 0; },
    get model() { return model; },
    set model(value: string) { model = value; },
    get loading() { return loading; },
    get rosterError() { return rosterError; },
    get originalResearchIntent() { return originalResearchIntent; },
    get executions() { return executions; },
    get goalPlan() { return timeline.goalPlan ?? snapshotPlan; },
    get goalProgress() { return timeline.goalProgress ?? snapshotProgress; },
		get synthesisCandidate() { return synthesisCandidate; },
    get timeline() { return timeline; },
    beginRun,
    /** When the run of the ACTIVE session began (epoch ms), or null: the
     *  anchor for "live" reads of the timeline — only frames received at
     *  or after it belong to this run (the previous run's narration must
     *  never pass for the new one's). */
    get runSince() { return run && run.session === activeId ? run.at.ms : null; },
    get transcriptEpoch() { return transcriptEpoch; },
    get expandedWard() { return expandedWard; },
    isRunning(id: string) {
      return sessions.some((s) => s.id === id && s.run === 'running');
    },
    set expandedWard(value: string | null) { expandedWard = value; },
    get sendError() { return sendError; },
    set sendError(value: string) { sendError = value; },
  };
}

export type Sessions = ReturnType<typeof createSessions>;
