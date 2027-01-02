<!-- BLOCK: Script -->
<script lang="ts">
  import { Plus } from "@lucide/svelte";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
  import { flushSync } from "svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneConfirmationModal from "../../component/common/AriadneConfirmationModal.svelte";
  import AriadneRegistrationModal from "../../component/common/AriadneRegistrationModal.svelte";
  import AriadneView from "../../component/structure/AriadneView.svelte";
  import { Service } from "../../lib/model/service";
  import type { ServiceInput } from "../../lib/model/serviceInput";
  import { ServiceUniqueValidator } from "../../lib/validation/domain/serviceUniqueValidator";
  import ServiceEntry, { type EntryOptions } from "./ServiceEntry.svelte";
  import ServiceTable from "./ServiceTable.svelte";

  // SECTION: Props
  type Props = {
    services: Service[];
    onCreate: (input: ServiceInput) => Promise<void>;
    onEdit: (input: ServiceInput) => Promise<void>;
    onDelete: (serviceID: string) => Promise<void>;
  };

  let { services, onCreate, onEdit, onDelete }: Props = $props();

  // SECTION: Service Registration
  type Registration = {
    initialService: Service;
    options: EntryOptions;
    onConfirm: (input: ServiceInput) => Promise<void>;
  };

  let registration = $state.raw<Registration>();
  let serviceEntry = $state<ServiceEntry>();
  let registrationModal = $state<AriadneRegistrationModal>();

  // FUNCTION: Open Registration Modal
  function openRegistrationModal(value: Registration): void {
    // NOTE: Complete form recreation before opening the modal.
    flushSync(() => {
      registration = value;
    });

    registrationModal?.open();
  }

  // FUNCTION: Open Create Modal
  function openCreateModal(): void {
    openRegistrationModal({
      initialService: new Service("", ""),
      options: {
        idEditable: true,
        description: "サービスを登録します。",
        submitLabel: "登録",
        validators: [new ServiceUniqueValidator(services.map((service) => service.id))],
      },
      onConfirm: onCreate,
    });
  }

  // FUNCTION: Open Edit Modal
  function openEditModal(service: Service): void {
    openRegistrationModal({
      initialService: service,
      options: {
        idEditable: false,
        description: "サービスを変更します。",
        submitLabel: "更新",
        submitCondition: (input) => input.hasChanges(),
      },
      onConfirm: onEdit,
    });
  }

  // FUNCTION: Confirm Registration
  async function confirmRegistration(input: ServiceInput): Promise<void> {
    registrationModal?.close();
    await registration!.onConfirm(input);
  }

  // SECTION: Service Deletion
  let deleteModal: AriadneConfirmationModal;
  let deletionTarget = $state<Service>();

  // FUNCTION: Open Delete Modal
  function openDeleteModal(service: Service): void {
    deletionTarget = service;
    deleteModal.open();
  }

  // FUNCTION: Confirm Delete
  async function confirmDelete(): Promise<void> {
    deleteModal.close();
    await onDelete(deletionTarget!.id);
  }
</script>

<!-- BLOCK: Markup -->
<!-- SECTION: Service List -->
<AriadneView>
  <div class="service-content">
    <h3>サービス一覧</h3>
    <div class="service-list">
      <ServiceTable {services} onEdit={openEditModal} onDelete={openDeleteModal} />
    </div>
    <div class="service-actions">
      <AriadneButton label="追加" icon={Plus} variant="secondary" onclick={openCreateModal} />
    </div>
  </div>
</AriadneView>

<!-- SECTION: Service Entry -->
<!-- TODO: I05 Place ServiceEntry directly inside AriadneModal. -->
{#if registration}
  {#key registration}
    <ServiceEntry
      bind:this={serviceEntry}
      initialService={registration.initialService}
      options={registration.options}
      onConfirm={confirmRegistration}
    />
  {/key}
{/if}

<!-- SECTION: Service Registration Modal -->
<AriadneRegistrationModal bind:this={registrationModal} contents={registrationContents} action={registrationAction} />

<!-- SECTION: Service Registration Snippets -->
<!-- TODO: I05 Remove snippet forwarding. -->
<!-- NOTE: Keep the modal mounted independently of the form lifecycle. -->
{#snippet registrationContents()}
  {#if serviceEntry}
    {@render serviceEntry.getContents()()}
  {/if}
{/snippet}

{#snippet registrationAction()}
  {#if serviceEntry}
    {@render serviceEntry.getAction()()}
  {/if}
{/snippet}

<!-- SECTION: Service Deletion Modal -->
<AriadneConfirmationModal
  bind:this={deleteModal}
  icon={TriangleAlert}
  message={`サービスを削除しますか？\nサービスに含まれるDB・APIの設計データも削除されます。\n\nID: ${deletionTarget?.id ?? ""}\nName: ${deletionTarget?.name ?? ""}`}
>
  {#snippet action()}
    <AriadneButton label="削除" variant="danger" onclick={confirmDelete} />
  {/snippet}
</AriadneConfirmationModal>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Service Layout */
  .service-content {
    width: 650px;
  }

  .service-content h3 {
    margin: 0;

    color: var(--color-text);

    border-bottom: 1px solid var(--color-border);

    font-size: var(--font-size-16);
    font-weight: var(--font-weight-semibold);
  }

  .service-list {
    display: flex;
    flex-direction: column;

    max-height: 350px;

    margin-top: var(--spacing-8);
  }

  .service-actions {
    display: flex;
    justify-content: flex-start;

    margin-top: var(--spacing-12);
  }
</style>
