// Live activity, derived from timeline FRAMES (not transcript rows): the
// model's narration as it happens and the tool calls as they land. Pure —
// no store access, no DOM; unit-tested. The transcript refresh follows
// ~120ms behind these frames, so this is what makes a 90s turn read as
// work rather than a stall: the engine already emits the plan in every
// `agent_step`; the UI was discarding it until a row persisted.

export type LiveLine = {
  id: string;
  /** The model's own words (plan, pivot, finding) — never an `engine:` line. */
  text: string;
  at: number;
};

export type LiveTool = {
  id: string;
  name: string;
  /** Running until a result frame/row lands for the same call. */
  done: boolean;
  at: number;
};

export type LiveActivity = {
  /** Newest last. Bounded: the last few lines of the current execution's reasoning. */
  lines: LiveLine[];
  /** Tool calls in arrival order for the live execution; done ones age out. */
  tools: LiveTool[];
  /** The execution the live work belongs to ("" when none is running). */
  executionId: string;
};

export const LIVE_LINES = 4;
export const LIVE_TOOLS = 8;

const isEngineLine = (t: string) => t.startsWith('engine:') || t.startsWith('Pre-execution') || t.startsWith('hook ');

type Frame = { id: string; kind: string; text?: string; executionId?: string; agent?: string; tool?: string; receivedAt?: number; timestamp?: unknown };

/** One frame → the next activity state (pure; returns the same object when nothing changed). */
export function reduceLive(prev: LiveActivity, ev: Frame): LiveActivity {
  const exec = ev.executionId ?? '';
  // A terminal frame for the live execution ends the live view.
  if (ev.kind === 'session' && exec && exec === prev.executionId && /completed|failed|cancelled/i.test(ev.text ?? '')) {
    return { ...prev, executionId: '', tools: prev.tools.map((t) => ({ ...t, done: true })) };
  }
  if (ev.kind === 'agent_step') {
    const text = (ev.text ?? '').trim();
    if (!text || isEngineLine(text)) return prev;
    const line: LiveLine = { id: ev.id, text, at: ev.receivedAt ?? Date.now() };
    const lines = [...prev.lines.filter((l) => l.id !== ev.id), line].slice(-LIVE_LINES);
    return { lines, tools: prev.tools, executionId: exec || prev.executionId };
  }
  if (ev.kind === 'tool_call') {
    const name = ev.tool ?? ((ev.text || '').trim() || 'tool');
    // The frame IS the result (the engine publishes after PostToolUse), so a
    // tool_call frame is a completed call; it flashes as done.
    const tool: LiveTool = { id: ev.id, name, done: true, at: ev.receivedAt ?? Date.now() };
    const tools = [...prev.tools.filter((t) => t.id !== ev.id), tool].slice(-LIVE_TOOLS);
    return { lines: prev.lines, tools, executionId: exec || prev.executionId };
  }
  return prev;
}

export function emptyLive(): LiveActivity {
  return { lines: [], tools: [], executionId: '' };
}

/** Fold a frame list (replay + live) into one activity state. */
export function deriveLive(frames: ReadonlyArray<Frame>): LiveActivity {
  return frames.reduce(reduceLive, emptyLive());
}

/** The friendly verb for a tool name in the live rail ("Ran shell", "Read …"). */
export function liveToolVerb(name: string): string {
  const n = name.toLowerCase();
  if (n === 'shell' || n.endsWith('_shell')) return 'Ran shell';
  if (n === 'read' || n.endsWith('_read_file') || n.endsWith('_read_delegation')) return 'Read';
  if (n === 'write' || n.endsWith('_write')) return 'Wrote';
  if (n.startsWith('delegate_') || n === 'delegate_agent') return 'Delegated';
  if (n.includes('search')) return 'Searched';
  if (n.startsWith('karta_')) return `Called ${name}`;
  return `Called ${name}`;
}

/** Shorten a line for the rail: first sentence, capped. */
export function liveLinePreview(text: string, max = 220): string {
  const t = text.replace(/\s+/g, ' ').trim();
  if (t.length <= max) return t;
  const stop = t.slice(0, max).search(/[.!?](\s|$)/g);
  const cut = stop > 60 ? stop + 1 : max;
  return t.slice(0, cut).trimEnd() + (cut < t.length ? '…' : '');
}
