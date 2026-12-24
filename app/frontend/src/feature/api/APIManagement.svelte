<!-- BLOCK: Script -->
<script lang="ts">
  import AriadneSideNavigation, { type NavigationItem } from "../../component/common/AriadneSideNavigation.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { Service } from "../../lib/model/service";
  import ServicePage from "../service/ServicePage.svelte";

  // SECTION: Service
  // TODO: Retrieve services from the backend.
  const services: Service[] = [
    new Service("order", "受注管理"),
    new Service("inventory", "在庫管理"),
    new Service("customer", "顧客管理"),
  ];

  // SECTION: Navigation
  const items: NavigationItem[] = services.map((service) => ({
    id: `service:${service.id}`,
    label: service.name,
    // TODO: Navigate through APIContext.
    onSelect: () => {
      currentNavigation = `service:${service.id}`;
    },
  }));

  const footerItem: NavigationItem = {
    id: "service-management",
    label: "サービス管理",
    // TODO: Navigate through APIContext.
    onSelect: () => {
      currentNavigation = "service-management";
    },
  };

  // TODO: Derive the navigation ID from the current screen.
  // TODO: Initialize the navigation from the active service.
  let currentNavigation = $state("service:order");
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#snippet sideNavigation()}
    <AriadneSideNavigation title="サービス一覧" {items} {footerItem} current={currentNavigation} />
  {/snippet}

  <!-- TODO: Render the page based on the current screen. -->
  {#if currentNavigation === "service-management"}
    <ServicePage />
  {:else}
    <!-- TODO: Render the selected service information. -->
    API
  {/if}
</AriadneManagement>
