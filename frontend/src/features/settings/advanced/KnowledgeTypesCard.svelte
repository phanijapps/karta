<script lang="ts">
  import { Network } from '@lucide/svelte';
  import CapabilityCard from './CapabilityCard.svelte';
  import {
    listKnowledgeTypes,
    decideKnowledgeType,
    KnowledgeTypeRefused,
    type KnowledgeType,
    type KnowledgeTypeKind,
    type KnowledgeTypeStatus,
  } from '../../../shared/api/client';

  // The knowledge ontology (knowledge-ontology D-O10): the registry by
  // kind and status — every type with the sentence that explains it, its
  // parent, who supports it and what uses it. Accept retires are the
  // operator's decisions, confirmed here; a refusal shows its reason.
  let open = $state(false);
  let kind = $state<KnowledgeTypeKind>('entity');
  let status = $state<KnowledgeTypeStatus | ''>('');
  let types = $state<KnowledgeType[]>([]);
  let loading = $state(false);
  let connected = $state<boolean | null>(null);
  let error = $state('');
  let notice = $state('');
  let confirm = $state<KnowledgeType | null>(null);
  let busy = $state(false);
  let expanded = $state<string | null>(null);

  const roots = $derived(types.filter((t) => t.parent_key === '' || t.origin === 'seed'));

  async function load() {
    loading = true;
    connected = null;
    error = '';
    try {
      const page = await listKnowledgeTypes({ kind, status: status || undefined, limit: 500 });
      types = page.items;
      connected = true;
    } catch (e) {
      connected = false;
      error = e instanceof Error ? e.message : 'Could not read the ontology';
    } finally {
      loading = false;
    }
  }

  async function apply(action: 'accept' | 'retire') {
    if (!confirm) return;
    const t = confirm;
    confirm = null;
    busy = true;
    error = '';
    notice = '';
    try {
      await decideKnowledgeType(t.id, { expected_revision: t.revision, action });
      notice = action === 'accept' ? `Accepted ${t.name}.` : `Retired ${t.name} — no new assignments; existing ones still read.`;
      await load();
    } catch (e) {
      if (e instanceof KnowledgeTypeRefused) {
        const why: Record<string, string> = {
          stale_revision: 'it changed since you loaded it — review and try again',
          protected_root: 'a seed root cannot be retired',
          live_children: 'retire its children first',
          accepted_limit: 'the registry holds its cap of accepted types — retire one first',
        };
        const refused = `Refused: ${why[e.code] ?? e.code}.`;
        await load(); // the list reflects the daemon's truth (a stale revision reloads)…
        error = refused; // …and THEN the reason is shown — load() clears the line
      } else {
        error = e instanceof Error ? e.message : 'The decision failed';
      }
    } finally {
      busy = false;
    }
  }

  $effect(() => { if (open) void load(); });
</script>

<CapabilityCard
  icon={Network}
  title="Knowledge types"
  description="The ontology the distiller grows — what each type means, where it sits, who proposed it"
  badge={connected === false ? 'Daemon unreachable' : loading ? 'Loading…' : `${types.length} ${kind} types`}
  badgeTone={connected === false ? 'warn' : ''}
  summary={`${roots.length} roots · ${types.filter((t) => t.status === 'proposed').length} proposed · ${types.filter((t) => t.status === 'retired').length} retired`}
  bind:open
>
  {#if connected === false}
    <p class="muted" role="status">Daemon unreachable — start zbotd and reopen Settings.</p>
    <div class="actions"><button class="secondary" onclick={() => void load()}>Retry</button></div>
  {:else if loading}
    <p class="muted" role="status">Loading…</p>
  {:else}
    <div class="fields">
      <label>Kind
        <select bind:value={kind} onchange={() => void load()}>
          <option value="entity">Entity types</option>
          <option value="relation">Relation types</option>
        </select>
      </label>
      <label>Status
        <select bind:value={status} onchange={() => void load()}>
          <option value="">All</option>
          <option value="accepted">Accepted</option>
          <option value="proposed">Proposed</option>
          <option value="retired">Retired</option>
        </select>
      </label>
    </div>
    {#if notice}<p class="muted" role="status" style="color:var(--ds-color-success-text)">{notice}</p>{/if}
    {#if error}<p class="muted" role="alert" style="color:var(--ds-color-danger-text)">{error}</p>{/if}
    {#if types.length === 0}
      <p class="muted">Nothing here yet. The distiller proposes types as it works; proposals with three matching sessions are accepted automatically.</p>
    {:else}
      <ul class="types" aria-label="{kind} types">
        {#each types as t (t.id)}
          <li class="type" class:retired={t.status === 'retired'}>
            <button class="type-head" aria-expanded={expanded === t.id} onclick={() => (expanded = expanded === t.id ? null : t.id)}>
              <span class="type-name"><code>{t.key}</code></span>
              <span class="badge" class:ok={t.status === 'accepted'} class:warn={t.status === 'proposed'}>{t.status}</span>
              {#if t.parent_key}<span class="muted type-parent">a kind of <code>{t.parent_key}</code></span>{/if}
            </button>
            <p class="type-def">{t.definition}</p>
            {#if expanded === t.id}
              <dl class="kv">
                <dt>Support</dt><dd>{t.support} session{t.support === 1 ? '' : 's'}</dd>
                <dt>Usage</dt><dd>{t.usage}</dd>
                {#if t.aliases.length}<dt>Aliases</dt><dd>{t.aliases.join(', ')}</dd>{/if}
                {#if t.decided_by}<dt>Decided</dt><dd>by {t.decided_by}{t.decided_at ? ` · ${new Date(t.decided_at).toLocaleString()}` : ''}</dd>{/if}
                <dt>Revision</dt><dd>{t.revision}</dd>
              </dl>
            {/if}
            <div class="actions">
              {#if t.status === 'proposed'}
                <button class="primary" disabled={busy} onclick={() => (confirm = t)}>Accept</button>
              {/if}
              {#if t.status === 'accepted' && t.origin !== 'seed'}
                <button class="secondary" disabled={busy} onclick={() => (confirm = t)}>Retire</button>
              {/if}
            </div>
          </li>
        {/each}
      </ul>
    {/if}
    {#if confirm}
      <div class="confirm" role="dialog" aria-modal="true" aria-label="Confirm the decision">
        {#if confirm.status === 'proposed'}
          <p>Accept <code>{confirm.key}</code> as an accepted type?</p>
        {:else}
          <p>Retire <code>{confirm.key}</code>?</p>
          <p class="muted">Retiring blocks new assignments; existing entities keep reading with it.</p>
        {/if}
        <div class="actions">
          <button class="primary" disabled={busy} onclick={() => void apply(confirm?.status === 'proposed' ? 'accept' : 'retire')}>Confirm</button>
          <button class="secondary" disabled={busy} onclick={() => (confirm = null)}>Cancel</button>
        </div>
      </div>
    {/if}
  {/if}
</CapabilityCard>

<style>
  .types { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-2); }
  .type { border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); padding: var(--ds-space-2) var(--ds-space-3); }
  .type.retired { opacity: 0.7; }
  .type-head { all: unset; display: flex; flex-wrap: wrap; gap: var(--ds-space-2); align-items: baseline; cursor: pointer; width: 100%; }
  .type-name code { font-size: inherit; }
  .type-parent { margin-left: auto; }
  .type-def { margin: var(--ds-space-1) 0 var(--ds-space-2); }
  .confirm { border: 1px solid var(--ds-color-border); border-radius: var(--ds-radius-control); padding: var(--ds-space-3); margin-top: var(--ds-space-3); }
</style>
