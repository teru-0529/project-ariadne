<!-- BLOCK: Script -->
<script lang="ts">
  import AriadneSideNavigation from "../../component/common/AriadneSideNavigation.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { Service } from "../../lib/model/service";
  import ServicePage from "../service/ServicePage.svelte";
  import { DBPageId, type DBScreen } from "./DBContext.svelte";

  // SECTION: Service
  // TODO: Retrieve services from the backend.
  const services: Service[] = [
    new Service("order", "受注管理"),
    new Service("inventory", "在庫管理"),
    new Service("customer", "顧客管理"),
  ];

  // SECTION: Navigation
  type NavigationItem = {
    id: string;
    label: string;
    screen: DBScreen;
  };

  const serviceItems: NavigationItem[] = $derived(
    services.map((service) => ({
      id: `service:${service.id}`,
      label: service.name,
      screen: {
        page: DBPageId.TableList,
        serviceId: service.id,
      },
    })),
  );

  const footerItem: NavigationItem = {
    id: "service-management",
    label: "サービス管理",
    screen: {
      page: DBPageId.ServiceManagement,
    },
  };

  const navigationItems = $derived([...serviceItems, footerItem]);

  const items = $derived(serviceItems.map(({ id, label }) => ({ id, label })));

  const footer = {
    id: footerItem.id,
    label: footerItem.label,
  };

  // TODO: Initialize the navigation from the active service.
  let screen = $state<DBScreen>({
    page: DBPageId.TableList,
    serviceId: "order",
  });

  const navigationId = $derived(resolveNavigationId(screen));

  const selectedService = $derived.by(() => {
    if (screen.page !== DBPageId.TableList) {
      return undefined;
    }

    const serviceId = screen.serviceId;
    return services.find((service) => service.id === serviceId);
  });

  // FUNCTION: Resolve navigation ID
  function resolveNavigationId(screen: DBScreen): string {
    switch (screen.page) {
      case DBPageId.Welcome:
        return "";

      case DBPageId.TableList:
        return `service:${screen.serviceId}`;

      case DBPageId.ServiceManagement:
        return footerItem.id;
    }
  }

  // FUNCTION: Select navigation item
  function selectNavigation(id: string): void {
    const item = navigationItems.find((item) => item.id === id);

    if (item === undefined) {
      return;
    }

    screen = item.screen;
  }
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#snippet sideNavigation()}
    <AriadneSideNavigation
      title="サービス一覧"
      {items}
      footerItem={footer}
      current={navigationId}
      onSelect={selectNavigation}
    />
  {/snippet}

  <!-- NOTE: Temporary display for implementation verification. -->
  <pre>{JSON.stringify(screen, null, 2)}</pre>
  <p>Resolved Navigation: {navigationId}</p>

  {#if screen.page === DBPageId.ServiceManagement}
    <ServicePage />
  {:else if screen.page === DBPageId.TableList}
    <!-- TODO: Render the selected service information. -->
    {#if selectedService}
      <h2>{selectedService.name}</h2>
      <p>Service ID: {selectedService.id}</p>
    {/if}
  {/if}
</AriadneManagement>
