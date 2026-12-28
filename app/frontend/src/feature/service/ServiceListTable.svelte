<!-- BLOCK: Script -->
<script lang="ts">
  import { Pencil, Trash } from "@lucide/svelte";

  import AriadneIconButton from "../../component/common/AriadneIconButton.svelte";
  import AriadneListTable from "../../component/common/AriadneListTable.svelte";
  import TextField from "../../component/field/TextField.svelte";
  import type { Service } from "../../lib/model/service";

  // SECTION: Props
  type Props = {
    services: Service[];
    onEdit: (service: Service) => void;
    onDelete: (service: Service) => void;
  };

  let { services, onEdit, onDelete }: Props = $props();
</script>

<!-- BLOCK: Markup -->
{#snippet operationCell(service: Service)}
  <div class="operation-buttons">
    <AriadneIconButton label="編集" icon={Pencil} onclick={() => onEdit(service)} />
    <AriadneIconButton label="削除" icon={Trash} variant="danger" onclick={() => onDelete(service)} />
  </div>
{/snippet}

{#snippet idCell(service: Service)}
  <TextField variant="cell-reference" value={service.id} />
{/snippet}

{#snippet nameCell(service: Service)}
  <TextField variant="cell-reference" value={service.name} />
{/snippet}

<AriadneListTable
  data={services}
  getKey={(service) => service.id}
  columns={[
    { key: "operation", header: "", cell: operationCell, width: "80px", align: "center" },
    { key: "id", header: "ID", cell: idCell, width: "180px" },
    { key: "name", header: "Name", cell: nameCell, width: "300px" },
  ]}
/>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Operation Buttons */
  .operation-buttons {
    display: flex;
    align-items: center;
    justify-content: center;

    gap: var(--spacing-8);
  }
</style>
