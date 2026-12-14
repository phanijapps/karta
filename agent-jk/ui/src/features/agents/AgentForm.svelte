<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { ChevronRight, LoaderCircle, Sparkles, X } from '@lucide/svelte';
  import Modal from '../../shared/ui/Modal.svelte';
  import { agentYamlPreview } from './agent-yaml-preview';
  import { commitAgentSetup, draftAgentInstructions, getDefaultModel, inspectAgentSetup, listWardWorkspace, updateAgent, type AgentDetail, type AgentSetupAction, type AgentSetupInspection, type AgentSetupLocation, type WardSummary } from '../../shared/api/client';
  import { buildAgentPayload, emptyAgentForm, formFromDetail, validAgentName, type AgentFormState } from './agent-form-rules';

  let {
    initial = null,
    onsaved,
    oncancel,
  }: {
    initial?: AgentDetail | null;
    onsaved: (saved: AgentDetail) => void;
    oncancel: () => void;
  } = $props();

  const isCreate = $derived(initial === null);
  let form = $state<AgentFormState>(emptyAgentForm());
  let seededFor = '';
  $effect(() => {
    const key = initial ? `edit:${initial.name}:${initial.source ?? ''}` : 'create';
    if (key !== seededFor) {
      seededFor = key;
      form = initial ? formFromDetail(initial) : emptyAgentForm();
      error = '';
    }
  });
  let wards = $state<WardSummary[]>([]);
  let vaultRoot = $state('');
  let step = $state<'ward' | 'agent'>('ward');
  let wardMode = $state<'default' | 'custom'>('default');
  let wardName = $state('');
  let wardPath = $state('');
  let defaultModel = $state('');
  let goalNotes = $state('');
  let procedures = $state('');
  let workflow = $state('');
  let errorHandling = $state('');
  let drafting = $state(false);
  let draftStatus = $state('');
  let draftError = $state('');
  let inspected = $state<{ key: string; result: AgentSetupInspection }>();
  let action = $state<AgentSetupAction>();
  let confirmed = $state(false);
  let allowRemote = $state(false);
  let attempt: { key: string; id: string } | undefined;
  const actionLabels: Record<AgentSetupAction, string> = {
    create: 'Create ward folder',
    recreate: 'Recreate ward folder',
    reconnect: 'Reconnect this folder',
    relink: 'Relink moved folder',
    initialize: 'Initialize this folder',
    keep: 'Keep ward files',
    replace: 'Replace ward runtime files',
  };
  const wardSlug = $derived(wardName.trim());
  const customPath = $derived(wardPath.trim());
  const location = $derived<AgentSetupLocation>({ name: wardSlug, ...(wardMode === 'custom' ? { path: customPath } : {}) });
  const locationKey = $derived(JSON.stringify(location));
  const inspection = $derived(inspected?.key === locationKey ? inspected.result : undefined);
  const keepInstructions = $derived(inspection?.has_instructions && action !== 'replace');
  const defaultPath = $derived(vaultRoot && `${vaultRoot.replace(/[\\/]$/, '')}${vaultRoot.includes('\\') ? '\\' : '/'}${wardSlug || 'personal-wiki'}`);
  const instructions = $derived([
    ['Goal', form.description], ['Notes', goalNotes], ['Procedures', procedures],
    ['Workflow', workflow], ['Error handling', errorHandling],
  ].filter(([, value]) => value.trim()).map(([heading, value]) => `## ${heading}\n\n${value.trim()}`).join('\n\n'));
  let wardsFailed = $state(false);
  let wardsLoading = $state(true);
  async function loadWards() {
    wardsLoading = true;
    wardsFailed = false;
    try {
      const result = await listWardWorkspace();
      vaultRoot = result.vault_root;
      wards = result.wards.filter((ward) => !ward.location?.orphaned);
    }
    catch { wardsFailed = true; }
    finally { wardsLoading = false; }
  }
  let saving = $state(false);
  let error = $state('');
  let advanced = $state(false);
  let nameField = $state<HTMLInputElement>();
  let displayField = $state<HTMLInputElement>();
  let nameOpen = $state(false);
  let manualName = false;
  const invalidName = $derived(isCreate && /^(Name must|duplicate_name:)/.test(error));
  const advancedError = $derived(!invalidName && /^(Enter an absolute|Select or enter|Max steps|Max parallel|Memory recall limit)/.test(error));
  function updateDisplayName(event: Event & { currentTarget: HTMLInputElement }) {
    if (!isCreate || manualName) return;
    const slug = event.currentTarget.value.toLowerCase().trim()
      .replace(/^[^a-z]+/, '').replace(/[^a-z0-9]+/g, '-').slice(0, 64).replace(/-$/, '');
    form.name = slug;
  }
  const builtDraft = $derived(isCreate ? buildAgentPayload({ ...form, ward: wardSlug, systemPrompt: instructions }, true) : null);
  const previewDraft = $derived(builtDraft?.create ?? (isCreate ? undefined : buildAgentPayload(form, true).create));
  const yaml = $derived(previewDraft ? agentYamlPreview(
    isCreate || initial?.ward_prompt ? { ...previewDraft, ward_default: isCreate || previewDraft.ward_default, ward_prompt: true, system_prompt: undefined } : previewDraft,
  ) : []);
  const draftName = $derived(form.name.trim());
  onMount(() => {
    void loadWards();
    if (isCreate) void getDefaultModel().then((model) => { defaultModel = model; });
  });

  async function generateDraft() {
    if (!form.description.trim() || drafting) return;
    drafting = true;
    draftStatus = '';
    draftError = '';
    const original = [procedures, workflow, errorHandling];
    try {
      const result = await draftAgentInstructions({
        goal: form.description.trim(), notes: goalNotes.trim(),
        ...(inspection ? { setup_location: location, setup_fingerprint: inspection.fingerprint } : {}),
      });
      if (!result.ok) {
        draftError = result.error;
        return;
      }
      const draft = result.data;
      if (procedures === original[0]) procedures = draft.procedures;
      if (workflow === original[1]) workflow = draft.workflow;
      if (errorHandling === original[2]) errorHandling = draft.error_handling;
      draftStatus = 'Draft ready to review and edit.';
    } finally { drafting = false; }
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (saving) return;
    if (isCreate && step === 'ward') {
      if (!/^[a-z][a-z0-9-]{1,63}$/.test(wardSlug)) {
        error = 'Use 2–64 lowercase letters, numbers or hyphens for the ward name. Start with a letter.';
        return;
      }
      if (wardMode === 'custom' && !wardPath.trim()) {
        error = 'Enter an absolute path for the new ward.';
        return;
      }
      error = '';
      if (!inspection) {
        saving = true;
        try {
          const key = locationKey;
          const result = await inspectAgentSetup(location);
          if (key !== locationKey) return;
          if (!result.ok) { error = result.error; return; }
          inspected = { key, result: result.data };
          action = result.data.actions.find((choice) => choice !== 'replace');
          confirmed = false;
          allowRemote = false;
          if (action !== 'create') return;
        } finally { saving = false; }
      }
      if (!action || (action === 'replace' && !confirmed)) return;
      step = 'agent';
      await tick();
      displayField?.focus();
      return;
    }
    if (isCreate && (!inspection || !action)) { step = 'ward'; return; }
    if (isCreate && (!form.displayName.trim() || !form.description.trim())) {
      error = 'Enter a display name and goal.';
      return;
    }
    const built = builtDraft ?? buildAgentPayload(form, false);
    if (built.error) {
      error = built.error;
      if (isCreate && !validAgentName(draftName)) {
        nameOpen = true;
        await tick();
        nameField?.focus();
      } else advanced = true;
      return;
    }
    saving = true;
    error = '';
    try {
      const res = isCreate && inspection && action
        ? await saveSetup(built.create!, inspection, action)
        : await updateAgent(initial!.name, built.update!);
      if (!res.ok) {
        error = res.error;
        if (isCreate && res.code === 'ward_location_conflict') {
          inspected = undefined;
          step = 'ward';
        } else if (isCreate && res.code === 'duplicate_name') {
          error = `duplicate_name: ${error}`;
          nameOpen = true;
          await tick();
          nameField?.focus();
        }
        return;
      }
      onsaved(res.data);
    } finally {
      saving = false;
    }
  }

  function saveSetup(agent: NonNullable<ReturnType<typeof buildAgentPayload>['create']>, state: AgentSetupInspection, choice: AgentSetupAction) {
    const payload = {
      location, fingerprint: state.fingerprint, action: choice,
      agent: { ...agent, ward_default: true, ward_prompt: true },
      ...(choice === 'replace' ? { confirm_replace: confirmed } : {}),
      ...(allowRemote && (choice === 'recreate' || choice === 'replace') ? { allow_remote: true } : {}),
    };
    const key = JSON.stringify(payload);
    if (attempt?.key !== key) {
      const random = Array.from(crypto.getRandomValues(new Uint8Array(16)), byte => byte.toString(16).padStart(2, '0')).join('');
      const id = [random.slice(0, 8), random.slice(8, 12), random.slice(12, 16), random.slice(16, 20), random.slice(20)].join('-');
      attempt = { key, id };
    }
    return commitAgentSetup({ ...payload, operation_id: attempt.id });
  }
