<script lang="ts">
  // The Memory view (memory-browse): a main-navigation destination with two
  // APG tabs — Search (records, the agent's recall) and Graph (entities and
  // their neighbourhood). Read-only: GETs only. Freshness is honest: an
  // "as of" stamp and a refresh; no live push in this slice. The semantic
  // recall notice comes from /healthz (off with a reason, or unknown).
  import { onMount, tick } from 'svelte';
  import { RefreshCw } from '@lucide/svelte';
  import { getHealth } from '../../shared/api/client';
  import SearchPane from './SearchPane.svelte';
  import GraphPane from './GraphPane.svelte';

  type Tab = 'search' | 'graph';
  const TABS: Tab[] = ['search', 'graph'];

  let { onopenSession, sessionKnown, onregistry }: {
    onopenSession: (sessionId: string) => void;
    sessionKnown: (id: string) => boolean; // the app's roster — "Open session" only when true
    onregistry?: () => void; // the registry card — through the app (never a cross-feature import)
  } = $props();

  let tab = $state<Tab>('search');
  let graph = $state<GraphPane>(); // bound below — a record's entity chip centres it
  let asOf = $state<string>('');
  let revision = $state(0); // bumping it asks every pane to refetch
  type Embeddings = { state: 'on' | 'off' | 'unknown'; reason: string };
  let embeddings = $state<Embeddings>({ state: 'unknown', reason: '' });
  const tabEls: Record<Tab, HTMLButtonElement | undefined> = { search: undefined, graph: undefined };

  const tabsLabel: Record<Tab, string> = { search: 'Search', graph: 'Graph' };

  async function loadHealth() {
    try {
      const h = await getHealth();
      const e = h.memory?.embeddings;
      // a health answer WITHOUT an embeddings status is unknown — never "off"
      embeddings = !e ? { state: 'unknown', reason: '' } : e.producer === 'on' ? { state: 'on', reason: '' } : { state: 'off', reason: e.reason ?? '' };
    } catch {
      embeddings = { state: 'unknown', reason: '' };
    }
  }

  function refresh() {
    revision += 1;
    void loadHealth(); // the "as of" stamp moves only when a pane reports fresh data on screen
  }

  function markAsOf() {
    asOf = new Date().toLocaleTimeString();
  }

  onMount(() => { refresh(); }); // once: an effect would re-read the revision it writes

  function selectTab(next: Tab) {
    tab = next;
  }

  /** A record's entity chip: switch to the Graph pane and centre on it. */
  async function centreOn(ref: string) {
    tab = 'graph';
    await tick();
    await graph?.centreOn(ref);
  }

  /** APG tabs: ←/→ wrap, Home/End jump; activation follows focus. */
  function onTabKey(event: KeyboardEvent) {
    const idx = TABS.indexOf(tab);
    let next: Tab | null = null;
    if (event.key === 'ArrowRight') next = TABS[(idx + 1) % TABS.length];
    else if (event.key === 'ArrowLeft') next = TABS[(idx - 1 + TABS.length) % TABS.length];
    else if (event.key === 'Home') next = TABS[0];
    else if (event.key === 'End') next = TABS[TABS.length - 1];
    if (!next) return;
    event.preventDefault();
    selectTab(next);
    tabEls[next]?.focus();
  }

  const recallNotice = $derived(
    embeddings.state === 'on'
      ? 'semantic recall: on'
      : embeddings.state === 'off'
        ? `semantic recall off${embeddings.reason ? ` (${embeddings.reason})` : ''} — keyword and graph lanes only`
        : 'semantic recall: unknown',
  );
</script>

<section class="memory-page" aria-label="Memory">
  <header class="page-head">
    <div>
      <h1>Memory</h1>
      <p class="muted">What Alaya knows — the records it distilled and the entities it linked. Read-only.</p>
    </div>
    <div class="head-actions">
      <span class="muted recall-state" data-testid="recall-state">{recallNotice}</span>
      <span class="muted as-of" data-testid="as-of">{asOf ? `as of ${asOf}` : 'loading…'}</span>
      <button class="icon-button" onclick={refresh} aria-label="Refresh" title="Refresh"><RefreshCw size={16} aria-hidden="true"></RefreshCw></button>
    </div>
  </header>
  <!-- APG tabs: the tablist itself stays out of the tab order (the tabs carry a roving tabindex). -->
  <div class="tabs" role="tablist" aria-label="Memory panes" tabindex="-1" onkeydown={onTabKey}>
    {#each TABS as t (t)}
      <button
        type="button"
        class="tab"
        class:active={tab === t}
        role="tab"
        id={`memory-tab-${t}`}
        aria-selected={tab === t ? 'true' : 'false'}
        aria-controls={`memory-panel-${t}`}
        tabindex={tab === t ? 0 : -1}
        bind:this={tabEls[t]}
        onclick={() => selectTab(t)}
      >{tabsLabel[t]}</button>
    {/each}
  </div>
  <div id="memory-panel-search" role="tabpanel" aria-labelledby="memory-tab-search" hidden={tab !== 'search'}>
    {#if tab === 'search'}<SearchPane {revision} {onopenSession} {sessionKnown} oncentre={centreOn} onloaded={markAsOf} />{/if}
  </div>
  <div id="memory-panel-graph" role="tabpanel" aria-labelledby="memory-tab-graph" hidden={tab !== 'graph'}>
    {#if tab === 'graph'}<GraphPane bind:this={graph} {revision} {onopenSession} {sessionKnown} {onregistry} onloaded={markAsOf} />{/if}
  </div>
</section>

<style>
  .memory-page { max-width: 60rem; margin: 0 auto; padding: 1.5rem 1rem; display: grid; gap: 1rem; }
  .page-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 1rem; flex-wrap: wrap; }
  .page-head h1 { margin: 0; font-size: 1.4rem; }
  .head-actions { display: flex; align-items: center; gap: .6rem; flex-wrap: wrap; }
  .recall-state, .as-of { font-size: .8rem; }
  .tabs { display: flex; gap: 2px; border-bottom: 1px solid var(--ds-color-border); }
  .tab { background: none; border: none; border-bottom: 2px solid transparent; color: var(--ds-color-muted); padding: .5rem .9rem; font: inherit; cursor: pointer; min-height: 2.25rem; }
  .tab.active { color: var(--ds-color-text); border-bottom-color: var(--ds-color-accent); }
  .tab:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: -2px; border-radius: 4px; }
  .icon-button { background: var(--ds-color-field); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); color: var(--ds-color-text); padding: .35rem .5rem; cursor: pointer; display: inline-flex; }
  .icon-button:focus-visible { outline: 2px solid var(--ds-color-focus); outline-offset: 2px; }
</style>
