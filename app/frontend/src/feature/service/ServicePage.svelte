<!-- BLOCK: Script -->
<script lang="ts">
  import AriadnePage from "../../component/structure/AriadnePage.svelte";
  import { Service } from "../../lib/model/service";
  import ServiceView from "./ServiceView.svelte";

  // SECTION: Data
  // TODO: Retrieve services from the feature context.
  const services: Service[] = [
    new Service("order", "受注管理"),
    new Service("product", "商品管理"),
    new Service("customer", "顧客管理"),
  ];
</script>

<!-- BLOCK: Markup -->
<AriadnePage title="サービス管理">
  <ServiceView {services} />
</AriadnePage>