</script>


{#snippet identity()}
  <label>
    <span class="field-label">Display name</span>
    <input type="text" bind:this={displayField!} oninput={updateDisplayName} bind:value={form.displayName} placeholder="Release Reviewer" />
  </label>
  <label>
    <span class="field-label">Ward</span>
    <select bind:value={form.ward} disabled={initial?.ward_prompt} required>
      <option value="">Choose a ward</option>
      {#each wards as ward (ward.name)}<option value={ward.name}>{ward.name}</option>{/each}
    </select>
  </label>
  {#if wardsLoading}
    <p class="muted">Loading wards…</p>
  {:else if wardsFailed}
    <button type="button" class="studio-btn" onclick={() => void loadWards()}>Retry loading wards</button>
  {:else if !wards.length}
    <p class="muted">Add a ward to your vault before creating an agent.</p>
  {/if}
  {#if form.ward}
    <label class="radio"><input type="checkbox" bind:checked={form.wardDefault} /> Default agent for this ward</label>
  {/if}
  {#if isCreate}
    <details class="file-name" bind:open={nameOpen}>
      <summary><code>{draftName || 'agent-name'}.yaml</code> <span>Edit file name</span></summary>
      <label>
        <span class="field-label">Name</span>
        <input class="mono" type="text" bind:this={nameField!} oninput={() => { manualName = true; }} bind:value={form.name}
          required placeholder="release-reviewer" pattern="^[a-z][a-z0-9-]{'{0,63}'}$"
          aria-invalid={invalidName || undefined} aria-describedby={invalidName ? 'agent-name-error' : undefined} />
      </label>
      {#if invalidName}<p class="form-err" role="alert" id="agent-name-error">{error}</p>{/if}
    </details>
  {:else}
    <p class="muted caption"><code>{form.name}.yaml</code></p>
  {/if}
  <label>
    <span class="field-label">Purpose</span>
    <input type="text" bind:value={form.description} placeholder="Identify open decisions before a release." />
  </label>
{/snippet}

{#snippet promptField()}
  <label>
    <span class="field-label">Instructions</span>
    <textarea class="prompt-box" rows={4} bind:value={form.systemPrompt} placeholder="Describe how this agent should work."></textarea>
  </label>
{/snippet}

{#snippet additionalFields()}
  <button type="button" class="advanced-toggle" aria-expanded={advanced} aria-controls="agent-advanced" onclick={() => (advanced = !advanced)}>
    <ChevronRight size={16} class={advanced ? 'expanded' : ''} /> Advanced
  </button>
  <div class="advanced-fields" id="agent-advanced" hidden={!advanced}>
    {#if advancedError}<p class="form-err" role="alert">{error}</p>{/if}
    {@render advancedFields()}
  </div>
  <details class="yaml-preview">
    <summary>YAML preview</summary>
    {#if previewDraft}
      <pre aria-label="Agent YAML"><code>{#each yaml as line (line.key)}<span class="yaml-key">{line.key}</span>:{line.value}{'\n'}{#if line.body}{line.body}{'\n'}{/if}{/each}</code></pre>
    {:else}
      <p class="muted">Enter a valid name and configuration to preview the definition.</p>
    {/if}
  </details>
  {#if isCreate && instructions}
    <details class="yaml-preview">
      <summary>SYSTEM_INSTRUCTIONS.md preview</summary>
      <pre aria-label="Agent prompt"><code>{instructions}</code></pre>
    </details>
  {/if}
{/snippet}

{#snippet advancedFields()}
  <div class="grid-three">
    <label>
      <span class="field-label">Model pin (optional)</span>
      <input class="mono" type="text" bind:value={form.model} placeholder="provider/model-id" />
    </label>
    <label>
      <span class="field-label">Compaction</span>
      <select bind:value={form.compaction}>
        <option value="">Default</option>
        <option value="clear">Clear tool junk</option>
        <option value="input-guard">Input guard only</option>
        <option value="none">None</option>
      </select>
    </label>
    <label>
      <span class="field-label">Prompt kind (optional)</span>
      <input class="mono" type="text" bind:value={form.promptKind} placeholder="research" />
    </label>
  </div>

  <div class="grid-three">
    <label>
      <span class="field-label">Max steps (0–96)</span>
      <input class="tabular" type="number" min="0" max="96" bind:value={form.maxSteps} placeholder="32" />
    </label>
    <label>
      <span class="field-label">Max parallel subagents (0–16)</span>
      <input class="tabular" type="number" min="0" max="16" bind:value={form.maxParallel} placeholder="daemon default" />
    </label>
    <label>
      <span class="field-label">Memory recall limit (0–64)</span>
      <input class="tabular" type="number" min="0" max="64" bind:value={form.memoryRecallLimit} />
    </label>
  </div>

  <div class="grid-two">
    <fieldset class="fieldset">
      <legend class="studio-section-label">Tools</legend>
      <div class="radio-row">
        <label class="radio"><input type="radio" bind:group={form.toolsMode} value="all" /><span>All</span></label>
        <label class="radio"><input type="radio" bind:group={form.toolsMode} value="none" /><span>None</span></label>
        <label class="radio"><input type="radio" bind:group={form.toolsMode} value="custom" /><span>Allowlist</span></label>
      </div>
      {#if form.toolsMode === 'custom'}
        <input class="mono" type="text" bind:value={form.toolsCSV} placeholder="shell, memory_recall, read" aria-label="Tool allowlist" />
      {/if}
    </fieldset>

    <fieldset class="fieldset">
      <legend class="studio-section-label">MCP servers</legend>
      <div class="radio-row">
        <label class="radio"><input type="radio" bind:group={form.mcpsMode} value="all" /><span>All</span></label>
        <label class="radio"><input type="radio" bind:group={form.mcpsMode} value="none" /><span>None</span></label>
        <label class="radio"><input type="radio" bind:group={form.mcpsMode} value="custom" /><span>Allowlist</span></label>
      </div>
      {#if form.mcpsMode === 'custom'}
        <input class="mono" type="text" bind:value={form.mcpsCSV} placeholder="github, docs" aria-label="MCP allowlist" />
      {/if}
    </fieldset>
  </div>

  <div class="checks-row">
    <label class="check"><input type="checkbox" bind:checked={form.memoryRecall} /><span>Shared Alaya memory recall</span></label>
    <label class="check"><input type="checkbox" bind:checked={form.skills} /><span>Allow skill discovery</span></label>
  </div>

  <label>
    <span class="field-label">Allowed subagents (comma-separated, empty = all)</span>
    <input class="mono" type="text" bind:value={form.allowedSubagentsCSV} placeholder="reviewer-agent, research-agent" />
  </label>

{/snippet}

{#if isCreate}
  <Modal label="New agent" kind="dialog" compact onclose={() => { if (!saving) oncancel(); }}>
    <form class="workspace-dialog" aria-label="Create agent" novalidate onsubmit={submit}>
      <header class="workspace-dialog-head">
        <div><h2>New agent</h2><p class="muted caption">{step === 'ward' ? 'Choose where this agent will work.' : 'Define the work for this agent.'}</p></div>
        <button type="button" class="icon-button" aria-label="Close" disabled={saving} onclick={oncancel}><X size={18} /></button>
      </header>
      <nav class="wizard-steps" aria-label="Agent setup steps">
        <span aria-current={step === 'ward' ? 'step' : undefined}>1. Ward</span>
        <ChevronRight size={14} aria-hidden="true" />
        <span aria-current={step === 'agent' ? 'step' : undefined}>2. Agent definition</span>
      </nav>
      <div class="workspace-dialog-content">
        {#if error && (step === 'ward' || (!invalidName && !advancedError))}<p class="form-err" role="alert">{error}</p>{/if}
        {#if step === 'ward'}
          <fieldset class="location-options">
            <legend class="field-label">Ward location</legend>
            <label class="location-option">
              <input type="radio" name="ward-location" bind:group={wardMode} value="default" aria-labelledby="ward-location-default" aria-describedby={vaultRoot ? 'ward-location-root' : undefined} />
              <span id="ward-location-default">Default location</span>
              {#if vaultRoot}<code id="ward-location-root" class="muted">{vaultRoot}</code>{/if}
            </label>
            <label class="location-option">
              <input type="radio" name="ward-location" bind:group={wardMode} value="custom" />
              <span>Choose a location</span>
            </label>
          </fieldset>
          <label><span class="field-label">Ward name</span>
            <input bind:value={wardName} placeholder="personal-wiki" maxlength="64" />
          </label>
          {#if wardMode === 'custom'}
            <label><span class="field-label">New folder path</span>
              <input class="mono" bind:value={wardPath} placeholder={defaultPath || 'Enter an absolute path'} />
            </label>
            <p class="muted caption">Enter the full path for the new folder.</p>
          {/if}
          {#if wardMode === 'custom' ? customPath : defaultPath}
            <p class="muted caption destination">New folder <code>{wardMode === 'custom' ? customPath : defaultPath}</code></p>
          {:else if wardMode === 'default' && wardsFailed}
            <p class="muted caption">Karta will create the folder in the configured ward location.</p>
            <button class="studio-btn" type="button" onclick={() => void loadWards()}>Retry loading location</button>
          {/if}
          {#if inspection && (inspection.actions[0] !== 'create' || inspection.actions.length > 1)}
            {#if inspection.message}<p role="status" class="muted caption">{inspection.message}</p>{/if}
            {#if inspection.registered_path && inspection.registered_path !== inspection.path}
              <button type="button" class="studio-btn" onclick={() => {
                wardMode = 'custom';
                wardPath = inspection?.registered_path ?? '';
              }}>Use registered location</button>
            {/if}
            {#if inspection.actions.length}
              <fieldset class="location-options">
                <legend class="field-label">Ward recovery</legend>
                {#each inspection.actions as choice (choice)}
                  <label class="location-option">
                    <input type="radio" name="ward-recovery" value={choice} bind:group={action} onchange={() => (confirmed = false)} />
                    <span>{actionLabels[choice]}</span>
                  </label>
                {/each}
              </fieldset>
            {/if}
            {#if action === 'replace'}
              <p class="form-err ward-context">This replaces all files in <code>{inspection.path}/.zbot/</code>, including instructions, memory, daily history, skills, and configuration. Your ward notes and conversations stay available.</p>
              <label class="check"><input type="checkbox" bind:checked={confirmed} /><span>Replace all ward runtime files</span></label>
            {:else if action === 'recreate'}
              <p class="muted caption">The folder is missing. Recreating it keeps the same ward identity and starts with fresh runtime files. If you moved it, choose its current location to relink it.</p>
            {:else if keepInstructions}
              <p class="muted caption">The agent will use the ward’s saved instructions.</p>
            {/if}
            {#if inspection.locality_unknown}
              <p class="muted caption">The previous model policy is unavailable. This ward will require local models unless you change that choice.</p>
              {#if inspection.registered_path && (action === 'recreate' || action === 'replace')}
                <label class="check"><input type="checkbox" bind:checked={allowRemote} /><span>Allow remote models after recovery</span></label>
              {/if}
            {/if}
          {/if}
        {:else}
          <p class="ward-context muted caption">Ward <strong>{wardSlug}</strong></p>
          {#if keepInstructions}<p class="muted caption">Karta will use the existing ward instructions.</p>{/if}
          <label><span class="field-label">Display name</span>
            <input bind:this={displayField!} oninput={updateDisplayName} bind:value={form.displayName} placeholder="Release Reviewer" maxlength="256" />
          </label>
          <details class="file-name" bind:open={nameOpen}>
            <summary><code>{draftName || 'agent-name'}.yaml</code> <span>Edit file name</span></summary>
            <label><span class="field-label">Name</span>
              <input class="mono" bind:this={nameField!} oninput={() => { manualName = true; }} bind:value={form.name} aria-invalid={invalidName || undefined} />
            </label>
            {#if invalidName}<p class="form-err" role="alert">{error}</p>{/if}
          </details>
          <div class="goal-field">
            <label class="field-label" for="agent-goal">Goal</label>
            <div class="goal-input">
              <textarea id="agent-goal" rows="2" bind:value={form.description} placeholder="What should this agent achieve?" maxlength="2048"></textarea>
              <button type="button" class="studio-btn icon-button" aria-label="Generate instructions from goal"
                title={drafting ? 'Generating instructions…' : defaultModel ? `Generate instructions with ${defaultModel}` : 'Choose a default model in Quick Chat'}
                aria-busy={drafting} onclick={() => void generateDraft()} disabled={saving || drafting || keepInstructions || !defaultModel || !form.description.trim()}>
                {#if drafting}<LoaderCircle size={17} aria-hidden="true" />{:else}<Sparkles size={17} aria-hidden="true" />{/if}
              </button>
            </div>
            {#if !defaultModel}<p class="muted caption">Choose a default model in Quick Chat to generate instructions.</p>{/if}
            {#if draftError}<p class="form-err" role="alert">{draftError}</p>{/if}
            {#if drafting || draftStatus}<p class="muted caption" role="status">{drafting ? 'Generating instructions…' : draftStatus}</p>{/if}
          </div>
          <label><span class="field-label">Notes (optional)</span>
            <textarea rows="2" bind:value={goalNotes} placeholder="Add constraints, examples or anything the agent should know." maxlength="8192"></textarea>
          </label>
          {#if !keepInstructions}
          <section class="instruction-fields" aria-labelledby="instructions-heading">
            <h3 id="instructions-heading">Instructions</h3>
            <label><span class="field-label">Procedures</span><textarea rows="2" bind:value={procedures} placeholder="Rules and methods to follow." maxlength="8192"></textarea></label>
            <label><span class="field-label">Workflow</span><textarea rows="2" bind:value={workflow} placeholder="Steps to take, in order." maxlength="8192"></textarea></label>
            <label><span class="field-label">Error handling</span><textarea rows="2" bind:value={errorHandling} placeholder="When to retry, stop or ask for help." maxlength="8192"></textarea></label>
          </section>
          {/if}
          <label class="check"><input type="checkbox" bind:checked={form.alayaEnabled} /><span>Enable Alaya memory</span></label>
          <p class="muted caption">The agent can always read the ward’s MEMORY.md.</p>
          {@render additionalFields()}
        {/if}
      </div>
      <footer class="workspace-dialog-footer">
        {#if step === 'agent'}
          <button type="button" class="studio-btn wizard-back" disabled={saving || drafting} onclick={() => { error = ''; step = 'ward'; }}>Back</button>
        {/if}
        <button type="button" class="studio-btn" disabled={saving} onclick={oncancel}>Cancel</button>
        <button type="submit" class="studio-btn primary" disabled={saving || drafting || (step === 'ward' && !!inspection && (!action || (action === 'replace' && !confirmed)))}>{step === 'ward' ? 'Continue' : saving ? 'Saving…' : 'Create agent'}</button>
      </footer>
    </form>
  </Modal>
{:else}
<form class="agent-form" onsubmit={submit} aria-label={`Configure ${initial?.name}`}>
  <header class="form-head">
    <div>
      <h2>Configure {'$' + initial?.name}</h2>
      <p class="muted caption">Stored as pure YAML under <code>~/.zbot/agents/{form.name || '<name>'}.yaml</code>. Shared Alaya memory applies across agents.</p>
    </div>
    <div class="form-actions">
      <button type="button" class="studio-btn" disabled={saving} onclick={oncancel}>Cancel</button>
      <button type="submit" class="studio-btn primary" disabled={saving}>{saving ? 'Saving…' : 'Save changes'}</button>
    </div>
  </header>

  {#if error && !advancedError}
    <p class="form-err" role="alert">{error}</p>
  {/if}

  {@render identity()}
  {@render promptField()}
  <label class="check"><input type="checkbox" bind:checked={form.alayaEnabled} /><span>Enable Alaya memory</span></label>
  {@render additionalFields()}
</form>
{/if}

<style>
  .wizard-steps { display: flex; align-items: center; gap: var(--ds-space-2); padding: var(--ds-space-2) var(--ds-space-6); color: var(--ds-color-muted); border-bottom: 1px solid var(--ds-color-border-subtle); }
  .wizard-steps [aria-current] { color: var(--ds-color-text); font-weight: 600; }
  .wizard-back { margin-inline-end: auto; }
  .ward-context { overflow-wrap: anywhere; }
  .instruction-fields { display: grid; gap: var(--ds-space-3); grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr)); border-block-start: 1px solid var(--ds-color-border-subtle); padding-block-start: var(--ds-space-3); }
  .goal-field { display: grid; gap: var(--ds-space-2); }
  .goal-input { display: flex; align-items: flex-start; gap: var(--ds-space-2); }
  .goal-input textarea { min-width: 0; }
  .goal-input .icon-button { padding: 0; background: var(--ds-color-accent-soft); color: var(--ds-color-accent-text); }
  .goal-input .icon-button:hover:not(:disabled) { background: var(--ds-color-hover); }
  .instruction-fields h3, .instruction-fields label:last-child { grid-column: 1 / -1; }
  .instruction-fields h3 { margin: 0; font-size: var(--ds-font-control); font-weight: var(--ds-weight-semibold); }
  @media (max-width: 64rem) { .instruction-fields { grid-template-columns: minmax(0, 1fr); } }
  .agent-form { display: grid; gap: var(--ds-space-4); max-width: 48rem; }
  .form-head { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--ds-space-4); padding-bottom: var(--ds-space-3); border-bottom: 1px solid var(--ds-color-border-subtle); }
  .form-head h2 { font-size: var(--ds-font-dialog); font-weight: 600; }
  .caption { font-size: var(--ds-font-caption); margin-top: 2px; }
  .form-actions { display: flex; gap: var(--ds-space-2); flex-shrink: 0; }
  .form-err { padding: var(--ds-space-2) var(--ds-space-3); border-radius: var(--ds-radius-control); background: var(--ds-color-danger-soft); color: var(--ds-color-danger-text); font-size: var(--ds-font-nav); }
  .field-label { font-size: var(--ds-font-caption); font-weight: 500; color: var(--ds-color-muted); }
  .grid-two { display: grid; grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr)); gap: var(--ds-space-3); }
  .grid-three { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-3); }
  .fieldset { border: 1px solid var(--ds-color-border); border-radius: 8px; padding: var(--ds-space-3); margin: 0; display: grid; gap: var(--ds-space-2); }
  .location-options { display: grid; gap: var(--ds-space-2); padding: 0; margin: 0; border: 0; min-inline-size: 0; }
  .location-options legend { margin-block-end: var(--ds-space-2); }
  .location-option { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: var(--ds-space-1) var(--ds-space-3); align-items: center; padding: var(--ds-space-3); border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); cursor: pointer; }
  .location-option:hover { background: var(--ds-color-hover); }
  .location-option:has(input:checked) { border-color: var(--ds-color-border-strong); background: var(--ds-color-accent-soft); font-weight: var(--ds-weight-semibold); }
  .location-option input { inline-size: auto; min-height: auto; padding: 0; margin: 0; }
  .location-option code { grid-column: 2; font-weight: normal; font-size: var(--ds-font-caption); overflow-wrap: anywhere; }
  .destination { display: grid; gap: var(--ds-space-1); border-block-start: 1px solid var(--ds-color-border); padding-block-start: var(--ds-space-2); }
  .destination code { color: var(--ds-color-text); overflow-wrap: anywhere; }
  .radio-row, .checks-row { display: flex; flex-wrap: wrap; gap: var(--ds-space-4); }
  .radio, .check { display: inline-flex; align-items: center; gap: var(--ds-space-2); font-size: var(--ds-font-nav); cursor: pointer; }
  .radio input, .check input { width: auto; min-height: auto; padding: 0; margin: 0; }
  .prompt-box, .workspace-dialog-content textarea { border: 1px solid var(--ds-color-border-strong); border-radius: var(--ds-radius-control); padding: var(--ds-space-2) var(--ds-space-3); background: var(--ds-color-field); font-size: var(--ds-font-nav); line-height: 1.5; resize: vertical; width: 100%; }

  .workspace-dialog-content .field-label { font-size: var(--ds-font-nav); font-weight: 600; color: var(--ds-color-text); }
  .workspace-dialog-content input:not([type='checkbox'], [type='radio']) { background: var(--ds-color-field); }
  .workspace-dialog-content textarea::placeholder { color: var(--ds-color-muted); opacity: 1; }
  .advanced-fields:not([hidden]) { display: grid; gap: var(--ds-space-3); }
  .advanced-fields .grid-two, .advanced-fields .grid-three { grid-template-columns: minmax(0, 1fr); }
  .advanced-toggle, .yaml-preview summary { display: list-item; min-height: var(--ds-control-compact); padding-block: var(--ds-space-1); border-block-start: 1px solid var(--ds-color-border); color: var(--ds-color-muted); text-align: start; cursor: pointer; }
  .advanced-toggle { display: flex; align-items: center; gap: var(--ds-space-2); }
  .advanced-toggle :global(.expanded) { transform: rotate(90deg); }
  .file-name summary { color: var(--ds-color-muted); font-size: var(--ds-font-caption); cursor: pointer; }
  .file-name summary span { margin-inline-start: var(--ds-space-2); }
  .file-name label { margin-block: var(--ds-space-2); }
  .yaml-preview pre { margin: 0; padding: var(--ds-space-3); overflow: auto; max-height: 18rem; background: var(--ds-color-field); font-family: var(--ds-font-mono); font-size: var(--ds-font-caption); line-height: 1.6; white-space: pre-wrap; overflow-wrap: anywhere; }
  .yaml-key { color: var(--ds-color-accent-text); }
</style>
