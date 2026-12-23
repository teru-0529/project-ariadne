<!-- BLOCK: Module Script -->
<script lang="ts" module>
  // SECTION: Types
  // FUTURE: Add edit and cell-edit variants.
  export type FieldVariant = "reference" | "cell-reference";
</script>

<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  // SECTION: Props
  interface Props {
    variant: FieldVariant;
    label?: string;
    children: Snippet;
  }

  let { variant, label = "", children }: Props = $props();
</script>

<!-- BLOCK: Markup -->
{#if variant === "cell-reference"}
  {@render children()}
{:else}
  <div class="field" class:reference={variant === "reference"}>
    <!-- SECTION: Label -->
    <div class="field-label">
      {label}

      <!-- FUTURE: Add the required indicator. -->
    </div>

    <!-- SECTION: Value -->
    <div class="field-value">
      {@render children()}
    </div>
  </div>
{/if}

<!-- BLOCK: Style -->
<style>
  /* SECTION: Field Layout */
  .field {
    display: flex;
    flex-direction: column;

    flex-shrink: 0;
    box-sizing: border-box;

    width: 100%;
    min-width: 0;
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
</style>
