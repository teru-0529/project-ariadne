<!-- BLOCK: Script -->
<script lang="ts">
  import CircleAlert from "@lucide/svelte/icons/circle-alert";

  import { RequiredValidator } from "../../lib/validation/basic/requiredValidator";
  import type { Validator, Validity } from "../../lib/validation/validator";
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
    validators?: Validator<string>[];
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
    validators = [],
  }: Props = $props();

  // SECTION: State
  const initialValue = () => value;
  let currentValue = $state(initialValue());
  let validity = $state<Validity>("UNKNOWN");
  let showError = $state(false);
  let errorMessage = $state("");

  let isComposing = false;

  // SECTION: Derived State
  let displayError = $derived(showError ? errorMessage : "");

  // SECTION: Validators
  const requiredValidator = new RequiredValidator();

  // SECTION: Initialization
  validateRequired();

  // SECTION: Validation

  // FUNCTION: Validate Required
  function validateRequired(): void {
    const message = required ? requiredValidator.validate(currentValue) : undefined;

    if (message !== undefined) {
      validity = "INVALID";
      errorMessage = message;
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

    for (const validator of validators) {
      const message = validator.validate(currentValue);

      if (message !== undefined) {
        validity = "INVALID";
        errorMessage = message;
        return;
      }
    }

    validity = "VALID";
  }

  // SECTION: Event Handlers

  // FUNCTION: Handle Key Down
  function handleKeyDown(event: KeyboardEvent): void {
    if (event.key === "Enter" && !isComposing && !event.isComposing) {
      event.preventDefault();
    }
  }

  // FUNCTION: Handle Composition Start
  function handleCompositionStart(): void {
    isComposing = true;
  }

  // FUNCTION: Handle Composition End
  function handleCompositionEnd(event: CompositionEvent): void {
    isComposing = false;
    handleInput(event);
  }

  // FUNCTION: Handle Input
  function handleInput(event: Event): void {
    if (isComposing) {
      return;
    }

    const textarea = event.currentTarget as HTMLTextAreaElement;
    const normalizedValue = textarea.value.replace(/[\r\n]/g, "");

    if (textarea.value !== normalizedValue) {
      textarea.value = normalizedValue;
    }

    currentValue = normalizedValue;
    validateRequired();
  }

  // SECTION: Public Methods

  // FUNCTION: Get Value
  export function getValue(): string {
    return currentValue;
  }

  // FUNCTION: Get Validity
  export function getValidity(): Validity {
    return validity;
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
    <textarea
      class="text-edit"
      class:invalid={displayError !== ""}
      rows={lines}
      value={currentValue}
      onkeydown={handleKeyDown}
      oncompositionstart={handleCompositionStart}
      oncompositionend={handleCompositionEnd}
      oninput={handleInput}
      onfocusout={validate}></textarea>
  {:else if variant === "cell-reference"}
    <AriadneOverflowText text={currentValue} />
  {/if}
</AriadneField>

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
    display: block;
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

    resize: none;
    overflow-y: auto;
    overflow-x: hidden;
    overflow-wrap: anywhere;
  }

  .text-edit:focus {
    outline-color: var(--color-accent);
  }

  .text-edit.invalid,
  .text-edit.invalid:focus {
    outline: 2px solid #c62828;
    outline-offset: -2px;
  }
</style>
