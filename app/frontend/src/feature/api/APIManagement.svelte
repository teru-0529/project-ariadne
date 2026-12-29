<!-- BLOCK: Script -->
<script lang="ts">
  import { onMount } from "svelte";

  import AriadneManualIcon from "../../component/common/AriadneManualIcon.svelte";
  import AriadneSideNavigation, { type NavigationItem } from "../../component/common/AriadneSideNavigation.svelte";
  import AriadneWelcome from "../../component/common/AriadneWelcome.svelte";
  import AriadneManagement from "../../component/structure/AriadneManagement.svelte";
  import { handleError } from "../../lib/frontendError";
  import type { Service } from "../../lib/model/service";
  import { type OperationResultCallback, OperationStatus } from "../../lib/operationResult";
  import ServicePage from "../service/ServicePage.svelte";
  import { getActiveServiceID, refreshAriadneStatus, selectActiveService } from "./APIBindings";
  import { APIContext, APIPageId, type APIScreen } from "./APIContext.svelte";

  // SECTION: Props
  type Props = {
    onResult: OperationResultCallback;
  };

  let { onResult }: Props = $props();

  // SECTION: Context
  const context = new APIContext();
  const screen = $derived(context.getScreen());

  const services = $derived.by<Service[]>(() => {
    if (screen.page === APIPageId.Welcome) {
      return [];
    }

    return context.getData("services");
  });

  // SECTION: Navigation
  const navigationId = $derived(resolveNavigationId(screen));
  let isInitialized = $state(false);

  onMount(() => {
    void initialize().then(() => {
      isInitialized = true;
    });
  });

  // FUNCTION: Initialize
  async function initialize(): Promise<void> {
    let activeServiceID: string;

    try {
      activeServiceID = await getActiveServiceID();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    if (activeServiceID === "") {
      await navigate({ page: APIPageId.ServiceManagement });
    } else {
      await navigate({
        page: APIPageId.ResourceList,
        serviceId: activeServiceID,
      });
    }
  }

  // FUNCTION: Select service
  async function selectService(serviceID: string): Promise<void> {
    try {
      await selectActiveService(serviceID);
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    await navigate({
      page: APIPageId.ResourceList,
      serviceId: serviceID,
    });
  }

  // FUNCTION: Select service management
  async function selectServiceManagement(): Promise<void> {
    try {
      await selectActiveService("");
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
      return;
    }

    await navigate({
      page: APIPageId.ServiceManagement,
    });
  }

  // FUNCTION: Navigate
  async function navigate(request: APIScreen = context.getScreen()): Promise<void> {
    try {
      await refreshAriadneStatus();
      await context.prepare(request);
      context.commit();
    } catch (error) {
      const message = await handleError(error);
      onResult(OperationStatus.Error, message);
    }
  }

  const items: NavigationItem[] = $derived(
    services.map((service) => ({
      id: `service:${service.id}`,
      label: service.name,
      onSelect: () => {
        void selectService(service.id);
      },
    })),
  );

  const footerItem: NavigationItem = {
    id: "service-management",
    label: "サービス管理",
    onSelect: () => {
      void selectServiceManagement();
    },
  };

  // FUNCTION: Resolve navigation ID
  function resolveNavigationId(screen: APIScreen): string {
    switch (screen.page) {
      case APIPageId.Welcome:
        return "";

      case APIPageId.ResourceList:
        return `service:${screen.serviceId}`;

      case APIPageId.ServiceManagement:
        return footerItem.id;
    }
  }

  // SECTION: Data
  // FUTURE: Move the selected service retrieval to the Page.
  const selectedService = $derived.by(() => {
    if (screen.page !== APIPageId.ResourceList) {
      return undefined;
    }

    const serviceId = screen.serviceId;
    return services.find((service) => service.id === serviceId);
  });
</script>

<!-- BLOCK: Markup -->
<AriadneManagement>
  {#snippet sideNavigation()}
    {#if isInitialized && screen.page !== APIPageId.Welcome}
      <AriadneSideNavigation title="サービス一覧" {items} {footerItem} current={navigationId} />
    {/if}
  {/snippet}

  {#if !isInitialized}
    <!-- NOTE: Nothing is displayed during initialization. -->
  {:else if screen.page === APIPageId.Welcome}
    <AriadneWelcome />
  {:else if screen.page === APIPageId.ServiceManagement}
    <ServicePage {context} {onResult} onNavigate={navigate} />
  {:else if screen.page === APIPageId.ResourceList}
    <!-- FUTURE: Move the selected service rendering to the Page. -->
    {#if selectedService}
      <h2>
        リソース一覧
        <AriadneManualIcon pageId="resource-list" />
      </h2>
      <p>Service ID: {selectedService.id}</p>
    {/if}
  {/if}
</AriadneManagement>
