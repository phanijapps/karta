<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import { Square } from '@lucide/svelte';
  import { cancelSession, lookupSessionState } from '../../shared/api/client';
  import type { Timeline } from '../../shared/sse/timeline.svelte';
  import type { ComposerRunSnapshot } from './composer-activity.svelte';

  let { sessionId, timeline, sending, onnotice, onstopfocus, onactivity, onsnapshot }: {
    sessionId: string; timeline: Timeline; sending: boolean;
    onnotice: (message: string) => void; onstopfocus: () => void;
    onactivity?: (sessionId: string, active: boolean | undefined) => void;
    onsnapshot?: (sessionId: string, snapshot: ComposerRunSnapshot | null) => void;
  } = $props();

  let runId = $state<string>();
  let verified = $state(false);
  let stop = $state<{ id: string; accepted: boolean }>();
  let snapshotRequest: AbortController | undefined;
  let stopRequest: AbortController | undefined;
  let destroyed = false;
  let wasConnected = false;

  async function refresh(replace = false) {
    if (destroyed || (snapshotRequest && !replace)) return;
    snapshotRequest?.abort();
    const request = new AbortController();
    snapshotRequest = request;
    const deadline = setTimeout(() => request.abort(), 2500);
    const result = await lookupSessionState(sessionId, request.signal);
    const state = result.status === 'found' ? result.state : null;
    clearTimeout(deadline);
    if (destroyed || snapshotRequest !== request) return;
    snapshotRequest = undefined;
    verified = !!state;
    runId = state?.cancellable_run_id;
    if (stop && runId && runId !== stop.id) {
      stopRequest?.abort();
      stopRequest = undefined;
      stop = undefined;
    } else if (stop?.accepted && state && !state.executions?.some(
      (execution) => execution.role === 'root' && execution.status === 'running',
    )) stop = undefined;
    if (onsnapshot) {
      const root = state?.executions?.filter((execution) => execution.role === 'root').at(-1);
      onsnapshot(sessionId, result.status !== 'unavailable' ? {
        runId,
        finishing: root?.status === 'running',
        terminalAt: root?.finished_at ? Date.parse(root.finished_at) : 0,
      } : null);
    }
  }

  function invalidate(report = false) {
    snapshotRequest?.abort();
    snapshotRequest = undefined;
    verified = false;
    runId = undefined;
    if (report) onsnapshot?.(sessionId, null);
  }

  $effect(() => {
    const connected = timeline.connected;
    const localSend = sending;
    untrack(() => {
      if (!connected) invalidate(wasConnected);
      wasConnected = connected;
      void refresh(true);
    });
    // A bounded fallback covers a lost frame or a start during SSE replay.
    const poll = setInterval(() => void refresh(), localSend ? 500 : 2000);
    return () => clearInterval(poll);
  });

  $effect(() => {
    const active = runId || stop ? true : verified ? false : undefined;
    untrack(() => onactivity?.(sessionId, active));
  });

  $effect(() => timeline.onFrame((event) => {
    if (!event.replayed && event.kind === 'session') void refresh(true);
  }));

  onDestroy(() => {
    destroyed = true;
    invalidate();
    stopRequest?.abort();
  });

  async function requestStop() {
    const id = runId;
    if (!id || stop) return;
    stop = { id, accepted: false };
    onstopfocus();
    const request = new AbortController();
    stopRequest = request;
    const deadline = setTimeout(() => request.abort(), 5000);
    const accepted = await cancelSession(sessionId, id, request.signal);
    clearTimeout(deadline);
    if (destroyed || stopRequest !== request) return;
    if (accepted) {
      stop = { id, accepted: true };
      onnotice('Stop requested.');
    } else {
      invalidate();
    }
    await refresh(true);
    if (destroyed || stopRequest !== request) return;
    stopRequest = undefined;
    if (!accepted) {
      stop = undefined;
      if (runId === id) onnotice('Could not stop the run. Try again.');
    }
  }
</script>

<svelte:window onoffline={() => invalidate(true)} ononline={() => void refresh(true)} />

{#if stop && (!runId || runId === stop.id)}
  <button type="button" class="stop-btn" disabled aria-label="Stopping run" title="Stopping run"><Square size={14} /></button>
{:else if runId}
  <button type="button" class="stop-btn" onclick={() => void requestStop()} disabled={!!stop} aria-label="Stop run" title="Stop run"><Square size={14} /></button>
{/if}

<style>
  .stop-btn {
    display: grid; place-items: center; width: 2.1rem; height: 2.1rem;
    border-radius: var(--ds-radius-control); border: 1px solid var(--ds-color-border-strong);
    background: var(--ds-color-surface); color: var(--ds-color-danger-text); flex-shrink: 0;
  }
  .stop-btn:enabled:hover { background: var(--ds-color-danger-soft); border-color: transparent; }
</style>
