<!-- BLOCK: Script -->
<script lang="ts">
  import CircleAlert from "@lucide/svelte/icons/circle-alert";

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

  // SECTION: Public Methods
  // FUNCTION: Get Value
  export function getValue(): string {
    return currentValue;
  }
</script>

<!-- BLOCK: Markup -->
<AriadneField {variant} {label} {required} {reserveErrorSpace}>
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
    <input class="text-edit" type="text" bind:value={currentValue} />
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
</style>
