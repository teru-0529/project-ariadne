<!-- BLOCK: Script -->
<script lang="ts">
  import RefreshCw from "@lucide/svelte/icons/refresh-cw";
  import RotateCcw from "@lucide/svelte/icons/rotate-ccw";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneConfirmationModal from "../../component/common/AriadneConfirmationModal.svelte";

  // SECTION: Props
  type Props = {
    workspacePath: string;
    onReloadAriadne: () => void;
    onResetAriadne: () => void;
  };

  let { workspacePath, onReloadAriadne, onResetAriadne }: Props = $props();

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
    ARIADNEの設計データを再読み込みします。<br />
    外部で変更された設計データを反映します。
  </p>
  <AriadneButton label="設計データの再読み込み" variant="secondary" icon={RefreshCw} onclick={onReloadAriadne} />
</div>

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

  .config-action + .config-action {
    margin-top: var(--spacing-16);
  }
</style>
