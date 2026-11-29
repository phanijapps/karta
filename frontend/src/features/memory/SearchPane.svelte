<script lang="ts">
  // The Search pane (memory-browse): the agent's hybrid recall with its
  // filters. Debounced; a new query aborts the previous request and a
  // latest-request guard drops stale answers; unmount cancels. Honest
  // states: loading, "no memories match" (the one empty state — an empty
  // database is not claimed), daemon unreachable vs an HTTP error, a full
  // page's refine prompt. Read-only.
  import { untrack } from 'svelte';
  import { createLatest, DEFAULT_FILTERS, RECALL_KINDS, toRecallParams, type SearchFilters } from './memory-rules';
  import { searchMemoryRecords, type RecallHit } from '../../shared/api/client';
  import RecordCard from './RecordCard.svelte';

  let { revision, onopenSession, onloaded, sessionKnown, oncentre }: {
    revision: number;
    onopenSession: (sessionId: string) => void;
    onloaded: () => void;
    sessionKnown: (id: string) => boolean;
    oncentre: (entityRef: string) => void; // → the Graph pane, centred
  } = $props();

  let filters = $state<SearchFilters>({ ...DEFAULT_FILTERS });
  let hits = $state<RecallHit[] | null>(null);
  let loading = $state(false);
  let transport = $state(''); // a failed call's words (unreachable or HTTP); "" when the data is fresh
  let ran = $state(false);
  let tagsText = $state('');
  let debounce: ReturnType<typeof setTimeout> | undefined;
  let controller: AbortController | undefined;
  const latest = createLatest();

  async function run() {
    const q = filters.query.trim();
    if (!q) { hits = null; ran = false; transport = ''; return; }
    controller?.abort();
    controller = new AbortController();
    const token = latest.next();
    loading = true;
    transport = ''; // a failed call's words go here; the last data stays
    const res = await searchMemoryRecords(toRecallParams(filters), controller.signal);
    if (!latest.isCurrent(token) || (!res.ok && res.aborted)) return; // a newer query owns the pane
    loading = false;
    ran = true;
    if (res.ok) {
      hits = res.value.items;
      onloaded(); // freshness is stamped only for data on screen
    } else {
      transport = res.error; // shown inline; the previous hits stay
    }
  }

  /** The view's refresh: run now — outside the effect's tracking (run()
   *  reads the filters synchronously; tracking them would re-run on every
   *  keystroke and bypass the debounce). */
  function rerun() {
    untrack(() => void run());
  }

  function schedule() {
    clearTimeout(debounce);
    debounce = setTimeout(() => void run(), 200);
  }

  function clearFilters() {
    filters = { ...DEFAULT_FILTERS, query: filters.query };
    schedule();
  }

  function toggleKind(kind: SearchFilters['kinds'][number], on: boolean) {
    filters.kinds = on ? [...filters.kinds, kind] : filters.kinds.filter((k) => k !== kind);
    schedule();
  }

  $effect(() => { revision; rerun(); }); // the view's refresh
  $effect(() => () => { controller?.abort(); clearTimeout(debounce); }); // unmount cancels and drops the pending run

  const full = $derived(!!hits && hits.length >= filters.limit);
  const activeFilters = $derived([
    filters.kinds.length ? `kinds ${filters.kinds.join(', ')}` : '',
    filters.tags.length ? `tags ${filters.tags.join(', ')}` : '',
    filters.subject ? `subject ${filters.subject}` : '',
    filters.entity ? `entity ${filters.entity}` : '',
    filters.since ? `since ${filters.since}` : '',
    filters.until ? `until ${filters.until}` : '',
  ].filter(Boolean).join(' · '));
  const noMatchMessage = $derived(`No memories match “${filters.query.trim()}”${activeFilters ? ` with ${activeFilters}` : ''}.`);
</script>

