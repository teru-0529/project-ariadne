<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { handleError } from "../../lib/frontendError";
  import { type OperationResultCallback, OperationStatus } from "../../lib/operationResult";
  import { refreshAriadneStatus, resolveActiveService } from "./ConfigBindings";
  import { ConfigContext, ConfigPageId, type ConfigScreen } from "./ConfigContext.svelte";
  import ConfigPage from "./ConfigPage.svelte";

  // SECTION: Props
  type Props = {
    onResult: OperationResultCallback;
  };

  let { onResult }: Props = $props();

  // SECTION: Context
  const context = new ConfigContext();
  const screen = $derived(context.getScreen());

  // SECTION: Navigation
  let isInitialized = $state(false);

  onMount(() => {
    void initialize().then(() => {
      isInitialized = true;
    });
  });

  // FUNCTION: Initialize
  async function initialize(): Promise<void> {
    try {
      await resolveActiveService();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    await navigate({ page: ConfigPageId.Config });
  }

  // FUNCTION: Navigate
  async function navigate(request: ConfigScreen = context.getScreen()): Promise<void> {
    try {
      await refreshAriadneStatus();
      await context.prepare(request);
      context.commit();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
    }
  }
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#if !isInitialized}
    <!-- NOTE: Nothing is displayed during initialization. -->
  {:else if screen.page === ConfigPageId.Welcome}
    <AriadneWelcome />
  {:else if screen.page === ConfigPageId.Config}
    <ConfigPage {context} {onResult} onNavigate={navigate} />
  {/if}
</AriadneManagement>
