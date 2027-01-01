<!-- BLOCK: Script -->
<script lang="ts">
  import FolderSync from "@lucide/svelte/icons/folder-sync";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneConfirmationModal from "../../component/common/AriadneConfirmationModal.svelte";
  import TextField from "../../component/field/TextField.svelte";

  // SECTION: Props
  type Props = {
    workspacePath: string;
    onResetWorkspace: () => void;
  };

  let { workspacePath, onResetWorkspace }: Props = $props();

  // SECTION: Workspace Reset
  const workspaceResetMessage =
    "Workspaceの設定を解除しますか？\nアプリケーションを再起動します。\nARIADNEの設計データは削除されません。";
  let workspaceResetModal: AriadneConfirmationModal;

  // FUNCTION: Confirm Reset Workspace
  async function confirmResetWorkspace(): Promise<void> {
    workspaceResetModal.close();
    await onResetWorkspace();
  }
</script>

<!-- BLOCK: Markup -->
<TextField variant="reference" label="Workspace Path" value={workspacePath} />

<div class="config-action">
  <p>
    Workspaceの設定を解除し、アプリケーションを再起動します。<br />
    ARIADNEの設計データは削除されません。
  </p>
  <AriadneButton
    label="Workspaceの設定解除"
    variant="secondary"
    icon={FolderSync}
    onclick={() => workspaceResetModal.open()}
  />
</div>

<AriadneConfirmationModal bind:this={workspaceResetModal} icon={TriangleAlert} message={workspaceResetMessage}>
  {#snippet action()}
    <AriadneButton label="設定解除" variant="secondary" onclick={confirmResetWorkspace} />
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
