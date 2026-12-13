<!-- BLOCK: Script -->
<script lang="ts">
  import type { LucideIcon } from "@lucide/svelte";
  import type { Snippet } from "svelte";

  import AriadneButton from "./AriadneButton.svelte";

  // SECTION: Props
  interface Props {
    message: string;
    icon: LucideIcon;
    action: Snippet;
  }

  let { message, icon: Icon, action }: Props = $props();

  // SECTION: State
  const id = $props.id();
  let dialog: HTMLDialogElement;

  // SECTION: Public Methods

  // FUNCTION: Open
  export function open(): void {
    dialog.showModal();
  }

  // FUNCTION: Close
  export function close(): void {
    dialog.close();
  }

  // SECTION: Events

  // FUNCTION: Handle key down
  function handleKeyDown(event: KeyboardEvent): void {
    if (event.key !== "Tab") return;

    const buttons = Array.from(dialog.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"));

    if (buttons.length === 0) return;

    const first = buttons[0];
    const last = buttons[buttons.length - 1];

    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }
</script>

<!-- BLOCK: Markup -->
<dialog
  bind:this={dialog}
  closedby="closerequest"
  aria-labelledby={`${id}-title`}
  aria-describedby={`${id}-message`}
  onkeydown={handleKeyDown}
>
  <!-- SECTION: Header -->
  <header class="modal-header">
    <h2 id={`${id}-title`}>Confirmation</h2>
  </header>

  <!-- SECTION: Content -->
  <div class="modal-content">
    <Icon size={24} />
    <p id={`${id}-message`}>{message}</p>
  </div>

  <!-- SECTION: Footer -->
  <footer class="modal-footer">
    <AriadneButton label="キャンセル" variant="secondary" onclick={close} />
    {@render action()}
  </footer>
</dialog>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Dialog Layout */
  dialog {
    width: 420px;

    margin: auto;
    padding: var(--spacing-12);

    color: var(--color-text);
    background: var(--color-background);
    border: 1px solid var(--color-border);
    border-radius: 8px;
  }

  dialog:focus {
    outline: none;
  }

  dialog::backdrop {
    background: rgb(0 0 0 / 35%);
  }

  /* SECTION: Header */
  .modal-header {
    padding-bottom: var(--spacing-8);

    border-bottom: 1px solid var(--color-border);
  }

  .modal-header h2 {
    margin: 0;

    font-size: var(--font-size-16);
    font-weight: var(--font-weight-semibold);
  }

  /* SECTION: Content */
  .modal-content {
    display: grid;
    grid-template-columns: 24px 1fr;
    align-items: start;

    gap: var(--spacing-12);

    padding: var(--spacing-12) 0;

    color: var(--color-warning);
  }

  .modal-content p {
    margin: 0;

    color: var(--color-text);

    font-size: var(--font-size-10);

    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  /* SECTION: Footer */
  .modal-footer {
    display: flex;
    justify-content: flex-end;

    gap: var(--spacing-8);

    padding-top: var(--spacing-12);

    border-top: 1px solid var(--color-border);
  }
</style>
