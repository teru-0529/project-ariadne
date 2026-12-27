<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  import AriadneButton from "./AriadneButton.svelte";

  // SECTION: Props
  type Props = {
    contents: Snippet;
    action: Snippet;
  };

  let { contents, action }: Props = $props();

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
</script>

<!-- BLOCK: Markup -->
<dialog bind:this={dialog} closedby="closerequest" aria-labelledby={`${id}-title`}>
  <!-- SECTION: Header -->
  <header class="modal-header">
    <h2 id={`${id}-title`}>Registration</h2>
  </header>

  <!-- SECTION: Content -->
  <div class="modal-content">
    {@render contents()}
  </div>

  <!-- SECTION: Footer -->
  <footer class="modal-footer">
    <!-- NOTE: Prevent focusout validation before closing the modal. -->
    <AriadneButton
      label="キャンセル"
      variant="secondary"
      onmousedown={(event) => event.preventDefault()}
      onclick={close}
    />
    {@render action()}
  </footer>
</dialog>

<!-- BLOCK: Style -->
<style>
  dialog {
    width: 420px;

    margin: auto;
    padding: var(--spacing-12);

    color: var(--color-text);
    background: var(--color-surface);

    border: 1px solid var(--color-border);
    border-radius: 8px;
  }

  dialog::backdrop {
    background: rgb(0 0 0 / 35%);
  }

  .modal-header {
    padding-bottom: var(--spacing-8);

    border-bottom: 1px solid var(--color-border);
  }

  .modal-header h2 {
    margin: 0;

    font-size: var(--font-size-16);
    font-weight: var(--font-weight-semibold);
  }

  .modal-content {
    padding: var(--spacing-12) 0;
  }

  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: var(--spacing-8);

    padding-top: var(--spacing-12);

    border-top: 1px solid var(--color-border);
  }
</style>
