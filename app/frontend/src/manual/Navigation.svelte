<!-- BLOCK: Script -->
<script lang="ts">
  import { ChevronDown, ChevronRight } from "@lucide/svelte";
  import { untrack } from "svelte";

  import type { Navigation } from "./navigation";

  // SECTION: Props
  interface Props {
    navigation: Navigation;
    pageId: string;
    openRequestId: number;
    onPageSelect: (pageId: string) => void;
  }

  let { navigation, pageId, openRequestId, onPageSelect }: Props = $props();

  // SECTION: Group Expansion
  let expandedGroupIndex: number | undefined = $state();

  // FUNCTION: Toggle group
  function toggleGroup(index: number): void {
    expandedGroupIndex = expandedGroupIndex === index ? undefined : index;
  }

  // FUNCTION: Expand selected group
  function expandSelectedGroup(): void {
    const index = navigation.groups.findIndex((group) => group.pages.some((page) => page.pageId === pageId));

    expandedGroupIndex = index === -1 ? undefined : index;
  }

  // SECTION: Lifecycle
  $effect(() => {
    void openRequestId;
    untrack(() => expandSelectedGroup());
  });
</script>

<!-- BLOCK: Markup -->
<nav>
  {#each navigation.groups as group, index (index)}
    <div class="navigation-group">
      <button
        type="button"
        class="group-title"
        aria-expanded={expandedGroupIndex === index}
        onclick={() => toggleGroup(index)}
      >
        {#if expandedGroupIndex === index}
          <ChevronDown size={14} />
        {:else}
          <ChevronRight size={14} />
        {/if}
        <span>{group.title}</span>
      </button>

      {#if expandedGroupIndex === index}
        <div class="group-pages">
          {#each group.pages as page (page.pageId)}
            <button
              type="button"
              class="page-title"
              class:selected={page.pageId === pageId}
              aria-current={page.pageId === pageId ? "page" : undefined}
              onclick={() => onPageSelect(page.pageId)}
            >
              {page.title}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  {/each}
</nav>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Navigation Layout */
  nav {
    min-width: 0;
    min-height: 0;

    padding: var(--spacing-12) var(--spacing-8);

    background: var(--color-surface);
    border-right: 1px solid var(--color-border);

    overflow: auto;
  }

  /* SECTION: Navigation Group */
  .navigation-group + .navigation-group {
    margin-top: var(--spacing-8);
  }

  .group-title {
    width: 100%;
    min-height: 28px;

    display: flex;
    align-items: center;
    gap: var(--spacing-8);

    padding: var(--spacing-4) var(--spacing-12);

    color: var(--color-text);
    background: transparent;
    border: none;
    border-radius: 4px;

    font-size: var(--font-size-11);
    font-weight: var(--font-weight-semibold);
    text-align: left;

    cursor: pointer;
  }

  /* SECTION: Navigation Page */
  .group-pages {
    padding: var(--spacing-4) 0;
  }

  .page-title {
    width: 100%;
    min-height: 26px;

    display: block;

    padding: var(--spacing-4) var(--spacing-12);
    padding-left: 34px;

    color: var(--color-text);
    background: transparent;
    border: none;
    border-radius: 4px;

    font-size: var(--font-size-11);
    font-weight: var(--font-weight-regular);
    text-align: left;

    cursor: pointer;
  }

  /* SECTION: Interaction */
  .group-title:hover,
  .page-title:hover {
    background: var(--color-accent-light);
  }

  .page-title.selected {
    background: var(--color-accent);
    color: white;
  }

  .group-title:focus-visible,
  .page-title:focus-visible {
    outline: 2px solid var(--color-accent);
    outline-offset: -1px;
  }
</style>
