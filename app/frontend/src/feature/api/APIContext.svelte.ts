import type { Service } from "../../lib/model/service";
import { ServiceStore } from "../../lib/store/serviceStore";

// SECTION: Types

export const APIPageId = {
  Welcome: "WELCOME",
  ResourceList: "RESOURCE_LIST",
  ServiceManagement: "SERVICE_MANAGEMENT",
} as const;

export type APIPageId = (typeof APIPageId)[keyof typeof APIPageId];

export type APIScreen =
  | { page: typeof APIPageId.Welcome }
  | { page: typeof APIPageId.ResourceList; serviceId: string }
  | { page: typeof APIPageId.ServiceManagement };

type APIStores = {
  services?: ServiceStore;
};

type APIState = {
  screen: APIScreen;
  stores: APIStores;
};

// SECTION: Context

// TYPE:
export class APIContext {
  private active = $state.raw<APIState>({
    screen: { page: APIPageId.Welcome },
    stores: {},
  });

  private prepared: APIState | null = null;

  // FUNCTION: Public Method
  async prepare(request: APIScreen): Promise<void> {
    this.prepared = null;

    const stores: APIStores = {};

    if (request.page !== APIPageId.Welcome) {
      stores.services = await ServiceStore.create();
    }

    switch (request.page) {
      case APIPageId.Welcome:
        break;

      case APIPageId.ResourceList:
        break;

      case APIPageId.ServiceManagement:
        break;
    }

    this.prepared = {
      screen: request,
      stores,
    };
  }

  // FUNCTION: Public Method
  commit(): void {
    if (this.prepared === null) {
      throw new Error("Screen is not prepared.");
    }

    this.active = this.prepared;
    this.prepared = null;
  }

  // FUNCTION: Public Method
  getScreen(): APIScreen {
    return this.active.screen;
  }

  // FUNCTION: Public Method
  getData(key: "services"): Service[] {
    const store = this.active.stores[key];

    if (store === undefined) {
      throw new Error(`Store is not available: ${key}`);
    }

    return store.getData();
  }
}
