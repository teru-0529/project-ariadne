<!-- BLOCK: Script -->
<script lang="ts">
  import AriadneManualIcon from "../../component/common/AriadneManualIcon.svelte";
  import AriadneView from "../../component/structure/AriadneView.svelte";
  import { AriadneContext } from "../../lib/model/ariadneContext";
  import type { Service } from "../../lib/model/service";
  import DefaultServiceView from "./DefaultServiceView.svelte";
  import DesignDataView from "./DesignDataView.svelte";
  import GitView from "./GitView.svelte";
  import WorkspaceView from "./WorkspaceView.svelte";

  // SECTION: Props
  type Props = {
    ariadneContext: AriadneContext;
    services: Service[];
    onReloadAriadne: () => void;
    onResetAriadne: () => void;
    onResetWorkspace: () => void;
    onSetDefaultService: (serviceID: string) => void;
  };

  let { ariadneContext, services, onReloadAriadne, onResetAriadne, onResetWorkspace, onSetDefaultService }: Props =
    $props();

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

    const nextSection = sections[nextIndex];

    nextSection.querySelector<HTMLElement>("h3")?.focus({ preventScroll: true });
    nextSection.scrollIntoView({ block: "nearest" });
  }

  // FUNCTION: Handle key down
  function handleKeyDown(event: KeyboardEvent): void {
    if (event.key !== "F6") return;

    event.preventDefault();
    focusSection(event.shiftKey);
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

      <WorkspaceView workspacePath={ariadneContext.workspacePath} {onResetWorkspace} />
    </section>

    <!-- SECTION: Git -->
    <section class="config-section">
      <h3 tabindex="-1">
        Git
        <AriadneManualIcon pageId="git" />
      </h3>

      <GitView {ariadneContext} />
    </section>

    <!-- SECTION: Design Data -->
    <section class="config-section">
      <h3 tabindex="-1">
        Design Data
        <AriadneManualIcon pageId="design-data" />
      </h3>

      <DesignDataView workspacePath={ariadneContext.workspacePath} {onReloadAriadne} {onResetAriadne} />
    </section>

    <!-- SECTION: Default Service -->
    <section class="config-section">
      <h3 tabindex="-1">
        Default Service
        <AriadneManualIcon pageId="default-service" />
      </h3>

      <DefaultServiceView defaultServiceID={ariadneContext.defaultServiceID} {services} {onSetDefaultService} />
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

    scroll-margin-block: var(--spacing-16);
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

  .config-section + .config-section {
    margin-top: 48px;
  }
</style>
