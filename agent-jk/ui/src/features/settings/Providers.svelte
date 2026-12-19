<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import { brand } from '../../shared/brand.generated';
  import { Search, Plus } from '@lucide/svelte';
  import ProviderCard from './ProviderCard.svelte';
  import Modal from '../../shared/ui/Modal.svelte';
  import {
    listProviders,
    listProviderModels,
    refreshProviderModels,
    createProvider,
    updateProvider,
    deleteProvider,
    type CredentialInput,
    type ModelsFailureReason,
    type ModelsResult,
    type MutationFailure,
    type Provider,
    getModelCatalog,
    refreshModelCatalog,
    type ModelCatalogStatus,
    type CatalogRefreshResult,
    type Model,
    type ModelCatalog,
  } from '../../shared/api/client';
  import { fmtTokens } from '../../shared/ui/format';

  // Live, read-only-on-config / managed-on-files provider view.
  type LoadState =
    | { kind: 'loading' }
    | { kind: 'ready'; list: Provider[] }
    | { kind: 'error'; message: string };

  let load = $state<LoadState>({ kind: 'loading' });
  let query = $state('');
  let detailName = $state('');
  let catalog = $state<ModelCatalog | null>(null);
  const results = new SvelteMap<string, ModelsResult>();
  const running = new SvelteMap<string, boolean>();
  const revisions = new Map<string, number>();
  let generation = 0;
  let catalogGeneration = 0;
  let loadError = $state('');
  const filtered = $derived(load.kind === 'ready' ? load.list.filter(p => p.name.toLowerCase().includes(query.trim().toLowerCase())) : []);
  const selected = $derived(load.kind === 'ready' ? load.list.find(p => p.name === detailName) : undefined);
  const testResult = $derived(selected ? results.get(selected.name) : undefined);
  const testing = $derived(selected ? !!running.get(selected.name) : false);
  let modelQuery = $state('');

  // Add/edit form state (managed providers only).
  let showForm = $state(false);
  let editing = $state<Provider | null>(null);
  let formName = $state('');
  let formUrl = $state('');
  let formLocality = $state<'unknown' | 'local' | 'cloud'>('unknown');
  let localityTouched = $state(false);
  let formCredKind = $state<'none' | 'env' | 'keyring'>('none');
  let formCredEnv = $state('');
  let formCredKey = $state('');
  let formError = $state<MutationFailure | null>(null);
  let credError = $state(''); // client-side credential validation
  let saving = $state(false);
  let confirmingDelete = $state<Provider | null>(null);
  let deleting = $state(false);
  let deleteError = $state('');

  // The model-metadata snapshot (what a model IS): its status, the one
  // explicit refresh, and the per-model labels. Opening this section never
  // refreshes — only the button does.
  let snapshot = $state<ModelCatalogStatus | null>(null);
  let refreshingCatalog = $state(false);
  let catalogOutcome = $state<CatalogRefreshResult | null>(null);
  let formCatalog = $state('');
  const STALE_AFTER_DAYS = 30; // display only: a marker, never a fetch

  const managedNamePattern = /^[a-z0-9][a-z0-9-]{0,63}$/;
  // Windows device names can never be file stems (mirrors the backend).
  const reservedNames = new Set(['con', 'prn', 'aux', 'nul', ...Array.from({ length: 9 }, (_, i) => `com${i + 1}`), ...Array.from({ length: 9 }, (_, i) => `lpt${i + 1}`)]);
  const validManagedName = (name: string) => managedNamePattern.test(name) && !reservedNames.has(name);

  $effect(() => {
    untrack(() => void reload());
  });

  async function reload() {
    const attempt = ++generation;
    loadError = '';
    if (load.kind !== 'ready') load = { kind: 'loading' };
    try {
      const list = await listProviders();
      if (generation !== attempt) return;
      const previous = load.kind === 'ready' ? load.list : [];
      for (const old of previous) {
        const next = list.find(p => p.name === old.name);
        if (!next || JSON.stringify(next) !== JSON.stringify(old)) invalidateProvider(old.name);
      }
      load = { kind: 'ready', list };
      if (detailName && !list.some(p => p.name === detailName)) detailName = '';
      await readCatalog();
    } catch (err) {
      if (generation !== attempt) return;
      const message = err instanceof Error ? err.message : String(err);
      if (load.kind === 'ready') loadError = message;
      else load = { kind: 'error', message };
    }
  }

  async function readCatalog() {
    const attempt = ++catalogGeneration;
    try {
      const next = await getModelCatalog();
      if (attempt !== catalogGeneration) return;
      catalog = next;
      snapshot = next.catalog ?? null;
    } catch {
      // Preserve the last successfully read catalog.
    }
  }

  function invalidateProvider(name: string) {
    revisions.set(name, (revisions.get(name) ?? 0) + 1);
    results.delete(name);
  }

  function modelSummary(name: string): string {
    const models = catalog?.models?.filter(m => m.provider === name) ?? [];
    const verified = models.filter(m => m.chat_capability === 'chat').length;
    const unverified = models.filter(m => !m.chat_capability || m.chat_capability === 'unknown').length;
    if (!models.length && !Object.hasOwn(catalog?.refreshed_at ?? {}, name)) return 'Models not checked';
    if (unverified) return `${verified} chat · ${unverified} unverified`;
    return `${verified} chat ${verified === 1 ? 'model' : 'models'}`;
  }

  function modelOutcome(name: string) {
    const result = results.get(name);
    return result?.ok ? `Connection OK · ${result.models.length} ${result.models.length === 1 ? "model" : "models"} returned` : '';
  }

  function modelFailure(name: string) {
    const result = results.get(name);
    return result && !result.ok ? 'Connection failed. View details for recovery.' : '';
  }

  async function discover(name: string, refresh: boolean) {
    if (running.get(name)) return;
    const revision = revisions.get(name) ?? 0;
    running.set(name, true);
    try {
      const result = await (refresh ? refreshProviderModels(name) : listProviderModels(name));
      if ((revisions.get(name) ?? 0) === revision) results.set(name, result);
      if (result.ok) {
        window.dispatchEvent(new CustomEvent('karta:models-refreshed'));
        await readCatalog();
      }
    } finally {
      running.delete(name);
    }
  }
  function openDetails(name: string) {
    detailName = name;
    modelQuery = '';
  }

  function openCreate() {
    editing = null;
    formName = '';
    formUrl = '';
    formLocality = 'unknown';
    formCatalog = '';
    localityTouched = false;
    formCredKind = 'none';
    formCredEnv = '';
    formCredKey = '';
    formError = null;
    credError = '';
    showForm = true;
  }

  function openEdit(p: Provider) {
    editing = p;
    detailName = '';
    formName = p.name;
    formUrl = p.base_url;
    formLocality = p.locality ?? 'unknown';
    formCatalog = p.catalog ?? '';
    localityTouched = false;
    // Existing credential reference (never its value) preselects the kind.
    formCredKind = p.credential === 'env' || p.credential === 'keyring' ? p.credential : 'none';
    formCredEnv = p.api_key_env ?? '';
    formCredKey = '';
    formError = null;
    credError = '';
    showForm = true;
  }

  const testGuidance: Record<ModelsFailureReason, string> = {
    unreachable: 'Could not reach the provider. Check that it is running (for ollama: ollama serve) and that the base URL points at its API root (e.g. http://localhost:11434/v1).',
    unauthorized: 'The provider rejected the credential. Check the credential value — this page never shows secret values.',
    malformed: 'The provider answered, but its model list could not be read. Verify the endpoint is OpenAI-compatible and serves /models.',
    credential_unavailable: 'The stored credential could not be retrieved from the OS keyring (is the keyring service running and unlocked?). The request was not sent without your credential.',
    unknown: 'This provider is no longer in the daemon’s configuration. Reload or check its source file.',
    daemon: 'The daemon connection was lost. Is zbotd running? Retry once it is back.',
  };

  const mutationGuidance: Record<MutationFailure['code'], string> = {
    duplicate_name: 'A provider with that name already exists. Pick another name.',
    origin_protected: 'This provider is declared in ~/.zbot/config.yaml — edit that file instead.',
    provider_limit: 'The provider list is full. Delete one before adding another.',
    keyring_unavailable: 'The OS keyring is unavailable (is it running and unlocked?). The provider was not saved.',
    invalid_provider: 'Check the highlighted fields — names are lowercase kebab (1–64 chars), URLs absolute http(s).',
    invalid_request: 'The request was malformed. Check the fields and retry.',
    daemon: 'The daemon connection failed. Is zbotd running?',
  };

  async function save() {
    formError = null;
    credError = '';
    formName = formName.trim();
    formUrl = formUrl.trim();
    if (!validManagedName(formName) || !/^https?:\/\/.+/.test(formUrl)) {
      // Field-level hints are live under the inputs; name them here too.
      if (!validManagedName(formName)) credErrorUnusedGuard: ;
      formError = {
        code: 'invalid_provider',
        message: !validManagedName(formName)
          ? 'the provider name must be lowercase kebab (1–64 chars, not a reserved device name)'
          : 'the base URL must be absolute http(s), including the API root (e.g. https://api.z.ai/v1)',
      };
      return;
    }
    // Explicit credential intent. Absent credential on edit = retain:
    // keyring with no new key keeps the stored key; env requires a name.
    let credential: CredentialInput | undefined;
    if (formCredKind === 'env') {
      if (!formCredEnv) {
        formError = { code: 'invalid_provider', message: 'env credential needs a variable name' };
        return;
      }
      credential = { kind: 'env', env_name: formCredEnv };
    } else if (formCredKind === 'keyring') {
      if (formCredKey) {
        credential = { kind: 'keyring', key: formCredKey };
      } else if (editing === null || editing.credential !== 'keyring') {
        credError = 'Enter the API key to store in the OS keyring.';
        return;
      } else {
        credential = { kind: 'keyring' }; // edit, blank key: retain the stored key
      }
    } else if (formCredKind === 'none') {
      credential = editing ? { kind: 'none' } : undefined; // clear on edit; nothing to clear on create
    }
    if (saving) return;
    saving = true;
    const result =
      editing === null
        ? await createProvider(formName, formUrl, credential, formLocality === 'unknown' ? undefined : formLocality, formCatalog.trim() || undefined)
        : await updateProvider(editing.name, {
            name: formName !== editing.name ? formName : undefined,
            base_url: formUrl !== editing.base_url ? formUrl : undefined,
            locality: localityTouched ? formLocality : undefined,
            catalog: formCatalog.trim() !== (editing.catalog ?? '') ? formCatalog.trim() : undefined,
            credential,
          });
    saving = false;
    if (result.ok) {
      if (editing) invalidateProvider(editing.name);
      formCredKey = '';
      showForm = false;
      window.dispatchEvent(new CustomEvent('karta:models-refreshed'));
      await reload();
      await tick();
      const name = result.provider?.name ?? formName;
      (document.getElementById(`provider-edit-${name}`) ?? document.getElementById('provider-add'))?.focus();
    } else {
      formError = result; // draft stays editable
    }
  }

  async function confirmDelete() {
    if (!confirmingDelete || deleting) return;
    deleting = true;
    deleteError = '';
    const name = confirmingDelete.name;
    const result = await deleteProvider(name);
    deleting = false;
    if (!result.ok) {
      deleteError = mutationGuidance[result.code];
      return;
    }
    confirmingDelete = null;
    detailName = '';
    invalidateProvider(name);
    window.dispatchEvent(new CustomEvent('karta:models-refreshed'));
    await reload();
    await tick();
    document.getElementById('provider-add')?.focus();
  }
  async function refreshCatalog() {
    refreshingCatalog = true;
    catalogOutcome = await refreshModelCatalog();
    if (catalogOutcome.ok) {
      catalogGeneration++;
      snapshot = catalogOutcome.status;
      // The metadata refresh may change chat eligibility of cached models.
      window.dispatchEvent(new CustomEvent('karta:models-refreshed'));
      await readCatalog();
    }
    refreshingCatalog = false;
  }

  // Scheme, host and path — a URL's query is the operator's business.
  function describeSource(url: string): string {
    try {
      const u = new URL(url);
      return `${u.protocol}//${u.host}${u.pathname}`;
    } catch {
      return url;
    }
  }

  // The fetch date and origin, with a stale marker after 30 days —
  // measured from the last check when there was one.
  function snapshotLine(st: ModelCatalogStatus): { text: string; stale: boolean } {
    const reference = st.last_checked_at ?? st.fetched_at;
    const then = Date.parse(reference);
    const days = Number.isFinite(then) ? Math.floor((Date.now() - then) / 86_400_000) : 0;
    const date = Number.isFinite(then) ? new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' }).format(new Date(then)) : 'an unknown date';
    const checked = st.last_checked_at ? 'last checked' : 'fetched';
    return {
      text: `${st.models.toLocaleString()} models from ${st.vendors.toLocaleString()} vendors · ${checked} ${date} · ${st.origin === 'refreshed' ? 'refreshed' : 'bundled with this version'}`,
      stale: days >= STALE_AFTER_DAYS,
    };
  }

  // Each model's window with its source — the catalog-min label says what
  // it is: the smallest the catalog publishes, and how to overrule it.
  function windowLabel(m: Model): string {
    if (!m.effective_window) return '';
    const source =
      m.window_source === 'ollama'
        ? 'reported by Ollama'
        : m.window_source === 'file'
          ? 'your model_limits.yaml'
          : m.window_source === 'catalog'
            ? 'models.dev'
            : m.window_source === 'table'
              ? 'limits table'
              : m.window_source === 'catalog-min'
                ? 'the smallest the catalog publishes — pin it in model_limits.yaml if it is too low'
                : '128k fallback';
    const out = m.output_limit ? ` · max output ${fmtTokens(m.output_limit)}` : '';
    return `${fmtTokens(m.effective_window)} · ${source}${out}`;
  }

  function credentialSummary(p: Provider): string {
    if (p.credential === 'env') return p.api_key_env ?? 'environment variable';
    if (p.credential === 'keyring') return 'OS keyring';
    return 'None';
  }

  function credentialHint(p: Provider): string {
    if (p.credential === 'none') return 'This provider needs no credential. No secret values are stored, read, or shown.';
    if (p.credential_status === 'ready') return 'The credential resolves; requests send it as a bearer token.';
    if (p.credential_status === 'unavailable') return 'The OS keyring cannot be reached — check that it is running and unlocked.';
    return 'The credential is referenced but currently unset; requests are sent without it.';
  }
