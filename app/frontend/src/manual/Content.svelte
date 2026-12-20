<!-- BLOCK: Script -->
<script lang="ts">
  import "./content.css";

  // SECTION: Props
  interface Props {
    pageId: string;
    onPageSelect: (pageId: string) => void;
  }

  let { pageId, onPageSelect }: Props = $props();

  // SECTION: Content
  let html = $state("");
  let contentLoadFailed = $state(false);
  let contentElement: HTMLDivElement;

  // FUNCTION: Load content
  async function loadContent(pageId: string, signal: AbortSignal): Promise<void> {
    try {
      // NOTE: Prevent Vite from falling back to the application HTML when content is missing.
      const response = await fetch(`/manual/content/${encodeURIComponent(pageId)}/index.html`, {
        headers: { Accept: "text/plain" },
        signal,
      });

      if (!response.ok) {
        throw new Error(`Failed to load content: ${response.status}`);
      }

      const content = await response.text();

      // NOTE: Ignore results from superseded page requests.
      if (!signal.aborted) {
        html = content;
      }
    } catch {
      if (!signal.aborted) {
        contentLoadFailed = true;
      }
    }
  }

  // FUNCTION: Handle link click
  function handleLinkClick(event: MouseEvent): void {
    if (!(event.target instanceof Element)) {
      return;
    }

    const link = event.target.closest("a");
    if (link === null) {
      return;
    }

    event.preventDefault();

    // NOTE: Extract the page ID from the generated manual link.
    const href = link.getAttribute("href");
    const match = href?.match(/^\/manual\/content\/([^/]+)\/index\.html$/);

    if (match) {
      onPageSelect(match[1]);
    }
  }

  // SECTION: Lifecycle
  $effect(() => {
    const controller = new AbortController();

    // NOTE: Clear the previous content and reset the scroll position.
    html = "";
    contentLoadFailed = false;
    contentElement.scrollTo(0, 0);

    void loadContent(pageId, controller.signal);

    // NOTE: Cancel the previous request when the page changes or the component is destroyed.
    return () => controller.abort();
  });
</script>

<!-- BLOCK: Markup -->
<!-- NOTE: Delegate click events to links in the generated HTML. Links retain native keyboard accessibility. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="manual-content" bind:this={contentElement} onclick={handleLinkClick}>
  {#if contentLoadFailed}
    <p class="content-error">マニュアルを取得できませんでした。</p>
  {:else}
    <!-- NOTE: Render trusted manual HTML generated during the build process. -->
    <!-- eslint-disable-next-line svelte/no-at-html-tags -->
    {@html html}
  {/if}
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Content Layout */
  .manual-content {
    min-width: 0;
    min-height: 0;

    padding: var(--spacing-24);

    overflow-x: hidden;
    overflow-y: auto;
  }

  /* SECTION: Error */
  .content-error {
    margin: var(--spacing-12);

    color: var(--color-text-muted);
    font-size: var(--font-size-11);
  }
</style>
