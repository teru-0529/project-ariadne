<!-- BLOCK: Module Script -->
<script module lang="ts">
  // SECTION: Types
  export type RegistrationOptions = {
    idEditable: boolean;
    description: string;
    submitLabel: string;
  };
</script>

<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import TextField from "../../component/field/TextField.svelte";
  import type { Service } from "../../lib/model/service";

  // SECTION: Props
  type Props = {
    initialService: Service;
    options: RegistrationOptions;
    onConfirm: () => void;
  };

  // TODO: I06: Remove this suppression when the confirmation callback is connected.
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  let { initialService, options, onConfirm }: Props = $props();

  // SECTION: State
  let idField = $state<TextField>();
  let nameField = $state<TextField>();

  // TODO: I05: Create ServiceInput after field initialization.

  // SECTION: Service Registration
  // FUNCTION: Confirm Registration
  function confirmRegistration(): void {
    // TODO: I08: Control confirmation based on validation results.
    idField!.validate();
    nameField!.validate();

    // TODO: I05: Verify values through ServiceInput.
    alert(`ID: ${idField!.getValue()}\nName: ${nameField!.getValue()}`);

    // TODO: I06: Connect the confirmation callback and remove the temporary alert.
    // onConfirm();
  }

  // FUNCTION: Get Contents
  export function getContents(): Snippet {
    return contents;
  }

  // FUNCTION: Get Action
  export function getAction(): Snippet {
    return action;
  }
</script>

<!-- BLOCK: Markup -->
<!-- SECTION: Contents -->
{#snippet contents()}
  <p class="description">{options.description}</p>
  <div class="fields">
    <TextField
      bind:this={idField}
      variant={options.idEditable ? "edit" : "reference"}
      label="ID"
      value={initialService.id}
      required={options.idEditable}
      reserveErrorSpace={true}
    />
    <TextField bind:this={nameField} variant="edit" label="Name" value={initialService.name} required={true} />
  </div>
{/snippet}

<!-- SECTION: Action -->
{#snippet action()}
  <AriadneButton label={options.submitLabel} onclick={confirmRegistration} />
{/snippet}

<!-- BLOCK: Style -->
<style>
  /* SECTION: Description */
  .description {
    margin: 0;

    color: var(--color-text);

    font-size: var(--font-size-10);

    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  /* SECTION: Fields */
  .fields {
    display: flex;
    flex-direction: column;

    gap: var(--spacing-12);

    margin-top: var(--spacing-24);
  }
</style>
