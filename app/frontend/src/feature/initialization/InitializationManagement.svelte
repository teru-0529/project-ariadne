<!-- BLOCK: Script -->
<script lang="ts">
  import { Application } from "@wailsio/runtime";
  import { onMount } from "svelte";

  import {
    CreateWorkspace,
    InitializeWorkspace,
    OpenWorkspace,
  } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";
  import {
    type WorkspaceInitializationResult,
    WorkspaceInitializationStatus,
  } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import { handleError } from "../../lib/frontendError";
  import { requireValue } from "../../lib/requireValue";
  import WorkspaceInitializationModal from "./WorkspaceInitializationModal.svelte";

  // SECTION: Props
  interface Props {
    onReady: () => void;
  }

  let { onReady }: Props = $props();

  // SECTION: Initialization

  // TYPE:
  type InitializationStatus = "Starting" | "Configuring" | "Ready";

  let initializationStatus: InitializationStatus = $state("Starting");
  let initializationMessage = $state("");
  let setupEnabled = $state(false);

  onMount(() => {
    void initializeApplication();
  });

  // FUNCTION: Initialize application
  async function initializeApplication(): Promise<void> {
    try {
      const result = requireValue(await InitializeWorkspace());
      handleInitializationResult(result);
    } catch (error) {
      await handleInitializationError(error);
    }
  }

  // FUNCTION: Create workspace
  async function createWorkspace(path: string): Promise<void> {
    try {
      const result = requireValue(await CreateWorkspace(path));
      handleInitializationResult(result);
    } catch (error) {
      await handleInitializationError(error);
    }
  }

  // FUNCTION: Open workspace
  async function openWorkspace(path: string): Promise<void> {
    try {
      const result = requireValue(await OpenWorkspace(path));
      handleInitializationResult(result);
    } catch (error) {
      await handleInitializationError(error);
    }
  }

  // FUNCTION: Handle initialization result
  function handleInitializationResult(result: WorkspaceInitializationResult): void {
    switch (result.Status) {
      case WorkspaceInitializationStatus.Ready:
        initializationStatus = "Ready";
        onReady();
        return;

      case WorkspaceInitializationStatus.SetupRequired:
        initializationMessage = result.Message;
        setupEnabled = true;
        initializationStatus = "Configuring";
        return;

      default:
        throw new Error("Invalid workspace initialization status.");
    }
  }

  // FUNCTION: Handle initialization error
  async function handleInitializationError(error: unknown): Promise<void> {
    await handleError(error);

    initializationMessage = "";
    setupEnabled = false;
    initializationStatus = "Configuring";
  }

  // SECTION: Application Exit

  // FUNCTION: Exit application
  async function exitApplication(): Promise<void> {
    await Application.Quit();
  }
</script>

<!-- BLOCK: Markup -->
{#if initializationStatus === "Configuring"}
  <WorkspaceInitializationModal
    message={initializationMessage}
    {setupEnabled}
    onCreate={createWorkspace}
    onOpen={openWorkspace}
    onExit={exitApplication}
    onError={handleInitializationError}
  />
{:else if initializationStatus === "Ready"}
  <AriadneWelcome />
{/if}
