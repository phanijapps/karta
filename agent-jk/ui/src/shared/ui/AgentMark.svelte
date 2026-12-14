<script lang="ts">
  let { label }: { label: string } = $props();
  const initials = $derived(label.trim().split(/[\s-]+/).slice(0, 2)
    .map((word) => Array.from(word)[0] ?? '').join('').toUpperCase());
</script>

<span class="agent-mark" aria-hidden="true">{initials}</span>

<style>
  .agent-mark {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    flex: none;
    border-radius: var(--ds-radius-control);
    color: var(--ds-color-agent-badge-text);
    background: var(--ds-color-agent-badge);
    font-weight: 700;
  }
</style>
