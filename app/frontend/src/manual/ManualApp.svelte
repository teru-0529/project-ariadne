<!-- BLOCK: Script -->
<script lang="ts">
  import { Events } from "@wailsio/runtime";
  import { onMount } from "svelte";

  interface Props {
    pageId: string;
  }

  let { pageId }: Props = $props();

  onMount(() => {
    return Events.On("manual:open", (event) => {
      if (typeof event.data === "string") {
        pageId = event.data;
      }
    });
  });
</script>

<!-- BLOCK: Markup -->
<div class="manual-shell">
  <!-- SECTION: Header -->
  <header>
    <div class="brand">
      <div class="brand-accent">
        <div class="brand-bar"></div>
      </div>

      <div class="brand-title">
        <h1>ARIADNE Manual</h1>
      </div>
    </div>
  </header>

  <!-- SECTION: Main Area -->
  <main>
    <p>Page ID: {pageId}</p>
  </main>

  <!-- SECTION: Footer -->
  <footer></footer>
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Shell Layout */
  .manual-shell {
    width: 100%;
    height: 100%;

    display: grid;
    grid-template-rows: 48px minmax(0, 1fr) 24px;

    overflow: hidden;
  }

  /* SECTION: Header */
  header {
    min-width: 0;

    display: flex;
    align-items: stretch;
    justify-content: space-between;

    padding-right: var(--spacing-16);

    background: var(--color-background);
    border-bottom: 1px solid var(--color-border);

    overflow: hidden;
  }

  .brand {
    display: flex;
    align-items: stretch;

    flex-shrink: 0;
  }

  .brand-accent {
    position: relative;

    width: 36px;

    background: var(--color-accent-light);
  }

  .brand-bar {
    position: absolute;

    top: 0;
    right: 0;
    bottom: 0;

    width: 12px;

    background: var(--color-accent);
  }

  .brand-bar::after {
    position: absolute;

    bottom: 4px;
    left: 100%;

    width: 280px;
    height: 3px;

    content: "";
    background: linear-gradient(to right, var(--color-accent) 0%, var(--color-accent) 55%, transparent 100%);
  }

  .brand-title {
    display: flex;
    align-items: center;

    margin-left: var(--spacing-12);
  }

  .brand-title h1 {
    margin: 0;

    font-size: var(--font-size-20);
    font-weight: var(--font-weight-semibold);
    letter-spacing: 0.02em;
    white-space: nowrap;
  }

  /* SECTION: Main Area */
  main {
    min-width: 0;
    min-height: 0;

    overflow: hidden;
  }

  /* SECTION: Footer */
  footer {
    min-width: 0;

    background: var(--color-footer);
  }
</style>
