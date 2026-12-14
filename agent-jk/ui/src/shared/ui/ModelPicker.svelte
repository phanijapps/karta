<script lang="ts">
  // Catalog-backed model picker: reads the daemon's in-memory model
  // catalog (instant), groups by provider, holds NO local selection state
  // (callers bind), and never falls back to fixture models. Option values
  // are provider-qualified ("provider/model") so selection preserves
  // which provider was chosen; displayed text stays the raw model id.
  import { Check, ChevronDown } from '@lucide/svelte';
  import { getModels, type CatalogModel } from '../api/client';

  let {
    value = $bindable(''),
    id,
    label = 'Model',
    onchoose,
    onstatus,
  }: {
    value?: string;
    id: string;
    label?: string;
    /** Fires when the PERSON picks a model (a real change, never a programmatic bind). */
    onchoose?: () => void;
    onstatus?: (status: 'loading' | 'failed' | 'empty' | 'ready') => void;
  } = $props();

  let models = $state<CatalogModel[]>([]);
  let loading = $state(true);
  let failed = $state(false);
  let root: HTMLDivElement;
  let trigger: HTMLButtonElement;
  let expanded = $state(false);
  let active = $state('');
  let search = '';
  let lastType = 0;
  let requestGen = 0; // fences overlapping loads: only the latest commits

  const qualified = (m: CatalogModel) => `${m.provider}/${m.id}`;

  $effect(() => {
    void load();
    // Manual-refresh coherence: Settings refreshes and provider mutations
    // announce themselves so mounted pickers re-read the catalog without
    // polling.
    window.addEventListener('karta:models-refreshed', handleRefreshed);
    return () => {
      window.removeEventListener('karta:models-refreshed', handleRefreshed);
      requestGen++; // invalidate any in-flight load from this instance
    };
  });

  function handleRefreshed() {
    dismiss();
    void load();
  }

  async function load() {
    const gen = ++requestGen;
    loading = true;
    try {
      const fetched = await getModels();
      if (gen !== requestGen) return; // a newer load owns the state
      models = fetched;
      failed = false;
    } catch {
      if (gen !== requestGen) return;
      failed = true;
    } finally {
      if (gen === requestGen) loading = false;
    }
  }

  $effect(() => onstatus?.(loading ? 'loading' : failed ? 'failed' : models.length ? 'ready' : 'empty'));

  // Reconcile the selection against the latest catalog: a model removed
  // by a refresh (or a provider deleted) clears the selection instead of
  // silently pointing at nothing.
  $effect(() => {
    if (loading || failed) return;
    if (value !== '' && !models.some((m) => qualified(m) === value)) {
      value = '';
    }
  });

  const groups = $derived.by(() => {
    const byProvider = new Map<string, CatalogModel[]>();
    for (const model of models) {
      const list = byProvider.get(model.provider) ?? [];
      list.push(model);
      byProvider.set(model.provider, list);
    }
    return [...byProvider.entries()];
  });
  const options = $derived(groups.flatMap(([, entries]) => entries));
  const ready = $derived(!loading && !failed && options.length > 0);
  const current = $derived(options.find((option) => qualified(option) === value));
  const display = $derived(loading ? 'Loading models…' : failed ? 'Models unavailable' : !options.length ? 'No models' : current?.id ?? 'Select a model');
  const listId = $derived(`${id}-options`);
  const optionId = (key: string) => `${listId}-${encodeURIComponent(key)}`;

  function show(index: number) {
    if (!ready) return;
    expanded = true;
    active = qualified(options[index]);
    trigger.focus({ preventScroll: true });
  }

  function dismiss() {
    expanded = false;
    search = '';
  }

  function choose(key: string) {
    dismiss();
    trigger.focus({ preventScroll: true });
    if (!options.some((option) => qualified(option) === key) || value === key) return;
    value = key;
    onchoose?.();
  }

  function onKey(event: KeyboardEvent) {
    if (!ready || event.isComposing) return;
    const index = options.findIndex((option) => qualified(option) === (expanded ? active : value));

    switch (event.key) {
      case 'Escape':
        if (!expanded) return;
        event.preventDefault();
        dismiss();
        return;
      case 'Tab':
        dismiss();
        return;
      case 'Enter':
      case ' ':
        if (!expanded) return; // the button's native activation opens the list
        event.preventDefault();
        choose(active);
        return;
      case 'ArrowDown':
      case 'ArrowUp': {
        event.preventDefault();
        const delta = event.key === 'ArrowDown' ? 1 : -1;
        const next = index < 0 ? (delta > 0 ? 0 : options.length - 1)
          : expanded ? Math.max(0, Math.min(options.length - 1, index + delta)) : index;
        show(next);
        return;
      }
      case 'Home':
      case 'End':
        event.preventDefault();
        show(event.key === 'Home' ? 0 : options.length - 1);
        return;
    }

    if (event.key.length !== 1 || event.altKey || event.ctrlKey || event.metaKey) return;
    event.preventDefault();
    const key = event.key.toLocaleLowerCase();
    search = event.timeStamp - lastType < 600 ? search + key : key;
    lastType = event.timeStamp;
    // Repeating a single letter cycles through matching model names.
    const cycling = [...search].every((character) => character === key);
    const prefix = cycling ? key : search;
    const start = index + (cycling || !expanded ? 1 : 0);
    for (let offset = 0; offset < options.length; offset++) {
      const candidate = (start + offset + options.length) % options.length;
      if (!options[candidate].id.toLocaleLowerCase().startsWith(prefix)) continue;
      show(candidate);
      break;
    }
  }

  $effect(() => {
    if (expanded && active) document.getElementById(optionId(active))?.scrollIntoView({ block: 'nearest' });
  });

  function outside(event: PointerEvent) {
    if (expanded && event.target instanceof Node && !root.contains(event.target)) dismiss();
  }
