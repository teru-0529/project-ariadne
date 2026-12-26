<!-- BLOCK: Script -->
<script lang="ts">
  import type { LucideIcon } from "@lucide/svelte";

  // SECTION: Props
  interface Props {
    label: string;
    icon: LucideIcon;
    variant?: "primary" | "secondary" | "danger";
    disabled?: boolean;
    onclick?: () => void;
  }

  let { label, icon: Icon, variant = "primary", disabled = false, onclick }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<button
  type="button"
  aria-label={label}
  {disabled}
  class:primary={variant === "primary"}
  class:secondary={variant === "secondary"}
  class:danger={variant === "danger"}
  {onclick}
>
  <Icon size={14} />
</button>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Button Layout */
  button {
    display: inline-flex;
    align-items: center;
    justify-content: center;

    width: 24px;
    height: 24px;

    padding: 0;

    background: var(--color-background);
    border: 1px solid transparent;
    border-radius: 4px;

    cursor: pointer;
  }

  /* SECTION: Primary Variant */
  button.primary {
    color: var(--color-accent);
    border-color: var(--color-accent);
  }

  button.primary:hover:not(:disabled) {
    background: var(--color-accent-light);
  }

  /* SECTION: Secondary Variant */
  button.secondary {
    color: var(--color-text);
    border-color: var(--color-border);
  }

  button.secondary:hover:not(:disabled) {
    background: var(--color-accent-light);
    border-color: var(--color-accent);
  }

  /* SECTION: Danger Variant */
  button.danger {
    color: var(--color-error);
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
