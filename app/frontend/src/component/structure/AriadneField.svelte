<!-- BLOCK: Module Script -->
<script lang="ts" module>
  // SECTION: Types
  // FUTURE: Add edit, cell-reference, and cell-edit variants.
  export type FieldVariant = "reference";
</script>

<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  // SECTION: Props
  interface Props {
    variant: FieldVariant;
    label: string;
    width: number;
    children: Snippet;
  }

  let { variant, label, width, children }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<div class="field" class:reference={variant === "reference"} style:width="{width}px">
  <!-- SECTION: Label -->
  <div class="field-label">
    {label}

    <!-- FUTURE: Add the required indicator. -->
  </div>

  <!-- SECTION: Value -->
  <div class="field-value">
    {@render children()}
  </div>

  <!-- SECTION: Error -->
  <!-- NOTE: Reserve space to maintain the same height in reference and edit modes. -->
  <div class="field-error">
    <!-- FUTURE: Display the error message. -->
  </div>
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Field Layout */
  .field {
    display: flex;
    flex-direction: column;

    flex-shrink: 0;
    box-sizing: border-box;
  }

  /* SECTION: Label */
  .field-label {
    display: flex;
    align-items: center;

    color: var(--color-text-muted);

    font-size: var(--font-size-10);
  }

  /* SECTION: Value */
  .field-value {
    box-sizing: border-box;

    min-width: 0;

    padding: var(--spacing-4) var(--spacing-8);
  }

  .reference .field-value {
    background: var(--color-field-reference);
    border-radius: 4px;
  }

  /* SECTION: Error */
  .field-error {
    height: 16px;

    flex-shrink: 0;
  }
</style>
