<!-- BLOCK: Script -->
<script lang="ts">
  import RotateCcw from "@lucide/svelte/icons/rotate-ccw";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneConfirmationModal from "../../component/common/AriadneConfirmationModal.svelte";

  // SECTION: Props
  type Props = {
    workspacePath: string;
    onResetAriadne: () => void;
  };

  let { workspacePath, onResetAriadne }: Props = $props();

  // SECTION: Ariadne Reset
  let ariadneResetModal: AriadneConfirmationModal;

  // FUNCTION: Confirm Reset Ariadne
  async function confirmResetAriadne(): Promise<void> {
    ariadneResetModal.close();
    await onResetAriadne();
  }
</script>

<!-- BLOCK: Markup -->
<div class="config-action">
  <p>
    ARIADNEの設計データを初期化します。<br />
    現在の設計データは失われます。
  </p>
  <AriadneButton
    label="設計データの初期化"
    variant="danger"
    icon={RotateCcw}
    onclick={() => ariadneResetModal.open()}
  />
</div>

<AriadneConfirmationModal
  bind:this={ariadneResetModal}
  icon={TriangleAlert}
  message={`設計データを初期化しますか？\n現在の設計データは失われます。\n\n${workspacePath}\\ariadne.yaml`}
>
  {#snippet action()}
    <AriadneButton label="初期化" variant="danger" onclick={confirmResetAriadne} />
  {/snippet}
</AriadneConfirmationModal>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Config Action */
  .config-action {
    display: flex;
    align-items: center;
    justify-content: space-between;

    gap: var(--spacing-16);
  }

  .config-action p {
    margin: 0;

    color: var(--color-text-muted);

    font-size: var(--font-size-10);
  }
</style>
