<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { handleError } from "../../lib/frontendError";
  import { ConfigContext, ConfigPageId, type ConfigScreen } from "./ConfigContext.svelte";
  import ConfigPage from "./ConfigPage.svelte";

  // SECTION: Props
  type Props = {
    onError: (message: string) => void;
  };

  let { onError }: Props = $props();

  // SECTION: State
  let configPage = $state<ConfigPage | undefined>(undefined);

  // SECTION: Context
  const context = new ConfigContext();
  const screen = $derived(context.getScreen());

  // SECTION: Lifecycle
  let isInitialized = $state(false);

  onMount(() => {
    void navigate({ page: ConfigPageId.Config }).then(() => {
      isInitialized = true;
    });
  });

  // SECTION: Navigation

  // FUNCTION: Navigate
  async function navigate(request: ConfigScreen): Promise<void> {
    try {
      await context.prepare(request);
      context.commit();
    } catch (error) {
      const message = await handleError(error);
      onError(message);
    }
  }

  // SECTION: Section Navigation

  // FUNCTION: Focus Section
  export function focusSection(backward: boolean): void {
    configPage?.focusSection(backward);
  }
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#if !isInitialized}
    <!-- SECTION: Initializing -->
  {:else if screen.page === ConfigPageId.Welcome}
    <AriadneWelcome />
  {:else if screen.page === ConfigPageId.Config}
    <ConfigPage bind:this={configPage} {context} />
  {/if}
</AriadneManagement>
