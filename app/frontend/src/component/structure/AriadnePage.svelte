<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  import AriadneManualIcon from "../common/AriadneManualIcon.svelte";

  // SECTION: Props
  interface Props {
    title: string;
    manualPageId?: string;
    children: Snippet;
  }

  let { title, manualPageId, children }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<div class="page">
  <!-- SECTION: Page Header -->
  <div class="page-header">
    <h2>
      {title}
      {#if manualPageId}
        <AriadneManualIcon pageId={manualPageId} />
      {/if}
    </h2>

    <!-- FUTURE: Add page actions. -->
  </div>

  <!-- SECTION: Content Area -->
  <div class="content-area">
    {@render children()}
  </div>
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Page Layout */
  .page {
    width: 100%;
    height: 100%;

    display: flex;
    flex-direction: column;

    overflow: hidden;
  }

  /* SECTION: Page Header */
  .page-header {
    flex-shrink: 0;

    display: flex;
    align-items: center;
    justify-content: space-between;

    padding: var(--spacing-8) var(--spacing-16);
  }

  .page-header h2 {
    margin: 0;

    color: var(--color-text);

    font-size: var(--font-size-20);
    font-weight: var(--font-weight-semibold);

    display: flex;
    align-items: center;
    gap: var(--spacing-8);
  }

  /* SECTION: Content Area */
  .content-area {
    flex: 1;

    min-width: 0;
    min-height: 0;

    overflow: hidden;
  }
</style>
