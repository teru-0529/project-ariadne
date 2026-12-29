<!-- BLOCK: Script -->
<script lang="ts">
  import { Events } from "@wailsio/runtime";
  import { onMount, untrack } from "svelte";

  import Content from "./Content.svelte";
  import History from "./History.svelte";
  import { loadNavigation, type Navigation as NavigationData } from "./navigation";
  import Navigation from "./Navigation.svelte";

  // SECTION: Props
  interface Props {
    pageId: string;
  }

  let { pageId }: Props = $props();

  // SECTION: Navigation
  let navigation = $state<NavigationData>();
  let navigationLoadFailed = $state(false);
  let openRequestId = $state(0);

  // FUNCTION: Initialize navigation
  async function initializeNavigation(): Promise<void> {
    try {
      navigation = await loadNavigation();
    } catch {
      navigationLoadFailed = true;
    }
  }

  // FUNCTION: Open page
  function openPage(selectedPageId: string): void {
    if (pageId !== selectedPageId) {
      history = [...history, selectedPageId].slice(-MAX_HISTORY_LENGTH);
    }

    pageId = selectedPageId;
    openRequestId++;
  }

  // SECTION: History
  const MAX_HISTORY_LENGTH = 5;

  let history = $state<string[]>([untrack(() => pageId)]);

  let historyTitles = $derived(
    history.map((id) => {
      const page = navigation?.groups.flatMap((group) => group.pages).find((page) => page.pageId === id);

      return page?.historyTitle ?? page?.title ?? id;
    }),
  );

  // FUNCTION: Open history
  function openHistory(index: number): void {
    history = history.slice(0, index + 1);
    pageId = history[index];
    openRequestId++;
  }

  // SECTION: Lifecycle
  onMount(() => {
    void initializeNavigation();

    return Events.On("manual:open", (event) => {
      if (typeof event.data === "string") {
        openPage(event.data);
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
    {#if navigation !== undefined}
      <Navigation {navigation} {pageId} {openRequestId} onPageSelect={openPage} />
    {:else}
      <div class="navigation-placeholder">
        {#if navigationLoadFailed}
          <p>目次を取得できませんでした。</p>
        {/if}
      </div>
    {/if}

    <div class="content-area">
      {#if navigation !== undefined}
        <History titles={historyTitles} onHistorySelect={openHistory} />
      {/if}

      <Content {pageId} onPageSelect={openPage} />
    </div>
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

    display: grid;
    grid-template-columns: 220px minmax(0, 1fr);

    overflow: hidden;
  }

  .navigation-placeholder {
    min-width: 0;
    min-height: 0;

    padding: var(--spacing-12) var(--spacing-8);

    background: var(--color-surface);
    border-right: 1px solid var(--color-border);

    overflow: auto;
  }

  .navigation-placeholder p {
    margin: 0;

    color: var(--color-text-muted);
    font-size: var(--font-size-11);
  }

  .content-area {
    min-width: 0;
    min-height: 0;

    display: grid;
    grid-template-rows: auto minmax(0, 1fr);

    overflow: hidden;
  }

  /* SECTION: Footer */
  footer {
    min-width: 0;

    background: var(--color-footer);
  }
</style>
