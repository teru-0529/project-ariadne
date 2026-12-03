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

  import AriadneShell from "../../component/structure/AriadneShell.svelte";
  import { Version } from "../../lib/model/version";
  import { requireValue } from "../../lib/requireValue";

  // SECTION: Application Startup
  let isInitialized = $state(false);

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
  {version}
  {copyright}
  showPrimaryNavigation={isInitialized}
  {navigationItems}
  {currentFeature}
  onFeatureSelect={selectFeature}
>
  {#if !isInitialized}
    <!-- SECTION: Initializing -->
  {:else if currentFeature === "WELCOME"}
    <!-- SECTION: Welcome -->
    <div class="welcome">
      <h2>Welcome to ARIADNE</h2>
      <p>Design Authoring Tool</p>
    </div>
  {:else}
    <!-- SECTION: Feature Content -->
    <!-- FUTURE: Render the selected feature content when each feature is implemented. -->
    {currentFeature}
  {/if}
</AriadneShell>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Welcome Layout */
  .welcome {
    width: 100%;
    height: 100%;

    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;

    gap: var(--spacing-8);

    background: var(--color-background);
  }

  /* SECTION: Welcome Message */
  .welcome h2 {
    margin: 0;

    color: var(--color-text);

    font-size: var(--font-size-24);
    font-weight: var(--font-weight-semibold);
  }

  .welcome p {
    margin: 0;

    color: var(--color-text-muted);

    font-size: var(--font-size-14);
    font-weight: var(--font-weight-regular);
  }
</style>
