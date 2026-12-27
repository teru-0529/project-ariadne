<!-- BLOCK: Script -->
<script lang="ts">
  import AriadnePage from "../../component/structure/AriadnePage.svelte";
  import { handleError } from "../../lib/frontendError";
  import type { Service } from "../../lib/model/service";
  import type { ServiceInput } from "../../lib/model/serviceInput";
  import { type OperationResultCallback, OperationStatus } from "../../lib/operationResult";
  import { createService, deleteService } from "./ServiceBindings";
  import ServiceView from "./ServiceView.svelte";

  // SECTION: Props
  type Props = {
    context: {
      getData(key: "services"): Service[];
    };
    onResult: OperationResultCallback;
    onNavigate: () => void;
  };

  let { context, onResult, onNavigate }: Props = $props();

  // SECTION: Data
  const services = $derived(context.getData("services"));

  // SECTION: Operations

  // FUNCTION: Create Service
  async function executeCreate(input: ServiceInput): Promise<void> {
    const values = input.getValues();

    try {
      await createService(values);
      onResult(OperationStatus.Success, "サービスを登録しました。");
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
    }

    onNavigate();
  }

  // FUNCTION: Delete Service
  async function executeDelete(serviceID: string): Promise<void> {
    try {
      await deleteService(serviceID);
      onResult(OperationStatus.Success, "サービスを削除しました。");
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
    }

    onNavigate();
  }
</script>

<!-- BLOCK: Markup -->
<AriadnePage title="サービス管理">
  <ServiceView {services} onCreate={executeCreate} onDelete={executeDelete} />
</AriadnePage>
