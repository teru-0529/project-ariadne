<!-- BLOCK: Script -->
<script lang="ts">
  import { Application } from "@wailsio/runtime";
  import { onMount } from "svelte";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import { handleError } from "../../lib/frontendError";
  import type { InitializationResult } from "./InitializationBindings";
  import * as bindings from "./InitializationBindings";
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
      const result = await bindings.initializeWorkspace();
      await handleInitializationResult(result);
    } catch (error) {
      await handleInitializationError(error);
    }
  }

  // FUNCTION: Create workspace
  async function createWorkspace(path: string): Promise<void> {
    try {
      const result = await bindings.createWorkspace(path);
      await handleInitializationResult(result);
    } catch (error) {
      await handleInitializationError(error);
    }
  }

  // FUNCTION: Open workspace
  async function openWorkspace(path: string): Promise<void> {
    try {
      const result = await bindings.openWorkspace(path);
      await handleInitializationResult(result);
    } catch (error) {
      await handleInitializationError(error);
    }
  }

  // FUNCTION: Handle initialization result
  async function handleInitializationResult(result: InitializationResult): Promise<void> {
    switch (result.status) {
      case "Ready":
        await bindings.refreshAriadneStatus();
        initializationStatus = "Ready";
        onReady();
        return;

      case "SetupRequired":
        initializationMessage = result.message;
        setupEnabled = true;
        initializationStatus = "Configuring";
        return;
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
