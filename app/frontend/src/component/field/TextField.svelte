<!-- BLOCK: Script -->
<script lang="ts">
  import CircleAlert from "@lucide/svelte/icons/circle-alert";

  import { RequiredValidator } from "../../lib/validation/requiredValidator";
  import AriadneOverflowText from "../common/AriadneOverflowText.svelte";
  import type { FieldVariant } from "../structure/AriadneField.svelte";
  import AriadneField from "../structure/AriadneField.svelte";

  // SECTION: Props
  interface Props {
    variant: FieldVariant;
    label?: string;
    value: string;
    lines?: number;
    unavailable?: boolean;
    required?: boolean;
    reserveErrorSpace?: boolean;
  }

  let {
    variant,
    label = "",
    value,
    lines = 1,
    unavailable = false,
    required = false,
    reserveErrorSpace = false,
  }: Props = $props();

  // TODO: Add validation.

  // SECTION: State
  const initialValue = () => value;
  let currentValue = $state(initialValue());
  let validity = $state<"UNKNOWN" | "VALID" | "INVALID">("UNKNOWN");
  let showError = $state(false);
  let errorMessage = $state("");

  // SECTION: Derived State
  let displayError = $derived(showError ? errorMessage : "");

  // SECTION: Validators
  const requiredValidator = new RequiredValidator();

  // SECTION: Initialization
  validateRequired();

  // SECTION: Validation
  // FUNCTION: Validate Required
  function validateRequired(): void {
    if (required && !requiredValidator.validate(currentValue)) {
      validity = "INVALID";
      errorMessage = requiredValidator.getMessage();
      return;
    }

    validity = "UNKNOWN";
    errorMessage = "";
  }

  // FUNCTION: Validate
  export function validate(): void {
    showError = true;

    validateRequired();

    if (validity === "INVALID") {
      return;
    }

    // TODO: Execute additional validators.
    validity = "VALID";
  }

  // SECTION: Event Handlers
  // FUNCTION: Handle Input
  function handleInput(event: Event): void {
    currentValue = (event.currentTarget as HTMLInputElement).value;
    validateRequired();
  }

  // SECTION: Public Methods
  // FUNCTION: Get Value
  export function getValue(): string {
    return currentValue;
  }
</script>

<!-- BLOCK: Markup -->
<AriadneField {variant} {label} errorMessage={displayError} {required} {reserveErrorSpace}>
  {#if variant === "reference"}
    <div class="text-reference">
      {#if unavailable}
        <CircleAlert size="1em" />
      {/if}
      <div class="text-value" style:--lines={lines}>
        {currentValue}
      </div>
    </div>
  {:else if variant === "edit"}
    <input
      class="text-edit"
      class:invalid={displayError !== ""}
      type="text"
      bind:value={currentValue}
      oninput={handleInput}
      onfocusout={validate}
    />
  {:else if variant === "cell-reference"}
    <AriadneOverflowText text={currentValue} />
  {/if}
</AriadneField>

<!-- TODO: Remove temporary validation state display. -->
{#if variant === "edit"}
  <div class="validation-debug">
    Validity: {validity}
    / ShowError: {showError}
    / ErrorMessage: {errorMessage}
  </div>
{/if}

<!-- BLOCK: Style -->
<style>
  /* SECTION: Reference Value */
  .text-reference {
    display: flex;
    align-items: flex-start;

    gap: var(--spacing-4);

    color: var(--color-text);

    font-size: var(--font-size-12);
    line-height: 1.5;
  }

  .text-reference :global(svg) {
    flex-shrink: 0;
    margin-top: 0.25em;
  }

  .text-value {
    min-width: 0;
    height: calc(var(--lines) * 1.5em);

    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: var(--lines);
    line-clamp: var(--lines);

    overflow: hidden;
    overflow-wrap: anywhere;
  }

  /* SECTION: Edit Value */
  .text-edit {
    box-sizing: border-box;

    width: 100%;
    min-width: 0;

    padding: var(--spacing-4) var(--spacing-8);

    color: var(--color-text);
    background: var(--color-surface);

    border: 1px solid var(--color-border);
    border-radius: 4px;

    font-family: inherit;
    font-size: var(--font-size-12);
    line-height: 1.5;
  }

  .text-edit:focus {
    outline-color: var(--color-accent);
  }

  .text-edit.invalid,
  .text-edit.invalid:focus {
    outline: 2px solid #c62828;
    outline-offset: -2px;
  }

  /* SECTION: Validation Debug */
  .validation-debug {
    color: var(--color-text-muted);
    font-size: var(--font-size-9);
  }
</style>
