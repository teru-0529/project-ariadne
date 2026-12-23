<!-- BLOCK: Script -->
<script lang="ts">
  import AriadneSideNavigation from "../../component/common/AriadneSideNavigation.svelte";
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
  const navigationItems = services.map((service) => ({
    id: `service:${service.id}`,
    label: service.name,
  }));

  const footerItem = {
    id: "service-management",
    label: "サービス管理",
  };

  // TODO: Initialize the navigation from the active service.
  let currentNavigation = $state("service:order");

  // FUNCTION: Select navigation item
  function selectNavigation(id: string): void {
    currentNavigation = id;
  }
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#snippet sideNavigation()}
    <AriadneSideNavigation
      title="サービス一覧"
      items={navigationItems}
      {footerItem}
      current={currentNavigation}
      onSelect={selectNavigation}
    />
  {/snippet}

  {#if currentNavigation === "service-management"}
    <ServicePage />
  {:else}
    <!-- TODO: Render the selected service information. -->
    API
  {/if}
</AriadneManagement>
