<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";
  import { flushSync } from "svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import TextField from "../../component/field/TextField.svelte";
  import type { Service } from "../../lib/model/service";

  // SECTION: Props
  type Props = {
    onConfirm: () => void;
  };

  // TODO: I06: Remove this suppression when the confirmation callback is connected.
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  let { onConfirm }: Props = $props();

  // SECTION: State
  let idEditable = $state(false);
  let description = $state("");
  let submitLabel = $state("");

  let fieldGeneration = $state(0);
  let idField = $state<TextField>();
  let nameField = $state<TextField>();

  // TODO: I05: Remove temporary ID and name state.
  let id = $state("");
  let name = $state("");

  // SECTION: Service Registration
  // FUNCTION: Initialize
  export function initialize(
    initialService: Service,
    initialIdEditable: boolean,
    initialDescription: string,
    initialSubmitLabel: string,
  ): void {
    idEditable = initialIdEditable;
    description = initialDescription;
    submitLabel = initialSubmitLabel;

    // TODO: I05: Initialize fields and create ServiceInput.
    id = initialService.id;
    name = initialService.name;

    flushSync(() => {
      fieldGeneration++;
    });
  }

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
  <p class="description">{description}</p>
  <div class="fields">
    {#key fieldGeneration}
      <TextField
        bind:this={idField}
        variant={idEditable ? "edit" : "reference"}
        label="ID"
        value={id}
        required={idEditable}
        reserveErrorSpace={true}
      />
      <TextField bind:this={nameField} variant="edit" label="Name" value={name} required={true} />
    {/key}
  </div>
{/snippet}

<!-- SECTION: Action -->
{#snippet action()}
  <AriadneButton label={submitLabel} onclick={confirmRegistration} />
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
