import type { Service } from "../../lib/model/service";
import { ServiceStore } from "../../lib/store/serviceStore";

// SECTION: Types

export const DBPageId = {
  Welcome: "WELCOME",
  TableList: "TABLE_LIST",
  ServiceManagement: "SERVICE_MANAGEMENT",
} as const;

export type DBPageId = (typeof DBPageId)[keyof typeof DBPageId];

export type DBScreen =
  | { page: typeof DBPageId.Welcome }
  | { page: typeof DBPageId.TableList; serviceId: string }
  | { page: typeof DBPageId.ServiceManagement };

type DBStores = {
  services?: ServiceStore;
};

type DBState = {
  screen: DBScreen;
  stores: DBStores;
};

// SECTION: Context

// TYPE:
export class DBContext {
  private active = $state.raw<DBState>({
    screen: { page: DBPageId.Welcome },
    stores: {},
  });

  private prepared: DBState | null = null;

  // FUNCTION: Public Method
  async prepare(request: DBScreen): Promise<void> {
    this.prepared = null;

    const stores: DBStores = {};

    if (request.page !== DBPageId.Welcome) {
      stores.services = await ServiceStore.create();
    }

    switch (request.page) {
      case DBPageId.Welcome:
        break;

      case DBPageId.TableList:
        break;

      case DBPageId.ServiceManagement:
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
  getScreen(): DBScreen {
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
