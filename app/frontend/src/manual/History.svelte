<!-- BLOCK: Script -->
<script lang="ts">
  import { ChevronRight } from "@lucide/svelte";

  // SECTION: Props
  interface Props {
    titles: string[];
    onHistorySelect: (index: number) => void;
  }

  let { titles, onHistorySelect }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<nav aria-label="閲覧履歴">
  {#each titles as title, index (index)}
    {#if index > 0}
      <ChevronRight size={12} class="history-separator" />
    {/if}

    {#if index === titles.length - 1}
      <span class="history-title" aria-current="page" {title}>{title}</span>
    {:else}
      <button type="button" class="history-title history-link" {title} onclick={() => onHistorySelect(index)}>
        {title}
      </button>
    {/if}
  {/each}
</nav>

<!-- BLOCK: Style -->
<style>
  /* SECTION: History Layout */
  nav {
    min-width: 0;
    height: 32px;

    display: flex;
    align-items: center;
    gap: var(--spacing-4);

    padding: 0 var(--spacing-24);

    background: var(--color-background);
    border-bottom: 1px solid var(--color-border);

    overflow: hidden;
  }

  /* SECTION: History Title */
  .history-title {
    min-width: 0;

    color: var(--color-text);
    font-size: var(--font-size-11);
    white-space: nowrap;
    text-overflow: ellipsis;

    overflow: hidden;
  }

  .history-link {
    padding: 0;

    color: var(--color-accent);
    background: transparent;
    border: none;

    font-family: inherit;
    text-decoration: underline;

    cursor: pointer;
  }

  .history-link:focus-visible {
    outline: 2px solid var(--color-accent);
    outline-offset: 1px;
  }

  /* SECTION: Separator */
  nav :global(.history-separator) {
    flex-shrink: 0;

    color: var(--color-text-muted);
  }
</style>
