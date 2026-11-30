<script lang="ts">
  // The Graph pane (memory-browse): browse (prefix, coarse root — `other`
  // included — or a precise type expanded to its descendants) and a centred
  // view: the anchor, its depth-1 neighbourhood (drawing + list), the
  // records referencing it, a breadcrumb with back. The list is the
  // keyboard surface: ↑/↓ move, Enter opens, Backspace/Alt+← goes back (at
  // the root, back to the listing); a persistent status line names the
  // centre. Every async path carries a captured signal and a latest check;
  // refresh re-runs what is on screen. Read-only.
  import { createLatest, entityNames, neighbourRows, statusLine, typeLabel, type Entity, type NeighbourRel, type NeighbourRow, type Dossier } from './memory-rules';
  import { untrack } from 'svelte';
  import { getKnowledgeEntity, searchKnowledgeEntities, type MemoryRecord } from '../../shared/api/client';
  import Neighbourhood from './Neighbourhood.svelte';
  import RelationshipInspector from './RelationshipInspector.svelte';

  let { revision, onloaded, onopenSession, sessionKnown, onregistry }: {
    revision: number;
    onloaded: () => void;
    onopenSession?: (sessionId: string) => void;
    sessionKnown: (id: string) => boolean;
    onregistry?: () => void; // the registry card, through the app
  } = $props();

  // the seven coarse roots (domain.EntityRoots' canonical order); an empty value browses any
  const ROOTS = ['', 'person', 'project', 'tool', 'organization', 'place', 'concept', 'other'];
  const BROWSE_LIMIT = 24;

  let query = $state('');
  let root = $state('');
  let precise = $state('');
  let listing = $state<Entity[] | null>(null);
  let listingLoading = $state(false);
  let listingError = $state('');
  let dossierError = $state(''); // the centred view's own error, cleared on its success
  let centreId = $state<string | null>(null);
  let dossier = $state<Dossier | null>(null);
  let centreState = $state<'idle' | 'loading' | 'loaded' | 'failed' | 'notfound'>('idle');
  let rows = $state<NeighbourRow[]>([]);
  let history = $state<{ id: string; name: string }[]>([]);
  let cursor = $state(-1);
  let listEls: HTMLButtonElement[] = [];
  let chipEls: HTMLButtonElement[][] = []; // per neighbour row, its relationship chips
  let selected: string | null = $state(null); // the selected relationship id (the inspector)
  let selectedRow = $state(-1);
  let headerEl = $state<HTMLElement>();
  let searchEl = $state<HTMLInputElement>();
  let listController: AbortController | undefined;
  let centreController: AbortController | undefined;
  let lookupController: AbortController | undefined;
  const listLatest = createLatest();
  const centreLatest = createLatest();
  const lookupLatest = createLatest();

  async function browse() {
    invalidateLookup();
    listController?.abort();
    listController = new AbortController();
    const token = listLatest.next();
    listingLoading = true;
    listingError = '';
    const res = await searchKnowledgeEntities({ q: query.trim() || undefined, type: root || undefined, ontology_type: precise.trim() || undefined, limit: BROWSE_LIMIT }, listController.signal);
    if (!listLatest.isCurrent(token) || (!res.ok && res.aborted)) return;
    listingLoading = false;
    if (res.ok) {
      listing = res.value.items;
      if (!centreId) onloaded(); // freshness is stamped only for the listing on screen
    } else {
      listingError = res.error; // the last listing stays
    }
  }

  // Any newer navigation owns the pane: a pending chip lookup is aborted and
  // invalidated (its late answer must never move the view — G2c P1-3).
  function invalidateLookup() {
    lookupController?.abort();
    lookupLatest.next();
    selected = null; // a navigation closes the inspector (its pending request is cancelled by its own guard)
  }

  async function centre(id: string, push = true) {
    invalidateLookup();
    centreController?.abort();
    centreController = new AbortController();
    const token = centreLatest.next();
    if (push) { // the visited stack INCLUDING the current (its name fills in once loaded)
      history = [...history.slice(0, cursor + 1), { id, name: id }];
      cursor = history.length - 1;
    }
    centreId = id;
    // ONLY a same-entity refresh keeps the current dossier on screen while the
    // new one loads; Back or a breadcrumb to ANOTHER entity clears it, so a
    // failed navigation never shows the wrong entity (G2c P1-2).
    const refresh = !push && dossier?.entity?.id === id;
    dossierError = '';
    if (!refresh) {
      centreState = 'loading';
      dossier = null;
      rows = [];
    }
    const res = await getKnowledgeEntity(id, { depth: 1, limit: 24 }, centreController.signal);
    if (!centreLatest.isCurrent(token) || (!res.ok && res.aborted)) return;
    if (res.ok) {
      dossier = res.value;
      rows = res.value.entity ? neighbourRows(res.value, res.value.entity.id, entityNames(res.value)) : [];
      if (res.value.entity && history[cursor]?.id === id) history[cursor] = { id, name: res.value.entity.name };
      centreState = 'loaded';
      onloaded();
      queueMicrotask(() => headerEl?.focus());
    } else if (refresh && !res.error.includes('does not exist')) {
      dossierError = res.error; // the same dossier stays; the error is shown beside it
    } else {
      centreState = res.error.includes('does not exist') ? 'notfound' : 'failed';
      dossier = null;
      dossierError = res.error;
    }
  }

  /** Back: to the previous centre; at the root, to the listing. */
  function back() {
    invalidateLookup();
    if (cursor > 0) {
      cursor -= 1;
      void centre(history[cursor].id, false);
      return;
    }
    if (cursor === 0) {
      centreController?.abort();
      centreId = null;
      centreState = 'idle';
      dossier = null;
      history = [];
      cursor = -1;
      queueMicrotask(() => searchEl?.focus());
    }
  }

  /** Called by the view when a record's entity chip is activated: a name
   *  resolves through prefix search; an id centres directly. */
  export async function centreOn(ref: string) {
    if (ref.startsWith('ent_')) { void centre(ref); return; }
    lookupController?.abort(); // a newer lookup owns the resolution; unmount cancels
    lookupController = new AbortController();
    const token = lookupLatest.next();
    const res = await searchKnowledgeEntities({ q: ref, limit: 1 }, lookupController.signal);
    if (!lookupLatest.isCurrent(token) || (!res.ok && res.aborted)) return;
    if (res.ok && res.value.items[0]) void centre(res.value.items[0].id);
    else if (!res.ok) { query = ref; void browse(); }
    else { query = ref; void browse(); } // no exact match: browse by that prefix
  }

  function onListKey(event: KeyboardEvent, index: number) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      const next = (index + (event.key === 'ArrowDown' ? 1 : rows.length - 1)) % rows.length;
      listEls[next]?.focus();
    } else if (event.key === 'Enter') {
      event.preventDefault();
      void centre(rows[index].id);
    } else if (event.key === 'ArrowRight') { // → on a row: its relationship chips (the evidence)
      event.preventDefault();
      selectedRow = index;
      chipEls[index]?.[0]?.focus();
    } else if (event.key === 'Backspace' || (event.altKey && event.key === 'ArrowLeft')) {
      event.preventDefault();
      back();
    }
  }

  /** A chip: Enter/Space opens the inspector for that relationship; ← returns
   *  to the row; ↑/↓ move between the row's chips (wrapping) — and a newer
   *  selection cancels the inspector's pending request (its latest guard). */
  function onChipKey(event: KeyboardEvent, rowIndex: number, chipIndex: number, rel: NeighbourRel) {
    const chips = chipEls[rowIndex] ?? [];
    switch (event.key) {
      case 'Enter':
      case ' ':
        event.preventDefault();
        selectedRow = rowIndex;
        selected = rel.id;
        break;
      case 'ArrowLeft':
      case 'Escape':
        event.preventDefault();
        selected = null;
        listEls[rowIndex]?.focus();
        break;
      case 'ArrowDown':
      case 'ArrowRight':
        event.preventDefault();
        chips[(chipIndex + 1) % chips.length]?.focus();
        break;
      case 'ArrowUp':
        event.preventDefault();
        chips[(chipIndex - 1 + chips.length) % chips.length]?.focus();
        break;
    }
  }

  function closeInspector() {
    selected = null;
    if (selectedRow >= 0) {
      listEls[selectedRow]?.focus();
    }
  }

  // The header's shortcuts act only when the header ITSELF is the target —
  // a button inside it keeps its own Enter/Space.
  function onHeaderKey(event: KeyboardEvent) {
    if (event.target !== event.currentTarget) return;
    if (event.key === 'Backspace' || (event.altKey && event.key === 'ArrowLeft')) { event.preventDefault(); back(); }
    else if (event.key === 'ArrowDown' || event.key === 'Enter') { event.preventDefault(); listEls[0]?.focus(); }
  }

  $effect(() => {
    revision;
    untrack(() => { // the refresh re-runs what is on screen: the listing, or the dossier in place
      if (centreId) void centre(centreId, false);
      else void browse();
    });
  });
  $effect(() => () => { listController?.abort(); centreController?.abort(); lookupController?.abort(); });

  const listingMessage = $derived.by(() => {
    const parts = [query.trim() ? `prefix “${query.trim()}”` : '', root ? `the root ${root}` : '', precise.trim() ? `the type ${precise.trim()}` : ''].filter(Boolean);
    return parts.length ? `No entities match ${parts.join(', ')}.` : 'No entities yet.';
  });
  const header = $derived(dossier?.entity ? { name: dossier.entity.name, type: typeLabel(dossier.entity), aliases: dossier.entity.aliases ?? [], mentions: dossier.entity.mention_count } : null);
  const records = $derived<MemoryRecord[]>(dossier?.records.items ?? []);
  const backLabel = $derived(cursor > 0 ? '← back' : '← all entities');
