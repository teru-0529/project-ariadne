<!-- BLOCK: Script -->
<script lang="ts">
  import AriadnePage from "../../component/structure/AriadnePage.svelte";
  import type { Service } from "../../lib/model/service";
  import ServiceView from "./ServiceView.svelte";

  // SECTION: Props
  type Props = {
    context: {
      getData(key: "services"): Service[];
    };
  };

  let { context }: Props = $props();

  // SECTION: Data
  const services = $derived(context.getData("services"));
</script>

<!-- BLOCK: Markup -->
<AriadnePage title="サービス管理">
  <ServiceView {services} />
</AriadnePage>
