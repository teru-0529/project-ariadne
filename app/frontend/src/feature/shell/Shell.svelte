<!-- BLOCK: Script -->
<script lang="ts">
  import AriadneShell from "../../component/structure/AriadneShell.svelte";
  import type { ApplicationInfo } from "../../lib/model/applicationInfo";
  import type { OperationResultCallback } from "../../lib/operationResult";
  import APIManagement from "../api/APIManagement.svelte";
  import ConfigManagement from "../config/ConfigManagement.svelte";
  import DBManagement from "../db/DBManagement.svelte";
  import ElementsManagement from "../elements/ElementsManagement.svelte";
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

  // FUNCTION: Notify result
  const notifyResult: OperationResultCallback = (status, message) => {
    ariadneShell.notify(status, message);
  };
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
    <ElementsManagement onResult={notifyResult} />
  {:else if currentFeature === "DB"}
    <!-- SECTION: DB -->
    <DBManagement onResult={notifyResult} />
  {:else if currentFeature === "API"}
    <!-- SECTION: API -->
    <APIManagement onResult={notifyResult} />
  {:else if currentFeature === "CONFIG"}
    <!-- SECTION: Config -->
    <ConfigManagement onResult={notifyResult} />
  {/if}
</AriadneShell>
