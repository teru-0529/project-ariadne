<!-- BLOCK: Script -->
<script lang="ts">
  import type { FieldVariant } from "../structure/AriadneField.svelte";
  import AriadneField from "../structure/AriadneField.svelte";

  // SECTION: Props
  interface Props {
    variant: FieldVariant;
    label: string;
    value: string;
    width: number;
    lines?: number;
  }

  let { variant, label, value, width, lines = 1 }: Props = $props();

  // FUTURE: Add input handling and validation.
</script>

<!-- BLOCK: Markup -->
<AriadneField {variant} {label} {width}>
  {#if variant === "reference"}
    <div class="text-value" style:--lines={lines}>
      {value}
    </div>
  {/if}
</AriadneField>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Reference Value */
  .text-value {
    color: var(--color-text);

    font-size: var(--font-size-12);
    line-height: 1.5;
    height: calc(var(--lines) * 1.5em);

    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: var(--lines);
    line-clamp: var(--lines);

    overflow: hidden;
    overflow-wrap: anywhere;
  }
</style>
