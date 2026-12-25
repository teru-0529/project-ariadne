<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { handleError } from "../../lib/frontendError";
  import { refreshAriadneStatus, resetAriadne, resetWorkspace } from "./ConfigBindings";
  import { ConfigContext, ConfigPageId, type ConfigScreen } from "./ConfigContext.svelte";
  import ConfigPage from "./ConfigPage.svelte";

  // SECTION: Props
  type Props = {
    onSuccess: (message: string) => void;
    onError: (message: string) => void;
  };

  let { onSuccess, onError }: Props = $props();

  // SECTION: Context
  const context = new ConfigContext();
  const screen = $derived(context.getScreen());

  // SECTION: Navigation
  let isInitialized = $state(false);

  onMount(() => {
    void navigate({ page: ConfigPageId.Config }).then(() => {
      isInitialized = true;
    });
  });

  // FUNCTION: Navigate
  async function navigate(request: ConfigScreen): Promise<void> {
    try {
      await refreshAriadneStatus();
      await context.prepare(request);
      context.commit();
    } catch (error) {
      const message = await handleError(error);
      onError(message);
    }
  }

  // SECTION: Operations

  // FUNCTION: Reset Ariadne
  async function executeResetAriadne(): Promise<void> {
    try {
      await resetAriadne();
      await navigate({ page: ConfigPageId.Config });
      onSuccess("設計データを初期化しました。");
    } catch (error) {
      const message = await handleError(error);
      onError(message);
    }
  }

  // FUNCTION: Reset Workspace
  async function executeResetWorkspace(): Promise<void> {
    try {
      await resetWorkspace();
    } catch (error) {
      const message = await handleError(error);
      onError(message);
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
    <ConfigPage {context} onResetAriadne={executeResetAriadne} onResetWorkspace={executeResetWorkspace} />
  {/if}
</AriadneManagement>
