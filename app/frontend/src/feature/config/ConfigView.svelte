<!-- BLOCK: Script -->
<script lang="ts">
  import CircleAlert from "@lucide/svelte/icons/circle-alert";
  import FolderSync from "@lucide/svelte/icons/folder-sync";
  import RotateCcw from "@lucide/svelte/icons/rotate-ccw";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneConfirmationModal from "../../component/common/AriadneConfirmationModal.svelte";
  import AriadneManualIcon from "../../component/common/AriadneManualIcon.svelte";
  import TextField from "../../component/field/TextField.svelte";
  import AriadneView from "../../component/structure/AriadneView.svelte";
  import { AriadneContext } from "../../lib/model/ariadneContext";

  // SECTION: Props
  interface Props {
    ariadneContext: AriadneContext;
    onResetAriadne: () => Promise<void>;
    onResetWorkspace: () => Promise<void>;
  }

  let { ariadneContext, onResetAriadne, onResetWorkspace }: Props = $props();

  // SECTION: Section Navigation
  let sectionContainer: HTMLDivElement;

  // FUNCTION: Focus Section
  function focusSection(backward: boolean): void {
    const sections = Array.from(sectionContainer.querySelectorAll<HTMLElement>(".config-section"));

    if (sections.length === 0) return;

    const currentIndex = sections.findIndex((section) => section.contains(document.activeElement));

    const nextIndex =
      currentIndex === -1
        ? backward
          ? sections.length - 1
          : 0
        : (currentIndex + (backward ? -1 : 1) + sections.length) % sections.length;

    sections[nextIndex].querySelector<HTMLElement>("h3")?.focus();
  }

  // FUNCTION: Handle key down
  function handleKeyDown(event: KeyboardEvent): void {
    if (event.key !== "F6") return;

    event.preventDefault();
    focusSection(event.shiftKey);
  }

  // SECTION: Workspace Reset
  const workspaceResetMessage =
    "Workspaceの設定を解除しますか？\nアプリケーションを再起動します。\nARIADNEの設計データは削除されません。";
  let workspaceResetModal: AriadneConfirmationModal;

  // FUNCTION: Confirm Reset Workspace
  async function confirmResetWorkspace(): Promise<void> {
    workspaceResetModal.close();
    await onResetWorkspace();
  }

  // SECTION: Ariadne Reset
  let ariadneResetModal: AriadneConfirmationModal;

  // FUNCTION: Confirm Reset Ariadne
  async function confirmResetAriadne(): Promise<void> {
    ariadneResetModal.close();
    await onResetAriadne();
  }
</script>

<!-- BLOCK: Markup -->
<svelte:window onkeydown={handleKeyDown} />
<AriadneView>
  <div bind:this={sectionContainer}>
    <!-- SECTION: Workspace -->
    <section class="config-section">
      <h3 tabindex="-1">
        Workspace
        <AriadneManualIcon pageId="workspace" />
      </h3>

      <TextField variant="reference" label="Workspace Path" value={ariadneContext.workspacePath} />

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
    </section>

    <!-- SECTION: Git -->
    <section class="config-section">
      <h3 tabindex="-1">
        Git
        <AriadneManualIcon pageId="git" />
      </h3>

      {#if ariadneContext.ariadneStatus === "Managed"}
        {@const repositoryInfo = ariadneContext.getRepositoryInfo()}

        <TextField variant="reference" label="Repository" value={repositoryInfo.repositoryPath} />

        <div class="git-details">
          <TextField
            variant="reference"
            label="Reference"
            value={repositoryInfo.getReference()}
            unavailable={!repositoryInfo.hasReference()}
          />
          <TextField
            variant="reference"
            label="Status"
            value={repositoryInfo.getChangeStatus()}
            unavailable={!repositoryInfo.hasChangeStatus()}
          />
        </div>
      {:else if ariadneContext.ariadneStatus === "Unmanaged"}
        <p>設計データはGitで管理されていません。</p>
      {:else if ariadneContext.ariadneStatus === "Unknown"}
        <p class="git-message">
          <CircleAlert size="1em" />
          Git管理情報の取得に失敗しました。
        </p>
      {/if}
    </section>

    <!-- SECTION: Design Data -->
    <section class="config-section">
      <h3 tabindex="-1">
        Design Data
        <AriadneManualIcon pageId="design-data" />
      </h3>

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
        message={`設計データを初期化しますか？\n現在の設計データは失われます。\n\n${ariadneContext.workspacePath}\\ariadne.yaml`}
      >
        {#snippet action()}
          <AriadneButton label="初期化" variant="danger" onclick={confirmResetAriadne} />
        {/snippet}
      </AriadneConfirmationModal>
    </section>
  </div>
</AriadneView>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Config Section */
  .config-section {
    display: flex;
    flex-direction: column;

    width: 850px;
    gap: var(--spacing-8);
  }

  .config-section h3 {
    margin: 0;

    color: var(--color-text);

    border-bottom: 1px solid var(--color-border);

    font-size: var(--font-size-16);
    font-weight: var(--font-weight-semibold);

    display: flex;
    align-items: center;
    gap: var(--spacing-8);
  }

  .config-section h3:focus {
    outline: none;
    border-bottom-color: #305cba;
    box-shadow: 0 1px 0 #305cba;
  }

  .config-section p {
    margin: 0;

    color: var(--color-text-muted);

    font-size: var(--font-size-10);
  }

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

  .config-section + .config-section {
    margin-top: var(--spacing-32);
  }

  /* SECTION: Git */
  .git-details {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));

    gap: var(--spacing-16);
  }

  .git-message {
    display: flex;
    align-items: center;

    gap: var(--spacing-4);
  }
</style>
