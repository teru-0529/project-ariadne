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
  }

  let { variant, label = "", value, lines = 1, unavailable = false }: Props = $props();

  // FUTURE: Add input handling and validation.
</script>

<!-- BLOCK: Markup -->
<AriadneField {variant} {label}>
  {#if variant === "reference"}
    <div class="text-reference">
      {#if unavailable}
        <CircleAlert size="1em" />
      {/if}
      <div class="text-value" style:--lines={lines}>
        {value}
      </div>
    </div>
  {:else if variant === "cell-reference"}
    <AriadneOverflowText text={value} />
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
</style>
