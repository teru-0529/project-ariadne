<!-- BLOCK: Script -->
<script lang="ts">
  import AriadnePage from "../../component/structure/AriadnePage.svelte";
  import type { ConfigContext } from "./ConfigContext.svelte";
  import ConfigView from "./ConfigView.svelte";

  // SECTION: Props
  interface Props {
    context: ConfigContext;
  }

  let { context }: Props = $props();

  // SECTION: State
  let configView: ConfigView;

  // SECTION: Data
  const workspaceConfiguration = $derived(context.getData("workspaceConfiguration"));

  // SECTION: Section Navigation

  // FUNCTION: Focus Section
  export function focusSection(backward: boolean): void {
    configView.focusSection(backward);
  }
</script>

<!-- BLOCK: Markup -->
<AriadnePage title="Config">
  <ConfigView bind:this={configView} workspacePath={workspaceConfiguration.workspacePath} />
</AriadnePage>
