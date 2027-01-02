<!-- BLOCK: Module Script -->
<script module lang="ts">
  import { ServiceInput } from "../../lib/model/serviceInput";
  import type { Validator } from "../../lib/validation/validator";

  // SECTION: Types
  export type EntryOptions = {
    idEditable: boolean;
    description: string;
    submitLabel: string;
    validators?: Validator<string>[];
    submitCondition?: (input: ServiceInput) => boolean;
  };
</script>

<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import TextField from "../../component/field/TextField.svelte";
  import type { Service } from "../../lib/model/service";
  import { ServiceIDValidator } from "../../lib/validation/domain/serviceIDValidator";
  import { ServiceNameValidator } from "../../lib/validation/domain/serviceNameValidator";

  // SECTION: Props
  type Props = {
    initialService: Service;
    options: EntryOptions;
    onConfirm: (input: ServiceInput) => Promise<void>;
  };

  let { initialService, options, onConfirm }: Props = $props();

  // SECTION: State
  let idField = $state<TextField>();
  let nameField = $state<TextField>();

  // SECTION: Derived State
  let serviceInput = $derived(idField && nameField ? new ServiceInput(initialService, idField, nameField) : undefined);

  let canSubmit = $derived(
    serviceInput !== undefined &&
      serviceInput.getValidity() !== "INVALID" &&
      (options.submitCondition?.(serviceInput) ?? true),
  );

  // SECTION: Service Registration

  // FUNCTION: Confirm Registration
  async function confirmRegistration(): Promise<void> {
    serviceInput!.validate();

    if (serviceInput!.getValidity() !== "VALID") {
      return;
    }

    await onConfirm(serviceInput!);
  }

  // TODO: I05 Remove snippet accessors.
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
<!-- TODO: I05 Introduce AriadneFieldForm. -->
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
      validators={options.idEditable ? [new ServiceIDValidator(), ...(options.validators ?? [])] : []}
      reserveErrorSpace={true}
    />
    <TextField
      bind:this={nameField}
      variant="edit"
      label="Name"
      value={initialService.name}
      required={true}
      validators={[new ServiceNameValidator()]}
    />
  </div>
{/snippet}

<!-- SECTION: Action -->
{#snippet action()}
  <AriadneButton label={options.submitLabel} disabled={!canSubmit} onclick={confirmRegistration} />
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
