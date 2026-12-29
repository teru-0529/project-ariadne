<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneManualIcon from "../../component/common/AriadneManualIcon.svelte";
  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { handleError } from "../../lib/frontendError";
  import { type OperationResultCallback, OperationStatus } from "../../lib/operationResult";
  import { refreshAriadneStatus, resolveActiveService } from "./ElementsBindings";

  // SECTION: Props
  type Props = {
    onResult: OperationResultCallback;
  };

  let { onResult }: Props = $props();

  // SECTION: Navigation
  let isInitialized = $state(false);
  // FUTURE: Manage the current screen through ElementsContext.
  let isWelcome = $state(true);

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

    await navigate();
  }

  // FUNCTION: Navigate
  async function navigate(): Promise<void> {
    try {
      await refreshAriadneStatus();
      isWelcome = false;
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
  {:else if isWelcome}
    <AriadneWelcome />
  {:else}
    <h2>
      項目一覧
      <AriadneManualIcon pageId="element-list" />
    </h2>
  {/if}
</AriadneManagement>
