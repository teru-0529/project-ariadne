<!-- BLOCK: Script -->
<script lang="ts" module>
  // SECTION: Types
  export type ToastType = "error" | "success";
</script>

<script lang="ts">
  import { onMount } from "svelte";

  // SECTION: Props
  interface Props {
    type: ToastType;
    message: string;
    onDismiss: () => void;
  }

  let { type, message, onDismiss }: Props = $props();

  // SECTION: Lifecycle
  onMount(() => {
    if (type === "success") {
      const timer = setTimeout(() => {
        onDismiss();
      }, 3000);

      return () => {
        clearTimeout(timer);
      };
    }
  });

  // SECTION: Events

  // FUNCTION: Handle window pointer down
  function handleWindowPointerDown(event: PointerEvent): void {
    const target = event.target;

    if (target instanceof Element && target.closest(".toast")) {
      return;
    }

    onDismiss();
  }
</script>

<!-- BLOCK: Markup -->
<div class="toast" class:error={type === "error"} class:success={type === "success"} role="alert">
  <span>{message}</span>
</div>

<svelte:window onpointerdown={handleWindowPointerDown} />

<!-- BLOCK: Style -->
<style>
  /* SECTION: Toast Layout */
  .toast {
    position: fixed;
    top: 38px;
    right: 24px;
    z-index: 1000;

    box-sizing: border-box;
    width: 210px;
    max-width: calc(100vw - 48px);
    padding: var(--spacing-8);

    font-size: var(--font-size-10);
    overflow-wrap: anywhere;
    line-height: 1.5;

    border: 1px solid;
    border-radius: 4px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.25);
  }

  /* SECTION: Notification Types */
  .error {
    background: #b42318;
    color: #ffffff;
    border-color: #912018;
  }

  .success {
    background: #315fc0;
    color: #ffffff;
    border-color: #244b9c;
  }
</style>
