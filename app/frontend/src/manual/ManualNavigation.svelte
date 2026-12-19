<!-- BLOCK: Script -->
<script lang="ts">
  import { ChevronDown } from "@lucide/svelte";

  import type { Navigation } from "./navigation";

  // SECTION: Props
  interface Props {
    navigation: Navigation;
    pageId: string;
    onPageSelect: (pageId: string) => void;
  }

  let { navigation, pageId, onPageSelect }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<nav>
  {#each navigation.groups as group, index (index)}
    <div class="navigation-group">
      <button type="button" class="group-title">
        <ChevronDown size={14} />
        <span>{group.title}</span>
      </button>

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