</script>

<div class="pane">
  {#if !centreId}
    <form class="browse" aria-label="Browse entities" onsubmit={(e) => { e.preventDefault(); void browse(); }}>
      <label class="q"><span>Prefix</span><input type="search" bind:this={searchEl} bind:value={query} oninput={() => void browse()} maxlength="512" placeholder="Browse entities by name" /></label>
      <label><span>Root</span>
        <select bind:value={root} onchange={() => void browse()}>
          {#each ROOTS as r (r)}<option value={r}>{r === '' ? 'any root' : r}</option>{/each}
        </select>
      </label>
      <label><span>Precise type</span><input bind:value={precise} oninput={() => void browse()} maxlength="64" placeholder="expanded to descendants" /></label>
    </form>
    {#if listingLoading && listing === null}
      <p class="muted" role="status">Loading entities…</p>
    {:else if listingError}
      <p class="state" role="alert">{listingError} <button class="link" onclick={() => void browse()}>retry</button></p>
    {/if}
    {#if listing}
      {#if listing.length === 0 && !listingError}
        <p class="state" role="status">{listingMessage}</p>
      {:else}
        <ul class="listing" aria-label="Entities" aria-busy={listingLoading}>
          {#each listing as e (e.id)}
            <li><button class="entity-row" onclick={() => centre(e.id)}><span class="name">{e.name}</span><span class="muted"> · {typeLabel(e)} · {e.mention_count} mention{e.mention_count === 1 ? '' : 's'}</span></button></li>
          {/each}
        </ul>
        {#if listing.length >= BROWSE_LIMIT}<p class="muted refine">Top {listing.length} shown — refine to narrow.</p>{/if}
      {/if}
    {/if}
  {:else if centreState === 'loading'}
    <p class="muted" role="status">Loading entity…</p>
  {:else if centreState === 'notfound'}
    <p class="state" role="alert">That entity no longer exists. <button class="link" onclick={back}>{backLabel}</button></p>
  {:else if centreState === 'failed'}
    <p class="state" role="alert">{dossierError} <button class="link" onclick={() => centreId && centre(centreId, false)}>retry</button></p>
  {:else if header && dossier}
    <!-- The centre header is the focus target after a re-centre; its keys
         route (Backspace/Alt+← back, ↓/Enter into the neighbour list) — a
         focusable group by design (memory-browse "Keyboard and screen reader"). -->
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div class="centre" role="group" aria-label="Centred entity" tabindex="-1" bind:this={headerEl} onkeydown={onHeaderKey} aria-describedby="mem-status">
      <div class="crumbs">
        <button class="link" onclick={back}>{backLabel}</button>
        {#if history.length > 1}
          <nav aria-label="Visited entities">{#each history.slice(0, cursor + 1) as h, i (h.id + i)}<span class="crumb">{#if i < cursor}<button class="link" onclick={() => { cursor = i; centre(h.id, false); }}>{h.name}</button>{:else}<b>{header.name}</b>{/if}{#if i < cursor} ›{/if}</span>{/each}</nav>
        {/if}
      </div>
      <h2>{header.name}</h2>
      <p class="muted">{header.type}{#if header.aliases.length} · aliases: {header.aliases.join(', ')}{/if} · {header.mentions} mention{header.mentions === 1 ? '' : 's'}</p>
      <p id="mem-status" class="muted status">{statusLine(header.name, header.type, rows.length)}</p>
    </div>
    {#if dossierError}<p class="state inline" role="alert">Could not refresh — showing the previous view. {dossierError} <button class="link" onclick={() => centreId && centre(centreId, false)}>retry</button></p>{/if}
    <div class="neighbourhood" class:with-inspector={selected !== null}>
      <Neighbourhood anchorName={header.name} {rows} selectedId={selected} />
      {#if rows.length === 0}
        <p class="muted">No relationships link this entity yet.</p>
      {:else}
        <ul class="neighbours" aria-label="Neighbours">
          {#each rows as row, i (row.id)}
            <li class="neighbour-row">
              <button class="neighbour" bind:this={listEls[i]} onclick={() => centre(row.id)} onkeydown={(e) => onListKey(e, i)} aria-describedby={row.rels.length ? `chips-${i}` : undefined}>
                <span class="dir" aria-label={row.rels.every((r) => r.direction === 'out') ? 'to' : row.rels.every((r) => r.direction === 'in') ? 'from' : 'both'}>{row.rels.every((r) => r.direction === 'out') ? '→' : row.rels.every((r) => r.direction === 'in') ? '←' : '↔'}</span>
                <span class="name">{row.name}</span>
                <span class="verb">{row.rels.map((r) => r.verb).join(', ')}</span>
                <span class="muted">confidence {Math.max(...row.rels.map((r) => r.confidence)).toFixed(2)}</span>
              </button>
              {#if row.rels.length}
                <span class="chips" id={`chips-${i}`} aria-label="Relationships — press → on the row to reach them">
                  {#each row.rels as rel, j (rel.id)}
                    {@const chips = (chipEls[i] = chipEls[i] ?? [])}
                    <button
                      class="chip rel"
                      bind:this={chips[j]}
                      aria-pressed={selected === rel.id ? 'true' : 'false'}
                      aria-label={`${rel.verb} ${rel.direction === 'out' ? 'to' : 'from'} ${row.name} — evidence`}
                      onclick={() => { selectedRow = i; selected = rel.id; }}
                      onkeydown={(e) => onChipKey(e, i, j, rel)}
                      title="Inspect the evidence">{rel.verb}</button>
                  {/each}
                </span>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </div>
    {#if selected !== null}
      <RelationshipInspector relationshipId={selected} {onopenSession} {sessionKnown} {onregistry} onclose={closeInspector} />
    {/if}
    <section class="records" aria-label="Records referencing {header.name}">
      <h3>Records referencing {header.name} ({records.length})</h3>
      {#if records.length === 0}<p class="muted">None.</p>{/if}
      <ul>
        {#each records as rec (rec.id)}
          <li><span class="chip">{rec.kind}</span> {rec.content} <span class="muted">· confidence {rec.confidence.toFixed(2)}</span></li>
        {/each}
      </ul>
    </section>
  {/if}
</div>

<style>
  .pane { display: grid; gap: .8rem; }
  .browse { display: flex; flex-wrap: wrap; gap: .6rem; align-items: end; }
  .browse label { display: grid; gap: .15rem; font-size: .78rem; color: var(--ds-color-muted); }
  .browse .q { flex: 1 1 16rem; }
  .browse input, .browse select { font: inherit; padding: .4rem .6rem; border-radius: var(--ds-radius-control); border: 1px solid var(--ds-color-border); background: var(--ds-color-field); color: var(--ds-color-text); min-height: 2.25rem; }
  .browse input:focus-visible, .browse select:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 1px; }
  .listing { list-style: none; margin: 0; padding: 0; display: grid; gap: .3rem; }
  .entity-row { width: 100%; text-align: left; background: var(--ds-color-surface); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); padding: .5rem .8rem; color: var(--ds-color-text); font: inherit; cursor: pointer; min-height: 2.25rem; }
  .entity-row:hover, .entity-row:focus-visible { border-color: var(--ds-color-accent); }
  .entity-row:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 1px; }
  .centre:focus { outline: none; }
  .centre h2 { margin: .3rem 0 .1rem; font-size: 1.2rem; }
  .crumbs { display: flex; gap: .8rem; align-items: center; font-size: .8rem; flex-wrap: wrap; }
  .crumb .link, .link { background: none; border: none; color: var(--ds-color-accent-text); padding: 0; font: inherit; cursor: pointer; }
  .status { font-size: .8rem; margin: .2rem 0 0; }
  .neighbourhood { display: grid; grid-template-columns: minmax(220px, 320px) 1fr; gap: 1rem; align-items: start; }
  @media (max-width: 640px) { .neighbourhood { grid-template-columns: 1fr; } }
  .neighbours { list-style: none; margin: 0; padding: 0; display: grid; gap: .25rem; }
  .neighbour { display: grid; grid-template-columns: 1.2rem 1fr auto auto; gap: .5rem; align-items: baseline; width: 100%; text-align: left; background: var(--ds-color-surface); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); padding: .35rem .6rem; color: var(--ds-color-text); font: inherit; cursor: pointer; min-height: 2.25rem; }
  .neighbour:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 1px; }
  .dir { color: var(--ds-color-muted); }
  .verb { font-family: var(--ds-font-control); font-size: .78rem; color: var(--ds-color-muted); }
  .neighbour-row { display: grid; grid-template-columns: 1fr; gap: .2rem; }
  .chips { display: flex; flex-wrap: wrap; gap: .3rem; padding-left: 1.7rem; }
  .chip.rel { font: inherit; font-size: .72rem; font-family: var(--ds-font-control); padding: .1rem .5rem; border-radius: var(--ds-radius-pill); border: 1px solid var(--ds-color-border); background: var(--ds-color-field); color: var(--ds-color-text); cursor: pointer; min-height: 1.5rem; }
  .chip.rel[aria-pressed='true'] { border-color: var(--ds-color-accent); background: var(--ds-color-accent-soft); }
  .chip.rel:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 1px; }
  .records h3 { margin: 0 0 .3rem; font-size: .95rem; }
  .records ul { margin: 0; padding-left: 1.1rem; display: grid; gap: .3rem; font-size: .88rem; }
  .chip { font-size: .72rem; padding: .05rem .45rem; border-radius: var(--ds-radius-pill); border: 1px solid var(--ds-color-border); background: var(--ds-color-field); }
  .state { border: 1px dashed var(--ds-color-border); border-radius: var(--ds-radius-control); padding: .8rem 1rem; margin: 0; background: var(--ds-color-surface); }
  .state.inline { font-size: .82rem; }
  .refine { margin: 0; font-size: .8rem; }
</style>
