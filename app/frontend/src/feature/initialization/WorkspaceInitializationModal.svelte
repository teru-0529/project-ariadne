<!-- BLOCK: Script -->
<script lang="ts">
  import CircleAlert from "@lucide/svelte/icons/circle-alert";
  import FolderOpen from "@lucide/svelte/icons/folder-open";
  import FolderPlus from "@lucide/svelte/icons/folder-plus";
  import { Dialogs } from "@wailsio/runtime";
  import { onMount } from "svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneManualIcon from "../../component/common/AriadneManualIcon.svelte";

  // SECTION: Props
  interface Props {
    message: string;
    setupEnabled: boolean;
    onCreate: (path: string) => Promise<void>;
    onOpen: (path: string) => Promise<void>;
    onExit: () => Promise<void>;
    onError: (error: unknown) => Promise<void>;
  }

  let { message, setupEnabled, onCreate, onOpen, onExit, onError }: Props = $props();

  // SECTION: Modal
  let dialog: HTMLDialogElement;
  let isOperationEnabled = $state(true);

  onMount(() => {
    dialog.showModal();
  });

  // FUNCTION: Create workspace
  async function handleCreate(): Promise<void> {
    isOperationEnabled = false;

    try {
      const path = await selectWorkspaceDirectory();

      if (path !== "") {
        await onCreate(path);
      }
    } catch (error) {
      await onError(error);
    } finally {
      isOperationEnabled = true;
    }
  }

  // FUNCTION: Open workspace
  async function handleOpen(): Promise<void> {
    isOperationEnabled = false;

    try {
      const path = await selectWorkspaceFile();

      if (path !== "") {
        await onOpen(path);
      }
    } catch (error) {
      await onError(error);
    } finally {
      isOperationEnabled = true;
    }
  }

  // FUNCTION: Exit application
  async function handleExit(): Promise<void> {
    isOperationEnabled = false;

    try {
      await onExit();
    } catch (error) {
      await onError(error);
    } finally {
      isOperationEnabled = true;
    }
  }

  // SECTION: OS Dialog

  // FUNCTION: Open file dialog
  async function openFileDialog(
    options: Parameters<typeof Dialogs.OpenFile>[0] & {
      AllowsMultipleSelection?: false;
    },
  ): Promise<string> {
    try {
      return await Dialogs.OpenFile(options);
    } catch (error) {
      if (error instanceof Error && error.message.trimEnd().endsWith("cancelled by user")) {
        return "";
      }

      throw error;
    }
  }

  // FUNCTION: Select workspace directory
  async function selectWorkspaceDirectory(): Promise<string> {
    return openFileDialog({
      Title: "Workspaceの作成先を選択してください",
      CanChooseDirectories: true,
      CanChooseFiles: false,
      CanCreateDirectories: true,
      AllowsMultipleSelection: false,
    });
  }

  // FUNCTION: Select workspace file
  async function selectWorkspaceFile(): Promise<string> {
    return openFileDialog({
      Title: "既存Workspaceのariadne.yamlを選択してください",
      CanChooseDirectories: false,
      CanChooseFiles: true,
      CanCreateDirectories: false,
      AllowsMultipleSelection: false,
      AllowsOtherFiletypes: false,
      Filters: [
        {
          DisplayName: "Workspace File (ariadne.yaml)",
          Pattern: "ariadne.yaml",
        },
      ],
    });
  }
</script>

<!-- BLOCK: Markup -->
<dialog
  bind:this={dialog}
  closedby="none"
  aria-labelledby="workspace-initialization-title"
  aria-describedby="workspace-initialization-guidance"
>
  <!-- SECTION: Header -->
  <header class="modal-header">
    <h2 id="workspace-initialization-title">Workspace Initialization</h2>
    <AriadneManualIcon pageId="initialization" />
  </header>

  <!-- SECTION: Content -->
  <div class="modal-content">
    <p class="warning-message" title={setupEnabled ? message : ""}>
      {setupEnabled ? message : ""}
    </p>

    {#if setupEnabled}
      <p id="workspace-initialization-guidance" class="setup-guidance">
        Workspaceを新規作成するか、既存のWorkspaceを選択してください。
      </p>
    {:else}
      <div class="error-guidance">
        <CircleAlert size={24} />
        <p id="workspace-initialization-guidance">
          予期しないエラーが発生しました。<br />アプリケーションを終了し、原因を確認してください。
        </p>
      </div>
    {/if}

    <div class="workspace-actions">
      {#if setupEnabled}
        <AriadneButton
          label="新規作成"
          variant="secondary"
          icon={FolderPlus}
          iconPosition="top"
          disabled={!isOperationEnabled}
          autofocus
          onclick={handleCreate}
        />
        <AriadneButton
          label="既存Workspaceの選択"
          variant="secondary"
          icon={FolderOpen}
          iconPosition="top"
          disabled={!isOperationEnabled}
          onclick={handleOpen}
        />
      {/if}
    </div>
  </div>

  <!-- SECTION: Footer -->
  <footer class="modal-footer">
    <AriadneButton
      label="終了"
      variant="secondary"
      disabled={!isOperationEnabled}
      autofocus={!setupEnabled}
      onclick={handleExit}
    />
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
    display: flex;
    align-items: center;
    gap: var(--spacing-8);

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
    grid-template-rows: 18px 36px 64px;

    gap: var(--spacing-12);

    padding: var(--spacing-12) 0;
  }

  .modal-content p {
    margin: 0;
  }

  .setup-guidance {
    padding-left: var(--spacing-8);

    font-size: var(--font-size-10);
  }

  /* SECTION: Warning Message */
  .warning-message {
    overflow: hidden;

    color: var(--color-warning);
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  /* SECTION: Workspace Actions */
  .workspace-actions {
    display: grid;
    grid-template-columns: repeat(2, 144px);
    justify-content: center;

    gap: var(--spacing-12);
  }

  /* SECTION: Error Guidance */
  .error-guidance {
    display: grid;
    grid-template-columns: 24px 1fr;
    align-items: start;

    gap: var(--spacing-12);

    color: var(--color-error);
  }

  .error-guidance p {
    color: var(--color-text);

    font-size: var(--font-size-10);
  }

  /* SECTION: Footer */
  .modal-footer {
    display: flex;
    justify-content: flex-end;

    padding-top: var(--spacing-12);

    border-top: 1px solid var(--color-border);
  }
</style>
