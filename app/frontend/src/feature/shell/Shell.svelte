<!-- BLOCK: Script -->
<script lang="ts">
  import AriadneShell from "../../component/structure/AriadneShell.svelte";
  import type { ApplicationInfo } from "../../lib/model/applicationInfo";
  import APIManagement from "../api/APIManagement.svelte";
  import ConfigManagement from "../config/ConfigManagement.svelte";
  import DBManagement from "../db/DBManagement.svelte";
  import InitializationManagement from "../initialization/InitializationManagement.svelte";

  // SECTION: Props
  interface Props {
    applicationInfo: ApplicationInfo;
  }

  let { applicationInfo }: Props = $props();

  // SECTION: Initialization
  let isReady = $state(false);

  // FUNCTION: Handle initialization completion
  function handleReady(): void {
    isReady = true;
  }

  // SECTION: Feature
  const navigationItems = [
    { id: "ELEMENTS", label: "Elements" },
    { id: "DB", label: "DB" },
    { id: "API", label: "API" },
    { id: "CONFIG", label: "Config" },
  ] as const;

  // TYPE:
  type Feature = "INITIALIZATION" | (typeof navigationItems)[number]["id"];

  let currentFeature: Feature = $state("INITIALIZATION");

  // FUNCTION: Select feature
  function selectFeature(id: string): void {
    const item = navigationItems.find((item) => item.id === id);

    if (item !== undefined) {
      currentFeature = item.id;
    }
  }

  // SECTION: Notification
  let ariadneShell: AriadneShell;

  // FUNCTION: Notify error
  function notifyError(message: string): void {
    ariadneShell.notifyError(message);
  }

  // FUNCTION: Notify success
  function notifySuccess(message: string): void {
    ariadneShell.notifySuccess(message);
  }
</script>

<!-- BLOCK: Markup -->
<AriadneShell
  bind:this={ariadneShell}
  {applicationInfo}
  {isReady}
  {navigationItems}
  {currentFeature}
  onFeatureSelect={selectFeature}
>
  {#if currentFeature === "INITIALIZATION"}
    <!-- SECTION: Initialization -->
    <InitializationManagement onReady={handleReady} />
  {:else if currentFeature === "ELEMENTS"}
    <!-- SECTION: Elements -->
    <!-- FUTURE: Render ElementsManagement when implemented. -->
    {currentFeature}
  {:else if currentFeature === "DB"}
    <!-- SECTION: DB -->
    <DBManagement onError={notifyError} />
  {:else if currentFeature === "API"}
    <!-- SECTION: API -->
    <APIManagement onError={notifyError} />
  {:else if currentFeature === "CONFIG"}
    <!-- SECTION: Config -->
    <ConfigManagement onSuccess={notifySuccess} onError={notifyError} />
  {/if}
</AriadneShell>
