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

  // SECTION: Data
  const workspaceConfiguration = $derived(context.getData("workspaceConfiguration"));
</script>

<!-- BLOCK: Markup -->
<AriadnePage title="Config">
  <ConfigView workspacePath={workspaceConfiguration.workspacePath} />
</AriadnePage>
