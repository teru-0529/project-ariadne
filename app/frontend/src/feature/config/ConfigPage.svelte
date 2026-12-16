<!-- BLOCK: Script -->
<script lang="ts">
  import AriadnePage from "../../component/structure/AriadnePage.svelte";
  import type { ConfigContext } from "./ConfigContext.svelte";
  import ConfigView from "./ConfigView.svelte";

  // SECTION: Props
  type Props = {
    context: ConfigContext;
    onResetAriadne: () => Promise<void>;
    onResetWorkspace: () => Promise<void>;
  };

  let { context, onResetAriadne, onResetWorkspace }: Props = $props();

  // SECTION: Data
  const ariadneContext = $derived(context.getData("ariadneContext"));
</script>

<!-- BLOCK: Markup -->
<AriadnePage title="Config">
  <ConfigView workspacePath={ariadneContext.workspacePath} {onResetAriadne} {onResetWorkspace} />
</AriadnePage>
