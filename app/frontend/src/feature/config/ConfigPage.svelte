<!-- BLOCK: Script -->
<script lang="ts">
  import AriadnePage from "../../component/structure/AriadnePage.svelte";
  import { handleError } from "../../lib/frontendError";
  import { type OperationResultCallback, OperationStatus } from "../../lib/operationResult";
  import { reloadAriadne, resetAriadne, resetWorkspace, setDefaultService } from "./ConfigBindings";
  import type { ConfigContext, ConfigScreen } from "./ConfigContext.svelte";
  import ConfigView from "./ConfigView.svelte";

  // SECTION: Props
  type Props = {
    context: ConfigContext;
    onResult: OperationResultCallback;
    onNavigate: (request?: ConfigScreen) => void;
  };

  let { context, onResult, onNavigate }: Props = $props();

  // SECTION: Data
  const ariadneContext = $derived(context.getData("ariadneContext"));
  const services = $derived(context.getData("services"));

  // SECTION: Operations

  // FUNCTION: Reload Ariadne
  async function executeReloadAriadne(): Promise<void> {
    try {
      await reloadAriadne();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    onResult(OperationStatus.Success, "設計データを再読み込みしました。");
    onNavigate();
  }

  // FUNCTION: Reset Ariadne
  async function executeResetAriadne(): Promise<void> {
    try {
      await resetAriadne();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    onResult(OperationStatus.Success, "設計データを初期化しました。");
    onNavigate();
  }

  // FUNCTION: Reset Workspace
  async function executeResetWorkspace(): Promise<void> {
    try {
      await resetWorkspace();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
    }
  }

  // FUNCTION: Set Default Service
  async function executeSetDefaultService(serviceID: string): Promise<void> {
    try {
      await setDefaultService(serviceID);
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    onResult(OperationStatus.Success, "デフォルトサービスを変更しました。");
    onNavigate();
  }
</script>

<!-- BLOCK: Markup -->

<AriadnePage title="Config">
  <ConfigView
    {ariadneContext}
    {services}
    onReloadAriadne={executeReloadAriadne}
    onResetAriadne={executeResetAriadne}
    onResetWorkspace={executeResetWorkspace}
    onSetDefaultService={executeSetDefaultService}
  />
</AriadnePage>
