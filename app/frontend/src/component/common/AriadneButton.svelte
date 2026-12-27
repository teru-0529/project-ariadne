<!-- BLOCK: Script -->
<script lang="ts">
  import type { LucideIcon } from "@lucide/svelte";

  // SECTION: Props
  interface Props {
    label: string;
    variant?: "primary" | "secondary" | "danger";
    icon?: LucideIcon;
    iconPosition?: "left" | "top";
    disabled?: boolean;
    autofocus?: boolean;
    type?: "button" | "submit";
    onclick?: () => void;
    onmousedown?: (event: MouseEvent) => void;
  }

  let {
    label,
    variant = "primary",
    icon: Icon,
    iconPosition = "left",
    disabled = false,
    autofocus = false,
    type = "button",
    onclick,
    onmousedown,
  }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<!-- NOTE: Allow explicit initial focus for modal dialogs. -->
<!-- svelte-ignore a11y_autofocus --><button
  {type}
  {disabled}
  {autofocus}
  class:primary={variant === "primary"}
  class:secondary={variant === "secondary"}
  class:danger={variant === "danger"}
  class:vertical={Icon !== undefined && iconPosition === "top"}
  {onclick}
  {onmousedown}
>
  {#if Icon}
    <Icon size={iconPosition === "top" ? 24 : 16} />
  {/if}
  <span>{label}</span>
</button>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Button Layout */
  button {
    display: inline-flex;
    align-items: center;
    justify-content: center;

    gap: var(--spacing-4);

    min-height: 28px;

    padding: 0 var(--spacing-12);

    border: 1px solid transparent;
    border-radius: 4px;

    font-size: var(--font-size-11);
    font-weight: var(--font-weight-normal);
    white-space: nowrap;

    cursor: pointer;
  }

  /* SECTION: Vertical Layout */
  button.vertical {
    flex-direction: column;

    gap: var(--spacing-4);

    min-height: 64px;

    padding: var(--spacing-4) var(--spacing-16);
  }

  /* SECTION: Primary Variant */
  button.primary {
    color: var(--color-background);
    background: var(--color-accent);
  }

  button.primary:hover:not(:disabled) {
    background: var(--color-accent-hover);
  }

  /* SECTION: Secondary Variant */
  button.secondary {
    color: var(--color-text);
    background: var(--color-background);
    border-color: var(--color-border);
  }

  button.secondary:hover:not(:disabled) {
    background: var(--color-accent-light);
    border-color: var(--color-accent);
  }

  /* SECTION: Danger Variant */
  button.danger {
    color: var(--color-error);
    background: var(--color-background);
    border-color: var(--color-error);
  }

  button.danger:hover:not(:disabled) {
    background: var(--color-error-light);
  }

  /* SECTION: Focus State */
  button:focus-visible {
    outline: 2px solid var(--color-accent);
    outline-offset: 1px;
  }

  /* SECTION: Disabled State */
  button:disabled {
    color: var(--color-disabled-text);
    background: var(--color-disabled-background);
    border-color: transparent;

    cursor: not-allowed;
  }
</style>
