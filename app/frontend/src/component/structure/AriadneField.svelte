<!-- BLOCK: Module Script -->
<script lang="ts" module>
  // SECTION: Types
  // FUTURE: Add cell-edit variant.
  export type FieldVariant = "reference" | "edit" | "cell-reference";
</script>

<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  // SECTION: Props
  interface Props {
    variant: FieldVariant;
    label?: string;
    children: Snippet;
    errorMessage?: string;
    required?: boolean;
    reserveErrorSpace?: boolean;
  }

  let {
    variant,
    label = "",
    children,
    errorMessage = "",
    required = false,
    reserveErrorSpace = false,
  }: Props = $props();
</script>

<!-- BLOCK: Markup -->
{#if variant === "cell-reference"}
  {@render children()}
{:else}
  <div class="field" class:reference={variant === "reference"} class:edit={variant === "edit"}>
    <!-- SECTION: Label -->
    <div class="field-label">
      {label}
      {#if variant === "edit" && required}
        <span class="required">必須</span>
      {/if}
    </div>

    <!-- SECTION: Value -->
    <div class="field-value">
      {@render children()}
    </div>

    <!-- SECTION: Error -->
    {#if variant === "edit" || reserveErrorSpace}
      <div class="field-error">
        {#if variant === "edit"}
          {errorMessage}
        {/if}
      </div>
    {/if}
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
    gap: 6px;

    color: var(--color-text-muted);

    font-size: var(--font-size-10);
    margin-bottom: 1px;
  }

  .required {
    padding: 2px 5px;
    border-radius: 3px;
    background: #e5f1ea;
    color: #48765d;
    font-size: 9px;
    font-weight: 600;
    line-height: 1.2;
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

  .edit .field-value {
    padding: 0;
  }

  /* SECTION: Error */
  .field-error {
    height: 14px;
    padding-left: 7px;
    margin-top: -1px;
    font-size: 10px;
    line-height: 14px;
    color: #c62828;
  }
</style>
