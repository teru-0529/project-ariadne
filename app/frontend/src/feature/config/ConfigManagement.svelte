<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { ConfigContext } from "./ConfigContext.svelte";
  import ConfigPage from "./ConfigPage.svelte";

  // SECTION: Context
  const context = new ConfigContext();
  const screen = $derived(context.getScreen());

  // SECTION: Lifecycle
  onMount(() => {
    void initializePage();
  });

  // FUNCTION: Initialize page
  async function initializePage(): Promise<void> {
    try {
      await context.prepare({ page: "CONFIG" });
      context.commit();
    } catch {
      // TODO: Notify the Shell of the error.
    }
  }
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#if screen?.page === "CONFIG"}
    <ConfigPage {context} />
  {/if}
</AriadneManagement>
