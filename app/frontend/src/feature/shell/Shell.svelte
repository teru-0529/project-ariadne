<!-- BLOCK: Script -->
<script lang="ts">
  import { Application } from "@wailsio/runtime";
  import { onMount } from "svelte";

  import {
    CreateWorkspace,
    GetApplicationInfo,
    InitializeWorkspace,
    OpenWorkspace,
  } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";
  import {
    type ApplicationInfo,
    type WorkspaceInitializationResult,
    WorkspaceInitializationStatus,
  } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneShell from "../../component/structure/AriadneShell.svelte";
  import { handleError } from "../../lib/frontendError";
  import * as logging from "../../lib/logging";
  import { Version } from "../../lib/model/version";
  import { requireValue } from "../../lib/requireValue";
  import ConfigManagement from "../config/ConfigManagement.svelte";
  import WorkspaceInitializationModal from "./WorkspaceInitializationModal.svelte";

  // SECTION: Shell
  let ariadneShell: AriadneShell;

  // SECTION: Feature
  const navigationItems = [
    { id: "ELEMENTS", label: "Elements" },
    { id: "DB", label: "DB" },
    { id: "API", label: "API" },
    { id: "CONFIG", label: "Config" },
  ] as const;

  type Feature = "WELCOME" | (typeof navigationItems)[number]["id"];

  let currentFeature: Feature = $state("WELCOME");
  let configManagement = $state<ConfigManagement | undefined>(undefined);

  // SECTION: Application Information
  let applicationInfo: ApplicationInfo | null = $state(null);

  let isDev = $derived.by(() => {
    return applicationInfo?.Environment === "Dev";
  });

  let version = $derived.by(() => {
    if (applicationInfo === null) {
      return null;
    }
    return new Version(applicationInfo.AppVersion, applicationInfo.ReleaseDate, applicationInfo.SchemaVersion);
  });

  let copyright = $derived.by(() => {
    const startYear = "2026";
    const releaseYear = applicationInfo?.ReleaseDate.slice(0, 4) ?? startYear;
    const years = releaseYear === startYear ? startYear : `${startYear}-${releaseYear}`;
    return `© ${years} PROJECT ARIADNE`;
  });

  // SECTION: Initialization

  type InitializationStatus = "Starting" | "Configuring" | "Ready";

  let initializationStatus: InitializationStatus = $state("Starting");
  let initializationMessage = $state("");
  let setupEnabled = $state(false);

  // SECTION: Lifecycle

  onMount(() => {
    void initializeApplication();
  });

  // FUNCTION: Initialize application
  async function initializeApplication(): Promise<void> {
    try {
      await loadApplicationInfo();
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

  // FUNCTION: Exit application
  async function exitApplication(): Promise<void> {
    await Application.Quit();
  }

  // FUNCTION: Load application information
  async function loadApplicationInfo(): Promise<void> {
    try {
      applicationInfo = await GetApplicationInfo();
    } catch (error) {
      if (error instanceof Error) {
        await logging.warn(error.message);
      } else {
        await logging.warn("Unexpected non-Error value received.");
      }

      applicationInfo = null;
    }
  }

  // SECTION: Notification

  // FUNCTION: Notify error
  function notifyError(message: string): void {
    ariadneShell.notifyError(message);
  }

  // FUNCTION: Notify success
  // FUTURE: Enable when success notifications are required.
  // function notifySuccess(message: string): void {
  //   ariadneShell.notifySuccess(message);
  // }

  // SECTION: Events

  // FUNCTION: Select feature
  function selectFeature(id: string): void {
    const item = navigationItems.find((item) => item.id === id);

    if (item !== undefined) {
      currentFeature = item.id;
    }
  }

  // FUNCTION: Handle key down
  function handleKeyDown(event: KeyboardEvent): void {
    if (event.key !== "F6") return;

    if (configManagement === undefined) return;

    event.preventDefault();
    configManagement.focusSection(event.shiftKey);
  }
</script>

<!-- BLOCK: Markup -->
<svelte:window onkeydown={handleKeyDown} />
<AriadneShell
  bind:this={ariadneShell}
  {version}
  {copyright}
  {isDev}
  showPrimaryNavigation={initializationStatus === "Ready"}
  versionPopupEnabled={initializationStatus === "Ready"}
  {navigationItems}
  {currentFeature}
  onFeatureSelect={selectFeature}
>
  {#if initializationStatus !== "Ready"}
    <!-- SECTION: Initializing -->
  {:else if currentFeature === "WELCOME"}
    <!-- SECTION: Welcome -->
    <AriadneWelcome />
  {:else if currentFeature === "CONFIG"}
    <!-- SECTION: Config -->
    <ConfigManagement bind:this={configManagement} onError={notifyError} />
  {:else}
    <!-- SECTION: Feature Content -->
    <!-- FUTURE: Render the selected feature content when each feature is implemented. -->
    {currentFeature}
  {/if}
</AriadneShell>

<!-- SECTION: Workspace Initialization Modal -->
{#if initializationStatus === "Configuring"}
  <WorkspaceInitializationModal
    message={initializationMessage}
    {setupEnabled}
    onCreate={createWorkspace}
    onOpen={openWorkspace}
    onExit={exitApplication}
    onError={handleInitializationError}
  />
{/if}
