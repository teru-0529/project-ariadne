<!-- BLOCK: Script -->
<script lang="ts">
  import Shell from "./feature/shell/Shell.svelte";
  import type { ApplicationInfo } from "./lib/model/applicationInfo";

  // SECTION: Props
  interface Props {
    applicationInfo: ApplicationInfo;
  }

  let { applicationInfo }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<Shell {applicationInfo} />
