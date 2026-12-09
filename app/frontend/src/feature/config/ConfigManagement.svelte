<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { ConfigContext, ConfigPageId, type ConfigScreen } from "./ConfigContext.svelte";
  import ConfigPage from "./ConfigPage.svelte";

  // SECTION: Props
  type Props = {
    onError: (message: string) => void;
  };

  let { onError }: Props = $props();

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
    } catch {
      // TODO: Handle the error using handleError and notify the returned message.
      onError("予期しないエラーが発生しました。");
    }
  }
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#if !isInitialized}
    <!-- SECTION: Initializing -->
  {:else if screen.page === ConfigPageId.Welcome}
    <AriadneWelcome />
  {:else if screen.page === ConfigPageId.Config}
    <ConfigPage {context} />
  {/if}
</AriadneManagement>
