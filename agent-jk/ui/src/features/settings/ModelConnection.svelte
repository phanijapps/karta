<script lang="ts">
  import { CheckCircle2, Globe, HardDrive } from '@lucide/svelte';
  import { createProvider, listProviders, refreshProviderModels, updateProvider, type CredentialInput, type Model, type Provider } from '../../shared/api/client';
  let { onback, onchoose, onsettings }: { onback: () => void; onchoose: (model: string) => void; onsettings: () => void } = $props();
  let locality = $state<'local' | 'cloud' | 'unknown'>('local');
  let name = $state('local-models');
  let url = $state('http://localhost:11434/v1');
  let key = $state('');
  let existing = $state<Provider[]>([]);
  let saved = $state<Provider>();
  let models = $state<Model[]>([]);
  let model = $state('');
  let busy = $state(false);
  let error = $state('');
  let unavailable = $state(false);
  let loading = $state(true);
  async function load() {
    loading = true;
    try { existing = await listProviders(); unavailable = false; }
    catch { unavailable = true; }
    finally { loading = false; }
  }
  $effect(() => { void load(); });
  function invalidate() { models = []; model = ''; error = ''; }
  function chooseLocality(value: 'local' | 'cloud') {
    locality = value; name = value === 'local' ? 'local-models' : 'online-models';
    url = value === 'local' ? 'http://localhost:11434/v1' : ''; key = ''; saved = undefined; invalidate();
  }
  function selectExisting(provider: Provider) {
    saved = provider; name = provider.name; url = provider.base_url; key = '';
    locality = provider.locality ?? 'unknown'; invalidate();
  }
  async function testConnection(event: SubmitEvent) {
    event.preventDefault();
    if (busy) return;
    invalidate();
    if (!saved || url.trim() !== saved.base_url) {
      let address: URL;
      try { address = new URL(url.trim()); }
      catch { error = 'Enter a valid service address.'; return; }
      if (!['http:', 'https:'].includes(address.protocol)) { error = 'Use an HTTP or HTTPS service address.'; return; }
      const host = address.hostname;
      if (locality === 'local' && host !== 'localhost' && host !== '[::1]' && !/^127(?:\.\d{1,3}){3}$/.test(host)) {
        error = 'For a service on another device, choose Online AI service.'; return;
      }
    }
    busy = true;
    try {
      const credential: CredentialInput | undefined = key ? { kind: 'keyring', key } : undefined;
      if (!saved) {
        const already = existing.find(provider => provider.name === name.trim());
        if (already) { error = 'A provider with this name already exists. Choose the existing provider or use another name.'; return; }
        const result = await createProvider(name.trim(), url.trim(), credential, locality);
        if (!result.ok) { error = result.message; await load(); return; }
        saved = result.provider;
        if (!saved) { await load(); saved = existing.find(provider => provider.name === name.trim()); }
        if (!saved) { error = 'Could not confirm the saved provider. Open provider settings and retry.'; return; }
        key = ''; window.dispatchEvent(new Event('karta:models-refreshed'));
      } else if (saved.origin === 'file' && (url.trim() !== saved.base_url || !!key)) {
        const result = await updateProvider(saved.name, { base_url: url.trim() !== saved.base_url ? url.trim() : undefined, locality: url.trim() !== saved.base_url ? locality : undefined, credential });
        if (!result.ok) { error = result.message; return; }
        saved = result.provider ?? { ...saved, base_url: url.trim(), locality }; key = '';
      }
      const result = await refreshProviderModels(saved.name);
      if (!result.ok) { error = result.message || 'Connection failed. Check the service address and credentials, then retry.'; return; }
      models = result.models; model = models[0]?.id ?? '';
      if (!models.length) error = 'Connected, but the service returned no models. Make a model available and retry.';
      window.dispatchEvent(new Event('karta:models-refreshed'));
    } finally { busy = false; }
  }
