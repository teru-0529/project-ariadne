<!-- BLOCK: Script -->
<script lang="ts">
  import { Plus } from "@lucide/svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import AriadneView from "../../component/structure/AriadneView.svelte";
  import type { Service } from "../../lib/model/service";
  import ServiceListTable from "./ServiceListTable.svelte";

  // SECTION: Props
  type Props = {
    services: Service[];
  };

  let { services }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<AriadneView>
  <div class="service-content">
    <h3>サービス一覧</h3>
    <div class="service-list">
      <ServiceListTable {services} />
    </div>
    <div class="service-actions">
      <!-- FUTURE: Implement service creation. -->
      <AriadneButton label="追加" icon={Plus} variant="secondary" onclick={() => alert("追加")} />
    </div>
  </div>
</AriadneView>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Service Layout */
  .service-content {
    width: 650px;
  }

  .service-content h3 {
    margin: 0;

    color: var(--color-text);

    border-bottom: 1px solid var(--color-border);

    font-size: var(--font-size-16);
    font-weight: var(--font-weight-semibold);
  }

  .service-list {
    display: flex;
    flex-direction: column;

    max-height: 350px;

    margin-top: var(--spacing-8);
  }

  .service-actions {
    display: flex;
    justify-content: flex-start;

    margin-top: var(--spacing-12);
  }
</style>