<div class="pane">
  <form class="filters" aria-label="Recall filters" onsubmit={(e) => { e.preventDefault(); void run(); }}>
    <label class="query">
      <span class="visually-hidden">Query</span>
      <input type="search" bind:value={filters.query} oninput={schedule} placeholder="Search memory — the agent's recall" maxlength="512" aria-label="Query" />
    </label>
    <details class="more">
      <summary>Filters{#if activeFilters} · {activeFilters}{/if}</summary>
      <fieldset>
        <legend>Kinds</legend>
        {#each RECALL_KINDS as k (k)}
          <label class="check"><input type="checkbox" checked={filters.kinds.includes(k)} onchange={(e) => toggleKind(k, (e.currentTarget as HTMLInputElement).checked)} /> {k}</label>
        {/each}
      </fieldset>
      <label>Tags (comma-separated)<input bind:value={tagsText} oninput={() => { filters.tags = tagsText.split(',').map((t) => t.trim()).filter(Boolean); schedule(); }} /></label>
      <label>Subject<input bind:value={filters.subject} oninput={schedule} /></label>
      <label>Entity id<input bind:value={filters.entity} oninput={schedule} /></label>
      <label>Since<input type="date" bind:value={filters.since} onchange={schedule} /></label>
      <label>Until<input type="date" bind:value={filters.until} onchange={schedule} /></label>
      <button type="button" onclick={clearFilters}>Clear filters</button>
    </details>
  </form>

  {#if !filters.query.trim()}
    <p class="muted hint">Type to search what Alaya knows. The ranking, filters and lanes are exactly what an agent's <code>memory_recall</code> gets.</p>
  {:else if loading && hits === null}
    <p class="muted" role="status">Searching…</p>
  {:else if transport && hits === null}
    <p class="state" role="alert">{transport} <button class="link" onclick={() => void run()}>retry</button></p>
  {:else if ran && hits && hits.length === 0}
    <div class="state" role="status">
      <p>{noMatchMessage}</p>
      <button class="link" onclick={clearFilters}>Clear filters</button>
    </div>
  {:else if hits}
    {#if transport}<p class="state inline" role="alert">Could not refresh — showing the previous results. {transport} <button class="link" onclick={() => void run()}>retry</button></p>{/if}
    <div class="results" aria-label="Memory records" aria-busy={loading}>
      {#each hits as h (h.record.id)}
        <RecordCard hit={h} onopenSession={sessionKnown(h.record.provenance.session_id ?? '') ? onopenSession : undefined} {oncentre} />
      {/each}
    </div>
    {#if full}<p class="muted refine">Top {hits.length} shown — refine to narrow.</p>{/if}
  {/if}
</div>

<style>
  .pane { display: grid; gap: .8rem; }
  .filters { display: grid; gap: .5rem; }
  .query input { width: 100%; font: inherit; padding: .5rem .7rem; border-radius: var(--ds-radius-control); border: 1px solid var(--ds-color-border); background: var(--ds-color-field); color: var(--ds-color-text); min-height: 2.25rem; }
  .query input:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 1px; }
  .more summary { cursor: pointer; color: var(--ds-color-muted); min-height: 1.5rem; display: flex; align-items: center; }
  .more fieldset { border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); display: grid; gap: .5rem; padding: .6rem .8rem; margin: .4rem 0 0; }
  .more label { display: grid; gap: .15rem; font-size: .82rem; color: var(--ds-color-muted); }
  .more label input:not([type='checkbox']) { font: inherit; padding: .25rem .4rem; border-radius: 4px; border: 1px solid var(--ds-color-border); background: var(--ds-color-field); color: var(--ds-color-text); }
  .check { display: inline-flex !important; gap: .35rem; align-items: center; margin-right: .7rem; }
  .results { display: grid; gap: .6rem; }
  .state { border: 1px dashed var(--ds-color-border); border-radius: var(--ds-radius-control); padding: .8rem 1rem; margin: 0; color: var(--ds-color-text); background: var(--ds-color-surface); }
  .state.inline { font-size: .82rem; }
  .state p { margin: 0 0 .3rem; }
  .hint { margin: 0; }
  .refine { margin: 0; font-size: .8rem; }
  .link { background: none; border: none; color: var(--ds-color-accent-text); padding: 0; font: inherit; cursor: pointer; text-decoration: underline; }
  .visually-hidden { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); }
</style>
