<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  // SECTION: Props
  interface Props {
    children: Snippet;
  }

  let { children }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<div class="view">
  {@render children()}
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: View Layout */
  .view {
    width: 100%;
    height: 100%;

    box-sizing: border-box;

    padding: 0 var(--spacing-24) var(--spacing-16);

    overflow: auto;
  }
</style>