</script>

<svelte:window onpointerdown={outside} />

<div class="model-picker" bind:this={root!}>
  <button type="button" {id} role="combobox" class="trigger"
    aria-label={label} aria-describedby={`${id}-value`} aria-busy={loading || undefined}
    aria-expanded={expanded} aria-controls={expanded ? listId : undefined}
    aria-activedescendant={expanded && active ? optionId(active) : undefined}
    disabled={!ready} bind:this={trigger!} onkeydown={onKey} onblur={dismiss}
    onclick={() => expanded ? dismiss() : show(Math.max(0, options.findIndex((option) => qualified(option) === value)))}
    title={current ? qualified(current) : display}
  >
    <span id={current && ready ? undefined : `${id}-value`}>{display}</span>
    {#if current && ready}
      <span class="sr-only" id={`${id}-value`}>{current.provider} · {current.id}</span>
    {/if}
    {#if ready}<ChevronDown size={14} aria-hidden="true" />{/if}
  </button>
  {#if expanded}
    <div role="listbox" aria-label={label} id={listId} class="options">
      {#each groups as [provider, entries], groupIndex (provider)}
        <div role="group" aria-labelledby={`${listId}-provider-${groupIndex}`} class="provider">
          <div id={`${listId}-provider-${groupIndex}`} class="provider-label">{provider}</div>
          {#each entries as model (qualified(model))}
            {@const key = qualified(model)}
            <!-- Keyboard focus stays on the combobox and points here via aria-activedescendant. -->
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <div role="option" tabindex="-1" id={optionId(key)} aria-selected={value === key}
              class="option" class:active={active === key}
              onmousedown={(event) => event.preventDefault()}
              onclick={() => choose(key)}
            >
              <span>{model.id}</span>
              {#if value === key}<Check size={15} aria-hidden="true" />{/if}
            </div>
          {/each}
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .model-picker { position: relative; min-width: 0; max-width: 100%; }
  .trigger {
    display: flex; align-items: center; gap: var(--ds-space-2); justify-content: space-between;
    height: var(--ds-control-compact); width: min(8.5rem, 26vw); padding-inline: var(--ds-space-2);
    border-radius: var(--ds-radius-control); color: var(--ds-color-muted);
    font-size: var(--ds-font-nav); cursor: pointer;
  }
  .trigger span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
  .trigger :global(svg), .option :global(svg) { flex: none; }
  .trigger:hover:not(:disabled), .trigger[aria-expanded='true'] { background: var(--ds-color-hover); color: var(--ds-color-text); }
  .trigger:disabled { color: var(--ds-color-muted); cursor: default; background: transparent; }
  .options {
    position: absolute; z-index: 25; inset-block-start: calc(100% + var(--ds-space-1)); inset-inline-end: 0;
    width: min(15rem, 64vw); max-height: min(24rem, calc(100dvh - 4rem)); overflow: auto; overscroll-behavior: contain;
    padding: var(--ds-space-1); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control);
    background: var(--ds-color-surface-raised); box-shadow: var(--ds-shadow-popover);
  }
  .provider + .provider { border-block-start: 1px solid var(--ds-color-border); margin-block-start: var(--ds-space-1); }
  .provider-label {
    padding: var(--ds-space-1) var(--ds-space-2); color: var(--ds-color-muted); overflow-wrap: anywhere;
    font-size: var(--ds-font-caption); line-height: 1.5; font-weight: var(--ds-weight-semibold);
  }
  .option {
    display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-2);
    min-height: var(--ds-control-compact); padding: var(--ds-space-1) var(--ds-space-2);
    border-radius: var(--ds-radius-control); font-size: var(--ds-font-nav); cursor: pointer; overflow-wrap: anywhere;
  }
  .option[aria-selected='true'] { font-weight: var(--ds-weight-semibold); }
  .option.active { background: var(--ds-color-hover); }
  .option:hover { background: var(--ds-color-accent-soft); }
  @media (forced-colors: active) {
    .option.active { outline: 1px solid Highlight; outline-offset: -1px; }
  }
</style>