</script>
<section class="workspace-page model-connection" aria-label="Connect an AI model">
  <div class="connection-page">
    <header><h1>Connect an AI model</h1><p class="muted">Choose where the AI runs. You can change this later in Settings.</p></header>
    {#if loading}<p role="status" class="muted">Loading providers…</p>{:else if unavailable}<p role="alert">Could not load providers.</p><button class="studio-btn" onclick={() => void load()}>Retry</button>{/if}
    {#if existing.length}
      <div class="existing"><h2>Already configured</h2>{#each existing as provider (provider.name)}<button type="button" class="studio-btn" disabled={busy} onclick={() => selectExisting(provider)}>{provider.name}</button>{/each}</div>
    {/if}
    <form onsubmit={testConnection}>
      <fieldset disabled={busy || loading || unavailable} class="connection-options"><legend class="sr-only">Model location</legend>
        <label class="connection-choice"><input type="radio" name="location" checked={locality === 'local'} onchange={() => chooseLocality('local')} /><HardDrive size={20} /><span><strong>On this device</strong><small>Connect to a local AI service such as Ollama.</small></span></label>
        <label class="connection-choice"><input type="radio" name="location" checked={locality === 'cloud'} onchange={() => chooseLocality('cloud')} /><Globe size={20} /><span><strong>Online AI service</strong><small>Connect to an OpenAI-compatible provider.</small></span></label>
      </fieldset>
      <fieldset class="connection-fields" disabled={busy || loading || unavailable}>
        <label>Provider name<input value={name} oninput={(event) => { name = event.currentTarget.value; invalidate(); }} readonly={!!saved} required pattern={'[a-z0-9][a-z0-9-]{0,63}'} /></label>
        <label>Service address<input type="url" value={url} oninput={(event) => { url = event.currentTarget.value; invalidate(); }} readonly={saved?.origin === 'config'} required placeholder="https://example.com/v1" /><small class="muted">{locality === 'local' ? 'Use the API address of the service running on this device.' : 'Your message content may be sent to this online service.'}</small></label>
        {#if locality !== 'local' && saved?.origin !== 'config'}<label>API key<input type="password" value={key} oninput={(event) => { key = event.currentTarget.value; invalidate(); }} autocomplete="off" /><small class="muted">{saved ? 'Leave blank to retain the existing credential.' : 'If required, stored in your OS keyring.'}</small></label>{/if}
        {#if saved}<p class="muted caption">Provider saved. Retry the connection here, or edit its advanced settings.</p>{/if}
        <div><button class="studio-btn" type="submit">{busy ? 'Connecting…' : saved ? 'Retry connection' : 'Connect and test'}</button></div>
        {#if error}<p class="connection-error" role="alert">{error}</p>{/if}
        {#if models.length}<p class="connection-success" role="status"><CheckCircle2 size={16} /> Connection successful · {models.length} available</p>
          <label>Model<select bind:value={model}>{#each models as item (item.id)}<option value={item.id}>{item.id}</option>{/each}</select></label>
        {/if}
      </fieldset>
      <footer><button type="button" class="studio-btn" disabled={busy} onclick={onback}>Back to chat</button><button type="button" class="studio-btn" disabled={busy} onclick={onsettings}>Advanced settings</button><button type="button" class="studio-btn primary" disabled={busy || !model || !saved} onclick={() => saved && onchoose(`${saved.name}/${model}`)}>Use this model</button></footer>
    </form>
  </div>
</section>
<style>
  .model-connection { height: 100%; overflow: auto; padding: var(--ds-space-6); }
  .connection-page { max-width: 700px; margin-inline: auto; display: grid; gap: var(--ds-space-4); }
  h1 { font-size: var(--ds-font-dialog); font-weight: var(--ds-weight-heading); margin-bottom: var(--ds-space-1); }
  h2 { font-size: var(--ds-font-control); }
  .existing { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2); }
  form, fieldset { display: grid; gap: var(--ds-space-3); min-width: 0; }
  fieldset { border: 0; padding: 0; margin: 0; }
  .connection-choice { display: flex; align-items: center; gap: var(--ds-space-3); padding: var(--ds-space-4); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); background: var(--ds-color-surface); cursor: pointer; }
  .connection-choice:has(input:checked) { border-color: var(--ds-color-accent-text); }
  .connection-choice span { display: grid; }
  .connection-choice small { color: var(--ds-color-muted); }
  .connection-fields { padding: var(--ds-space-4); border: 1px solid var(--ds-color-border); background: var(--ds-color-surface); border-radius: var(--ds-radius-control); }
  .connection-fields label { display: grid; gap: var(--ds-space-1); }
  .connection-fields input, .connection-fields select { width: 100%; min-width: 0; padding: var(--ds-space-2); background: var(--ds-color-field); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); }
  .connection-error { color: var(--ds-color-danger-text); overflow-wrap: anywhere; }
  .connection-success { color: var(--ds-color-success-text); display: flex; align-items: center; gap: var(--ds-space-2); }
  footer { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: var(--ds-space-2); padding-top: var(--ds-space-3); border-top: 1px solid var(--ds-color-border); }
  footer button:first-child { margin-inline-end: auto; }
</style>
