<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  // SECTION: Props
  interface Props {
    sideNavigation?: Snippet;
    children: Snippet;
  }

  let { sideNavigation, children }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<div class="management">
  <!-- SECTION: Side Navigation -->
  {#if sideNavigation}
    {@render sideNavigation()}
  {/if}

  <!-- SECTION: Page Area -->
  <div class="page-area">
    {@render children()}
  </div>
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Management Layout */
  .management {
    width: 100%;
    height: 100%;

    display: flex;

    overflow: hidden;
  }

  /* SECTION: Page Area */
  .page-area {
    flex: 1;

    min-width: 0;
    min-height: 0;

    padding-inline: var(--spacing-16);

    overflow: hidden;
  }
</style>
