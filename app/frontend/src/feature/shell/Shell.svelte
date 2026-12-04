<!-- BLOCK: Script -->
<script lang="ts">
  import { Application } from "@wailsio/runtime";
  import { onMount } from "svelte";

  import {
    GetApplicationInfo,
    InitializeWorkspace,
    InitializeWorkspaceWithSetup,
  } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";
  import {
    type ApplicationInfo,
    WorkspaceInitializationStatus,
    WorkspaceSetupMode,
  } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneShell from "../../component/structure/AriadneShell.svelte";
  import { Version } from "../../lib/model/version";
  import { requireValue } from "../../lib/requireValue";
  import ConfigManagement from "../config/ConfigManagement.svelte";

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

  // SECTION: Lifecycle
  let isInitialized = $state(false);

  onMount(() => {
    void initializeApplication();
  });

  // FUNCTION: Initialize application
  async function initializeApplication(): Promise<void> {
    try {
      await loadApplicationInfo();
      await initializeWorkspace();

      isInitialized = true;
    } catch {
      // FUTURE: Log the error when frontend logging is introduced.
      // FUTURE: Show an error modal before terminating the application.
      await Application.Quit();
    }
  }

  // FUNCTION: Load application information
  async function loadApplicationInfo(): Promise<void> {
    try {
      applicationInfo = await GetApplicationInfo();
    } catch {
      // NOTE: Failure to retrieve application information does not prevent application startup.
      // FUTURE: Log the error when frontend logging is introduced.
      applicationInfo = null;
    }
  }

  // FUNCTION: Initialize workspace
  async function initializeWorkspace(): Promise<void> {
    const result = requireValue(await InitializeWorkspace());

    switch (result.Status) {
      case WorkspaceInitializationStatus.Ready:
        return;

      case WorkspaceInitializationStatus.NotConfigured: {
        // FUTURE: Show the workspace setup modal.
        const setupResult = requireValue(
          await InitializeWorkspaceWithSetup({
            Mode: WorkspaceSetupMode.New,
            Path: "",
          }),
        );

        if (setupResult.Status !== WorkspaceInitializationStatus.Ready) {
          throw new Error(setupResult.Message || "Workspace setup failed.");
        }

        return;
      }

      case WorkspaceInitializationStatus.InvalidConfiguration:
        // FUTURE: Show the workspace recovery modal.
        throw new Error(result.Message);

      default:
        throw new Error("Invalid workspace initialization status.");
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
</script>

<!-- BLOCK: Markup -->
<AriadneShell
  bind:this={ariadneShell}
  {version}
  {copyright}
  {isDev}
  showPrimaryNavigation={isInitialized}
  {navigationItems}
  {currentFeature}
  onFeatureSelect={selectFeature}
>
  {#if !isInitialized}
    <!-- SECTION: Initializing -->
  {:else if currentFeature === "WELCOME"}
    <!-- SECTION: Welcome -->
    <AriadneWelcome />
  {:else if currentFeature === "CONFIG"}
    <!-- SECTION: Config -->
    <ConfigManagement onError={notifyError} />
  {:else}
    <!-- SECTION: Feature Content -->
    <!-- FUTURE: Render the selected feature content when each feature is implemented. -->
    {currentFeature}
  {/if}
</AriadneShell>
