<!-- BLOCK: Module Script -->
<script module lang="ts">
  export type NavigationItem = {
    id: string;
    label: string;
    // TODO: Make required after callback integration.
    onSelect?: () => void;
  };
</script>

<!-- BLOCK: Script -->
<script lang="ts">
  // SECTION: Props
  interface Props {
    title: string;
    items: readonly NavigationItem[];
    footerItem?: NavigationItem;
    current: string;
    // TODO: Remove after callback integration.
    onSelect?: (id: string) => void;
  }

  let { title, items, footerItem, current, onSelect }: Props = $props();

  // SECTION: Navigation Toggle
  let isCollapsed = $state(false);

  // FUNCTION: Toggle navigation
  function toggleNavigation(): void {
    isCollapsed = !isCollapsed;
  }

  // FUNCTION: Select navigation item
  // TODO: Remove the fallback after callback integration.
  function selectItem(item: NavigationItem): void {
    if (item.onSelect) {
      item.onSelect();
    } else {
      onSelect?.(item.id);
    }
  }
</script>

<!-- BLOCK: Markup -->
<nav class="side-navigation" class:collapsed={isCollapsed} aria-label={title}>
  <!-- SECTION: Toggle -->
  <div class="navigation-toggle">
    <button
      type="button"
      aria-label={`${title}を${isCollapsed ? "復元" : "最小化"}`}
      aria-expanded={!isCollapsed}
      onclick={toggleNavigation}
    >
      <svg
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <path d="M3 5h4v4H3z" />
        <path d="M11 7h10" />
        <path d="M3 15h4v4H3z" />
        <path d="M11 17h10" />
      </svg>

      {#if !isCollapsed}
        <span class="navigation-title">{title}</span>

        <svg
          class="toggle-icon"
          width="14"
          height="14"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path d="m15 18-6-6 6-6" />
        </svg>
      {/if}
    </button>
  </div>

  {#if !isCollapsed}
    <!-- SECTION: Navigation Items -->
    <div class="navigation-items">
      {#each items as item (item.id)}
        <button
          type="button"
          class:current={current === item.id}
          aria-current={current === item.id ? "page" : undefined}
          onclick={() => selectItem(item)}
        >
          {item.label}
        </button>
      {/each}
    </div>

    <!-- SECTION: Footer -->
    {#if footerItem}
      <div class="navigation-footer">
        <button
          type="button"
          class:current={current === footerItem.id}
          aria-current={current === footerItem.id ? "page" : undefined}
          onclick={() => selectItem(footerItem)}
        >
          {footerItem.label}
        </button>
      </div>
    {/if}
  {/if}
</nav>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Navigation Layout */
  .side-navigation {
    width: 200px;
    height: 100%;

    display: flex;
    flex-direction: column;
    flex-shrink: 0;

    background: var(--color-surface);
    border-right: 1px solid var(--color-border);
  }

  .side-navigation.collapsed {
    width: 40px;
  }

  /* SECTION: Navigation Toggle */
  .navigation-toggle {
    flex-shrink: 0;

    padding: var(--spacing-4);

    border-bottom: 1px solid var(--color-border);
  }

  .navigation-toggle button {
    width: 100%;
    height: 28px;

    display: flex;
    align-items: center;
    gap: var(--spacing-4);

    padding-inline: var(--spacing-4);

    color: var(--color-text-muted);
    background: transparent;
    border: none;
    border-radius: 4px;

    cursor: pointer;
  }

  .collapsed .navigation-toggle button {
    justify-content: center;

    padding-inline: 0;
  }

  .navigation-title {
    flex: 1;

    font-weight: var(--font-weight-semibold);
    text-align: left;
  }

  .toggle-icon {
    flex-shrink: 0;
  }

  .navigation-toggle button:hover {
    background: var(--color-accent-light);
  }

  .navigation-toggle button:focus-visible {
    outline: 2px solid var(--color-accent);
    outline-offset: -1px;
  }

  /* SECTION: Navigation Items */
  .navigation-items {
    flex: 1;
    min-height: 0;

    display: flex;
    flex-direction: column;
    gap: var(--spacing-4);

    padding: var(--spacing-8);

    overflow-y: auto;
  }

  .navigation-items button {
    flex-shrink: 0;
  }

  /* SECTION: Navigation Footer */
  .navigation-footer {
    flex-shrink: 0;

    display: flex;
    flex-direction: column;

    padding: var(--spacing-8);

    border-top: 1px solid var(--color-border);
  }

  /* SECTION: Navigation Button */
  .navigation-items button,
  .navigation-footer button {
    width: 100%;
    height: 28px;

    padding-inline: var(--spacing-8);

    color: var(--color-text);
    background: transparent;
    border: none;
    border-radius: 4px;

    text-align: left;

    cursor: pointer;
  }

  .navigation-items button.current,
  .navigation-footer button.current {
    color: var(--color-accent);
    background: var(--color-accent-light);
    font-weight: var(--font-weight-medium);
  }

  .navigation-items button:hover,
  .navigation-footer button:hover {
    background: var(--color-accent-light);
  }

  .navigation-items button:focus-visible,
  .navigation-footer button:focus-visible {
    outline: 2px solid var(--color-accent);
    outline-offset: -2px;
  }
</style>
