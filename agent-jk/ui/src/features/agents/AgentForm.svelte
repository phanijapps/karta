<script lang="ts">
  import { createAgent, updateAgent, type AgentDetail } from '../../shared/api/client';
  import { buildAgentPayload, emptyAgentForm, formFromDetail, type AgentFormState } from './agent-form-rules';

  let {
    initial = null,
    wards = [],
    onsaved,
    oncancel,
  }: {
    initial?: AgentDetail | null;
    wards?: string[];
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
  let saving = $state(false);
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (saving) return;
    const built = buildAgentPayload(form, isCreate);
    if (built.error) { error = built.error; return; }
    saving = true;
    error = '';
    try {
      const res = isCreate
        ? await createAgent(built.create!)
        : await updateAgent(initial!.name, built.update!);
      if (!res.ok) {
        error = `${res.code}: ${res.error}`;
        return;
      }
      onsaved(res.data);
    } finally {
      saving = false;
    }
  }
</script>

<form class="agent-form" onsubmit={submit} aria-label={isCreate ? 'Create agent' : `Configure ${initial?.name}`}>
  <header class="form-head">
    <div>
      <h2>{isCreate ? 'New agent' : `Configure $${initial?.name}`}</h2>
      <p class="muted caption">Stored as pure YAML under <code>~/.zbot/agents/{form.name || '<name>'}.yaml</code>. Shared Alaya memory applies across agents.</p>
    </div>
    <div class="form-actions">
      <button type="button" class="studio-btn" disabled={saving} onclick={oncancel}>Cancel</button>
      <button type="submit" class="studio-btn primary" disabled={saving}>{saving ? 'Saving…' : isCreate ? 'Create agent' : 'Save changes'}</button>
    </div>
  </header>

  {#if error}
    <p class="form-err" role="alert">{error}</p>
  {/if}

  <div class="grid-two">
    <label>
      <span class="field-label">Name {isCreate ? '(required)' : '(immutable)'}</span>
      <input
        class="mono"
        type="text"
        bind:value={form.name}
        readonly={!isCreate}
        required
        placeholder="coder"
        pattern="^[a-z][a-z0-9-]{'{0,63}'}$"
      />
    </label>
    <label>
      <span class="field-label">Display name</span>
      <input type="text" bind:value={form.displayName} placeholder="Coding Agent" />
    </label>
  </div>

  <label>
    <span class="field-label">Description (enables delegation when non-empty)</span>
    <input type="text" bind:value={form.description} placeholder="Writes and tests Go code in its workspace." />
  </label>

  <fieldset class="fieldset">
    <legend class="studio-section-label">Workspace</legend>
    <div class="radio-row">
      <label class="radio"><input type="radio" bind:group={form.workspaceMode} value="none" /><span>Session run dir</span></label>
      <label class="radio"><input type="radio" bind:group={form.workspaceMode} value="folder" /><span>Local folder</span></label>
      <label class="radio"><input type="radio" bind:group={form.workspaceMode} value="ward" /><span>Ward</span></label>
    </div>
    {#if form.workspaceMode === 'folder'}
      <label>
        <span class="field-label">Folder path (absolute or ~/ outside ~/.zbot)</span>
        <input class="mono" type="text" bind:value={form.folder} placeholder="~/projects/my-app" />
      </label>
    {:else if form.workspaceMode === 'ward'}
      <label>
        <span class="field-label">Ward name</span>
        <input class="mono" type="text" list="karta-ward-options" bind:value={form.ward} placeholder="markets" />
        <datalist id="karta-ward-options">
          {#each wards as w (w)}<option value={w}></option>{/each}
        </datalist>
      </label>
    {/if}
  </fieldset>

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

  <label>
    <span class="field-label">System prompt</span>
    <textarea class="mono prompt-box" rows="10" bind:value={form.systemPrompt} placeholder="You are a focused specialist…"></textarea>
  </label>
</form>

<style>
  .agent-form { display: grid; gap: var(--ds-space-4); max-width: 48rem; }
  .form-head { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--ds-space-4); padding-bottom: var(--ds-space-3); border-bottom: 1px solid var(--ds-color-border-subtle); }
  .form-head h2 { font-size: 1.125rem; font-weight: 600; }
  .caption { font-size: var(--ds-font-caption); margin-top: 2px; }
  .form-actions { display: flex; gap: var(--ds-space-2); flex-shrink: 0; }
  .form-err { padding: var(--ds-space-2) var(--ds-space-3); border-radius: var(--ds-radius-control); background: var(--ds-color-danger-soft); color: var(--ds-color-danger-text); font-size: var(--ds-font-nav); }
  .field-label { font-size: var(--ds-font-caption); font-weight: 500; color: var(--ds-color-muted); }
  .grid-two { display: grid; grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr)); gap: var(--ds-space-3); }
  .grid-three { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-3); }
  .fieldset { border: 1px solid var(--ds-color-border); border-radius: 8px; padding: var(--ds-space-3); margin: 0; display: grid; gap: var(--ds-space-2); }
  .radio-row, .checks-row { display: flex; flex-wrap: wrap; gap: var(--ds-space-4); }
  .radio, .check { display: inline-flex; align-items: center; gap: var(--ds-space-2); font-size: var(--ds-font-nav); cursor: pointer; }
  .radio input, .check input { width: auto; min-height: auto; padding: 0; margin: 0; }
  .prompt-box { border: 1px solid var(--ds-color-border-strong); border-radius: var(--ds-radius-control); padding: var(--ds-space-3); background: var(--ds-color-field); font-size: 0.8125rem; line-height: 1.55; resize: vertical; width: 100%; }
  input[readonly] { color: var(--ds-color-muted); background: var(--ds-color-field); }
</style>
