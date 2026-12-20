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
      <ChevronRight size={14} />
    {/if}

    {#if index === titles.length - 1}
      <span aria-current="page">{title}</span>
    {:else}
      <button type="button" onclick={() => onHistorySelect(index)}>
        {title}
      </button>
    {/if}
  {/each}
</nav>