</script>

<section aria-label="Providers">
  {#if load.kind === 'loading'}
    <p class="muted" role="status">Loading providers…</p>
  {:else if load.kind === 'error'}
    <div class="daemon-error" role="alert">
      <p><strong>Daemon unreachable.</strong> {load.message}</p>
      <p class="muted">Start the daemon (<code>task dev:all</code>) and retry. No fixture data is shown.</p>
      <button class="secondary" onclick={() => void reload()}>Retry</button>
    </div>
  {:else}
    <div class="provider-toolbar">
      <label class="search"><Search size={16} aria-hidden="true" /><input aria-label="Search providers" placeholder="Search providers…" bind:value={query} /></label>
      <button id="provider-add" class="primary" onclick={openCreate}><Plus size={16} aria-hidden="true" /> Add provider</button>
    </div>
    {#if loadError}<p role="alert">{loadError} <button class="secondary" onclick={() => void reload()}>Retry</button></p>{/if}
    {#if !load.list.length}
      <p class="empty">No providers configured.</p>
    {:else if !filtered.length}
      <p class="empty">No providers match your search.</p>
    {:else}
      <div class="provider-grid">
        {#each filtered as provider (provider.name)}
          <ProviderCard {provider} modelSummary={modelSummary(provider.name)} busy={!!running.get(provider.name)} failure={modelFailure(provider.name)} outcome={modelOutcome(provider.name)} onview={() => openDetails(provider.name)} onedit={() => openEdit(provider)} onrefresh={() => void discover(provider.name, true)} />
        {/each}
      </div>
    {/if}
  {/if}

  {#if selected}
    {@const editable = selected.origin === 'file'}
    <Modal label={`View ${selected.name}`} kind="dialog" compact onclose={() => detailName = ''}>
      <div class="provider-edit">
        <header class="provider-head"><h3>{selected.name}</h3><button class="secondary" onclick={() => detailName = ''}>Close</button></header>
        <div class="provider-fields">
      <div class="fields">
        <label>Provider name<input readonly value={selected.name} /></label>
        <label>Connection type<input readonly value={selected.type} /></label>
        <label class="full">Base URL<input readonly value={selected.base_url} spellcheck="false" /></label>
        <label class="full">Default model locality<input readonly value={selected.locality ?? 'unknown'} /><small class="muted">Used only when a model does not report its locality.</small></label>
        <label class="full">Catalog vendor<input readonly value={selected.catalog ?? 'by address'} spellcheck="false" /><small class="muted">Where this provider's models get their limits and capabilities. By address: matched from the provider's endpoint. Set a vendor to overrule it.</small></label>
        <label class="full">Credential<input readonly value={credentialSummary(selected)} spellcheck="false" /><small class="muted">{credentialHint(selected)}</small></label>
      </div>
      <div class="actions">
        <button class="primary" disabled={testing} onclick={() => void discover(selected.name, false)}>{testing ? 'Testing…' : 'Test connection'}</button>
        {#if editable}<button class="danger" disabled={testing} onclick={() => { deleteError = ''; confirmingDelete = selected; }}>Delete</button>{/if}
      </div>
      {#if testResult}
        {#if testResult.ok}
          <div class="test-result" role="status">
            <h3>Connection OK — models ({testResult.models.length})</h3>
            {#if testResult.models.length === 0}
              <p class="muted">The provider returned an empty model list (for ollama: pull one with <code>ollama pull …</code>).</p>
            {:else}
              <label>Search models<input placeholder="Search models…" bind:value={modelQuery} /></label>
              <ul class="model-list">{#each testResult.models.filter(model => model.id.toLowerCase().includes(modelQuery.trim().toLowerCase())) as model}<li><code>{model.id}</code>{#if windowLabel(model)}<small>{windowLabel(model)}</small>{:else}<small>window unknown</small>{/if}</li>{/each}</ul>
            {/if}
          </div>
        {:else}
          <div class="test-result" role="alert">
            <h3>Connection failed</h3>
            <p>{testGuidance[testResult.reason]}</p>
          </div>
        {/if}
      {/if}
        </div>
      </div>
    </Modal>
  {/if}

  {#if load.kind === 'ready'}
    <section class="catalog-status" aria-label="Model metadata">
      <h3>Model metadata</h3>
      {#if snapshot && snapshot.source !== 'none'}
        {@const line = snapshotLine(snapshot)}
        <p><strong>{line.text}</strong>{#if line.stale}<span class="badge warn">stale</span>{/if}</p>
        <p class="muted">What a model is — its context window, max output, tools and reasoning — comes from <code>{describeSource(snapshot.source)}</code>, bound to each provider's endpoint. Your <code>model_limits.yaml</code> always wins.</p>
        {#if snapshot.refresh_enabled}
          <div class="actions">
            <button class="secondary" disabled={refreshingCatalog} onclick={() => void refreshCatalog()}>{refreshingCatalog ? 'Refreshing…' : 'Refresh catalog'}</button>
          </div>
          <small class="muted">One request to the catalog, on your click. {brand.name} never fetches it on its own.</small>
        {:else}
          <small class="muted">Refresh is off: no catalog URL is configured (<code>model_catalog.url</code> in config.yaml).</small>
        {/if}
        {#if catalogOutcome}
          {#if catalogOutcome.ok}
            <p class="outcome ok" role="status">{catalogOutcome.status.note ? catalogOutcome.status.note : catalogOutcome.status.last_checked_at && catalogOutcome.status.last_checked_at !== catalogOutcome.status.fetched_at ? 'Catalog current' : 'Catalog fetched'} — {snapshotLine(catalogOutcome.status).text}.</p>
          {:else}
            <p class="outcome err" role="alert">{catalogOutcome.message}</p>
          {/if}
        {/if}
      {:else}
        <p class="muted" role="status">{snapshot?.source === 'none' ? 'The daemon could not load a model-metadata snapshot — the bundled one failed its check, a broken build. Context windows fall back to 128k; the daemon log says why.' : 'The daemon did not report a model-metadata snapshot.'}</p>
      {/if}
    </section>
  {/if}

  {#if showForm}
    <Modal label={editing ? 'Edit provider' : 'Add provider'} kind="dialog" compact onclose={() => { if (!saving) { formCredKey = ''; showForm = false; } }}>
      <form class="provider-edit" aria-label={editing ? 'Edit provider' : 'Add provider'} onsubmit={(e) => { e.preventDefault(); void save(); }}>
        <header class="provider-head"><h3>{editing ? `Edit ${editing.name}` : 'Add provider'}</h3></header>
        <div class="provider-fields">
          <fieldset class="editor-fields" disabled={saving}>
          {#if editing}<p class="muted">Changes apply to new model calls. Calls already admitted may finish with their previous settings.</p>{/if}
          <label>Provider name<input bind:value={formName} placeholder="lowercase-kebab" spellcheck="false" />{#if !validManagedName(formName) && formName !== ''}<small class="muted">Lowercase letters, digits, dashes; 1–64 chars; not a reserved device name (e.g. con). The name becomes the file name — use "zai", not "z.ai".</small>{/if}</label>
          <label>Base URL<input bind:value={formUrl} oninput={(event) => { if (editing && event.currentTarget.value !== editing.base_url) { formLocality = 'unknown'; localityTouched = false; } else if (editing && !localityTouched) { formLocality = editing.locality ?? 'unknown'; } }} placeholder="http://localhost:11434/v1" spellcheck="false" />{#if formUrl !== '' && !/^https?:\/\/.+/.test(formUrl.trim())}<small class="muted">Absolute http(s) URL including the API root — did the https:// prefix get lost?</small>{/if}</label>
          <label>Default model locality<select bind:value={formLocality} onchange={() => { localityTouched = true; }}><option value="unknown">Unknown</option><option value="local">Local to this device</option><option value="cloud">Cloud or remote service</option></select><small class="muted">For models that do not report locality. Cloud may send goal content to other cloud models; choose local only when the model runs on this device.</small></label>
          <label>Catalog vendor<input bind:value={formCatalog} placeholder="zai-coding-plan" spellcheck="false" /><small class="muted">Optional. The models.dev vendor this provider's models qualify against first; usually found from the provider's endpoint. Leave empty to match by address.</small></label>
          <fieldset>
            <legend>Credential</legend>
            <label class="radio"><input type="radio" name="cred" value="none" bind:group={formCredKind} />None (e.g. local ollama)</label>
            <label class="radio"><input type="radio" name="cred" value="env" bind:group={formCredKind} />Environment variable</label>
            {#if formCredKind === 'env'}<label>Variable name<input bind:value={formCredEnv} placeholder="ZAI_API_KEY" spellcheck="false" /></label>{/if}
            <label class="radio"><input type="radio" name="cred" value="keyring" bind:group={formCredKind} />Store an API key in the OS keyring</label>
            {#if formCredKind === 'keyring'}<label>API key<input type="password" bind:value={formCredKey} autocomplete="off" /><small class="muted">{editing && editing.credential === 'keyring' ? 'Leave blank to keep the stored key.' : 'Stored once in your OS keyring; never shown again.'}</small></label>{/if}
          </fieldset>
          </fieldset>
        </div>
        <footer class="provider-actions form-actions">
          {#if credError}
            <p class="form-error" role="alert">{credError}</p>
          {:else if formError}
            <p class="form-error" role="alert">{mutationGuidance[formError.code]}{#if formError.code === 'invalid_provider' && formError.message} — {formError.message}{/if}</p>
          {/if}
          <button type="button" class="secondary" disabled={saving} onclick={() => { formCredKey = ''; showForm = false; }}>Cancel</button>
          <button type="submit" class="primary" disabled={saving}>{saving ? 'Saving…' : editing ? 'Save changes' : 'Create provider'}</button>
        </footer>
      </form>
    </Modal>
  {/if}

  {#if confirmingDelete}
    <Modal label="Delete provider" kind="dialog" compact onclose={() => { if (!deleting) confirmingDelete = null; }}>
      <div class="provider-form">
        <h3>Delete {confirmingDelete.name}?</h3>
        <p class="muted">The provider file is removed{confirmingDelete.credential === 'keyring' ? ' and its stored API key is deleted from the OS keyring' : ''}. This cannot be undone.</p>
        {#if deleteError}<p class="form-error" role="alert">{deleteError}</p>{/if}
        <div class="form-actions">
          <button class="secondary" disabled={deleting} onclick={() => (confirmingDelete = null)}>Cancel</button>
          <button class="danger" disabled={deleting} onclick={() => void confirmDelete()}>{deleting ? 'Deleting…' : 'Delete'}</button>
        </div>
      </div>
    </Modal>
  {/if}
</section>


<style>
  small { display: block; font-size: 0.75rem; color: var(--ds-color-muted); margin-top: var(--ds-space-1); }
  .provider-toolbar { display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:8px; margin-bottom:16px; }
  .search { display:flex; flex-direction:row; align-items:center; gap:7px; flex:1 1 240px; max-width:340px; min-width:0; padding:7px 10px; border:1px solid var(--ds-color-border); border-radius:var(--ds-radius-control); background:var(--ds-color-field); }
  .search input { border:0; padding:0; background:transparent; min-width:0; width:100%; }
  .search:focus-within { outline:2px solid var(--ds-color-focus); outline-offset:1px; }
  .provider-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr)); gap:16px; }
  .fields { display:grid; grid-template-columns:1fr 1fr; gap:var(--ds-space-3); margin:0; }
  .provider-head { display:flex; align-items:center; justify-content:space-between; gap:8px; }
  @media(max-width:800px) { .search { max-width:none; flex:1 0 100%; } .provider-toolbar .primary { min-height:44px; } }
  .fields .full { grid-column: 1 / -1; }
  input[readonly] { opacity: 0.9; }
  .catalog-status { margin-top: var(--ds-space-6); padding-top: var(--ds-space-4); border-top: 1px solid var(--ds-color-border); display: grid; gap: var(--ds-space-2); }
  .catalog-status h3 { margin: 0; }
  .catalog-status .actions { margin: var(--ds-space-2) 0; }
  .catalog-status .badge.warn { margin-left: var(--ds-space-2); }
  .catalog-status .outcome.ok { color: var(--ds-color-text); margin: 0; }
  .catalog-status .outcome.err { color: var(--ds-color-danger-text); margin: 0; }
  .actions { display: flex; align-items: center; gap: var(--ds-space-2); flex-wrap: wrap; margin: var(--ds-space-6) 0; }
  .daemon-error { display: grid; gap: var(--ds-space-3); border: 1px solid var(--ds-color-border); padding: var(--ds-space-4); border-radius: var(--ds-radius-control); }
  .empty { padding:24px; text-align:center; color:var(--ds-color-muted); }
  .test-result { border: 1px solid var(--ds-color-border); padding: var(--ds-space-4); border-radius: var(--ds-radius-control); display: grid; gap: var(--ds-space-2); margin-bottom: var(--ds-space-6); }
  .model-list { display: flex; flex-wrap: wrap; gap: var(--ds-space-2); list-style: none; padding: 0; margin: 0; }
  .model-list li { border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); padding: var(--ds-space-1) var(--ds-space-3); font-size: 0.8125rem; overflow-wrap: anywhere; }
  .provider-form { padding: var(--ds-space-6); display: grid; gap: var(--ds-space-4); max-height: 90vh; overflow-y: auto; }
  .provider-form h3 { font-size: 1rem; font-weight: 600; }
  .provider-edit { display: flex; flex-direction: column; max-block-size: calc(100dvh - var(--ds-space-6)); }
  .provider-head, .provider-actions { flex: none; padding: var(--ds-space-3) var(--ds-space-6); }
  .provider-head { border-block-end: 1px solid var(--ds-color-border); }
  .provider-head h3 { font-size: var(--ds-font-dialog); font-weight: var(--ds-weight-heading); overflow-wrap: anywhere; }
  .provider-fields { display: grid; gap: var(--ds-space-3); padding: var(--ds-space-4) var(--ds-space-6); min-height: 0; overflow: auto; overscroll-behavior: contain; }
  .provider-fields label { gap: var(--ds-space-1); font-size: var(--ds-font-nav); }
  .provider-fields select { min-inline-size: 0; }
  .provider-actions { flex-wrap: wrap; border-block-start: 1px solid var(--ds-color-border); }
  .provider-actions .form-error { flex-basis: 100%; overflow-wrap: anywhere; }
  fieldset { min-inline-size: 0; display: grid; gap: var(--ds-space-2); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); padding: var(--ds-space-3); }
  fieldset.editor-fields { border:0; padding:0; gap:var(--ds-space-3); }
  legend { font-size: 0.75rem; color: var(--ds-color-muted); padding: 0 var(--ds-space-2); }
  .provider-fields .radio { display: flex; align-items: center; gap: var(--ds-space-2); padding: var(--ds-space-2); border-radius: var(--ds-radius-control); }
  .radio:has(input:checked) { background: var(--ds-color-accent-soft); font-weight: var(--ds-weight-semibold); }
  .radio input { flex: none; inline-size: 16px; block-size: 16px; min-block-size: 0; padding: 0; }
  .form-actions { display: flex; justify-content: flex-end; gap: var(--ds-space-2); }
</style>
